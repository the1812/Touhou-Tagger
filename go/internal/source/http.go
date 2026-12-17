package source

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/useragent"
)

type RequestPolicy struct {
	Timeout time.Duration
	Retry   int
}

type requestPolicyKey struct{}

func WithRequestPolicy(ctx context.Context, policy RequestPolicy) context.Context {
	return context.WithValue(ctx, requestPolicyKey{}, policy)
}

func RequestPolicyFromContext(ctx context.Context) RequestPolicy {
	policy, ok := ctx.Value(requestPolicyKey{}).(RequestPolicy)
	if !ok {
		return RequestPolicy{}
	}
	return policy
}

type RequestLimiter struct {
	slot     chan struct{}
	next     time.Time
	interval time.Duration
}

func NewRequestLimiter(interval time.Duration) *RequestLimiter {
	return &RequestLimiter{slot: make(chan struct{}, 1), interval: interval}
}

func (limiter *RequestLimiter) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case limiter.slot <- struct{}{}:
		defer func() { <-limiter.slot }()
	case <-ctx.Done():
		return ctx.Err()
	}
	timer := time.NewTimer(time.Until(limiter.next))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return err
		}
		limiter.next = time.Now().Add(limiter.interval)
		return nil
	}
}

func NewHTTPClient(client *http.Client) *resty.Client {
	return NewRateLimitedHTTPClient(client, nil)
}

func NewRateLimitedHTTPClient(client *http.Client, limiter *RequestLimiter) *resty.Client {
	wrapped := &http.Client{}
	if client != nil {
		*wrapped = *client
	}
	base := wrapped.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	wrapped.Transport = &requestTransport{base: base, limiter: limiter}
	return resty.NewWithClient(wrapped).
		SetHeader("User-Agent", useragent.TouhouTagger()).
		SetJSONUnmarshaler(func(data []byte, value any) error {
			if err := json.Unmarshal(data, value); err != nil {
				return &domain.ParseError{Kind: domain.RemoteResponse, Err: err}
			}
			return nil
		}).
		OnAfterResponse(func(_ *resty.Client, response *resty.Response) error {
			if response.IsSuccess() {
				return nil
			}
			return &HTTPStatusError{
				URL:        response.Request.URL,
				StatusCode: response.StatusCode(),
				Status:     response.Status(),
				Body:       strings.TrimSpace(response.String()),
			}
		})
}

type requestTransport struct {
	base    http.RoundTripper
	limiter *RequestLimiter
}

func (transport *requestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	parentCtx := request.Context()
	policy := RequestPolicyFromContext(parentCtx)
	attempts := policy.Retry
	if attempts < 1 {
		attempts = 1
	}
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		attempts = 1
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := parentCtx.Err(); err != nil {
			return nil, err
		}
		if transport.limiter != nil {
			if err := transport.limiter.Wait(parentCtx); err != nil {
				return nil, err
			}
		}
		response, attemptCtx, err := transport.roundTripOnce(parentCtx, request, policy.Timeout)
		if err == nil {
			if attempt < attempts && isRetryableStatus(response.StatusCode) {
				delay := retryDelay(attempt, response.Header.Get("Retry-After"))
				if closeErr := drainAndClose(response.Body); closeErr != nil {
					lastErr = closeErr
				}
				if waitErr := waitWithContext(parentCtx, delay); waitErr != nil {
					return nil, waitErr
				}
				continue
			}
			return response, nil
		}
		lastErr = err
		if attempt >= attempts || parentCtx.Err() != nil || !isRetryableError(attemptCtx, err) {
			return nil, err
		}
		if waitErr := waitWithContext(parentCtx, retryDelay(attempt, "")); waitErr != nil {
			return nil, waitErr
		}
	}
	return nil, lastErr
}

func (transport *requestTransport) roundTripOnce(
	parentCtx context.Context,
	request *http.Request,
	timeout time.Duration,
) (*http.Response, context.Context, error) {
	if timeout <= 0 {
		response, err := transport.base.RoundTrip(request)
		return response, parentCtx, err
	}
	attemptCtx, cancel := context.WithTimeout(parentCtx, timeout)
	response, err := transport.base.RoundTrip(request.Clone(attemptCtx))
	if err != nil {
		cancel()
		return nil, attemptCtx, err
	}
	response.Body = &cancelBody{ReadCloser: response.Body, cancel: cancel}
	return response, attemptCtx, nil
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (body *cancelBody) Close() error {
	err := body.ReadCloser.Close()
	body.cancel()
	return err
}

func drainAndClose(body io.ReadCloser) error {
	_, copyErr := io.Copy(io.Discard, body)
	return errors.Join(copyErr, body.Close())
}

func isRetryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func isRetryableError(attemptCtx context.Context, err error) bool {
	if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET)
}

func retryDelay(attempt int, retryAfter string) time.Duration {
	const (
		baseDelay = 500 * time.Millisecond
		maxDelay  = 5 * time.Second
		maxHeader = 30 * time.Second
	)
	if trimmed := strings.TrimSpace(retryAfter); trimmed != "" {
		if seconds, err := strconv.Atoi(trimmed); err == nil {
			if seconds <= 0 {
				return 0
			}
			return min(time.Duration(seconds)*time.Second, maxHeader)
		}
		if when, err := http.ParseTime(trimmed); err == nil {
			delay := time.Until(when)
			if delay <= 0 {
				return 0
			}
			return min(delay, maxHeader)
		}
	}
	shift := min(attempt-1, 4)
	return min(baseDelay<<shift, maxDelay)
}

func waitWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
