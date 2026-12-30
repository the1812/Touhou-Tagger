package imagecodec

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"strings"

	"github.com/mandykoh/prism/meta"
	"github.com/mandykoh/prism/meta/autometa"
	"github.com/ubgo/filesystem/contrib/imaging/icc"
)

func normalizeColor(decoded image.Image, format string, data []byte) (*image.NRGBA, bool, error) {
	if format != "jpeg" && format != "png" && format != "webp" {
		return toStraightRGBA(decoded), false, nil
	}

	metadata, _, err := autometa.Load(bytes.NewReader(data))
	if err != nil {
		return nil, false, fmt.Errorf("read %s color metadata: %w", format, err)
	}
	raw, err := metadata.ICCProfileData()
	if err != nil {
		return nil, false, fmt.Errorf("extract ICC profile: %w", err)
	}
	if raw == nil {
		return toStraightRGBA(decoded), false, nil
	}
	if len(raw) < 40 || string(raw[36:40]) != "acsp" {
		return nil, false, fmt.Errorf("invalid ICC profile signature")
	}
	profile, err := icc.Parse(raw)
	if errors.Is(err, icc.ErrUnsupported) {
		return toStraightRGBA(decoded), false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("parse ICC profile: %w", err)
	}
	if isSRGB(metadata) {
		return toStraightRGBA(decoded), false, nil
	}
	return profile.ToSRGB(decoded), true, nil
}

func isSRGB(metadata *meta.Data) bool {
	info, err := metadata.ICCProfile()
	if err != nil {
		return false
	}
	name, err := info.Description()
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimRight(name, "\x00")) {
	case "srgb", "srgb iec61966-2.1", "srgb built-in":
		return true
	}
	return false
}

func toStraightRGBA(source image.Image) *image.NRGBA {
	if img, ok := source.(*image.NRGBA); ok {
		return img
	}
	bounds := source.Bounds()
	output := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(output, output.Bounds(), source, bounds.Min, draw.Src)
	return output
}
