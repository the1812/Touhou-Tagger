package bridge

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"strings"
	"time"
)

func (backend *Backend) AssetHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if !strings.HasPrefix(request.URL.Path, "/gui/preview/") {
			next.ServeHTTP(response, request)
			return
		}
		backend.servePreview(response, request)
	})
}

func (backend *Backend) servePreview(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		response.Header().Set("Allow", "GET, HEAD")
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "gui" || parts[1] != "preview" || parts[3] != "cover" {
		http.NotFound(response, request)
		return
	}
	session := backend.plans.get(parts[2])
	if session == nil {
		http.NotFound(response, request)
		return
	}
	info := session.draft.Cover()
	if !info.Available() {
		http.NotFound(response, request)
		return
	}
	cover, contentType, err := browserCover(info.Data, info.Format)
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", contentType)
	response.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(response, request, "cover", time.Time{}, bytes.NewReader(cover))
}

func browserCover(data []byte, format string) ([]byte, string, error) {
	if format != "tiff" {
		return data, http.DetectContentType(data), nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("decode TIFF preview: %w", err)
	}
	var output bytes.Buffer
	if err := png.Encode(&output, decoded); err != nil {
		return nil, "", fmt.Errorf("encode TIFF preview: %w", err)
	}
	return output.Bytes(), "image/png", nil
}
