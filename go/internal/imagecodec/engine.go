package imagecodec

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type Engine struct {
	busy  chan struct{}
	cache coverCache
}

type coverCache struct {
	digest       [sha256.Size]byte
	maxDimension int
	output       []byte
}

func New() *Engine {
	return &Engine{busy: make(chan struct{}, 1)}
}

func (e *Engine) Compress(ctx context.Context, data []byte, options domain.CoverOptions) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("decode cover: image data is empty")
	}
	if options.MaxDimension < 0 {
		return nil, fmt.Errorf("cover maximum dimension must not be negative: %d", options.MaxDimension)
	}

	select {
	case e.busy <- struct{}{}:
		defer func() { <-e.busy }()
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	digest := sha256.Sum256(data)
	if e.cache.digest == digest && e.cache.maxDimension == options.MaxDimension && e.cache.output != nil {
		return bytes.Clone(e.cache.output), nil
	}

	output, err := compress(ctx, data, options.MaxDimension)
	if err != nil {
		return nil, err
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	e.cache = coverCache{digest: digest, maxDimension: options.MaxDimension, output: bytes.Clone(output)}
	return output, nil
}

func compress(ctx context.Context, data []byte, maxDimension int) ([]byte, error) {
	decoded, format, err := coverimage.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("decode cover: %w", err)
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	img, converted, err := normalizeColor(decoded, format, data)
	if err != nil {
		return nil, fmt.Errorf("convert cover to sRGB: %w", err)
	}
	width, height := targetDimensions(img.Rect.Dx(), img.Rect.Dy(), maxDimension)
	resized := width != img.Rect.Dx() || height != img.Rect.Dy()
	if resized {
		img, err = resizeCover(ctx, img, width, height)
		if err != nil {
			return nil, fmt.Errorf("resize cover: %w", err)
		}
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	output, err := encodeJPEG(img, qualityForSize(len(data)))
	if err != nil {
		return nil, fmt.Errorf("encode cover: %w", err)
	}
	if !resized && !converted && len(output) >= len(data) {
		return data, nil
	}
	return output, nil
}
