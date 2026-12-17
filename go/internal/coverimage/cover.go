package coverimage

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

type Info struct {
	Data          []byte
	Format        string
	Width, Height int
	Err           error
}

func Decode(data []byte) (image.Image, error) {
	decoded, _, err := image.Decode(bytes.NewReader(data))
	return decoded, err
}

func Inspect(data []byte) Info {
	if len(data) == 0 {
		return Info{}
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		err = fmt.Errorf("decode cover image: %w", err)
	} else if config.Width < 1 || config.Height < 1 {
		err = fmt.Errorf("invalid cover dimensions")
	}
	return Info{Data: data, Format: format, Width: config.Width, Height: config.Height, Err: err}
}

func (info Info) Available() bool { return len(info.Data) > 0 && info.Err == nil }

func (info Info) MIME() string { return "image/" + info.Format }

func (info Info) IsJPEGOrPNG() bool { return info.Format == "jpeg" || info.Format == "png" }

func (info Info) Path(directory string) string {
	ext := info.Format
	if ext == "jpeg" {
		ext = "jpg"
	}
	return filepath.Join(directory, "cover."+ext)
}
