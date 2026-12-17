package application

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

type CoverInfo struct {
	Data          []byte
	Format        string
	Width, Height int
	Err           error
}

func InspectCover(data []byte) CoverInfo {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		err = fmt.Errorf("decode cover image: %w", err)
	} else if config.Width < 1 || config.Height < 1 {
		err = fmt.Errorf("invalid cover dimensions")
	}
	return CoverInfo{Data: data, Format: format, Width: config.Width, Height: config.Height, Err: err}
}

func (info CoverInfo) Available() bool { return len(info.Data) > 0 && info.Err == nil }

func (info CoverInfo) path(directory string) string {
	ext := info.Format
	if ext == "jpeg" {
		ext = "jpg"
	}
	return filepath.Join(directory, "cover."+ext)
}
