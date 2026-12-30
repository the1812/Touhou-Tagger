package imagecodec

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"math"

	"github.com/mandykoh/prism/linear"
	"github.com/mandykoh/prism/srgb"
	"github.com/schankst/resize"
)

func targetDimensions(width, height, maxDimension int) (int, int) {
	if maxDimension == 0 || (width <= maxDimension && height <= maxDimension) {
		return width, height
	}
	if width >= height {
		return maxDimension, max(1, int(math.Round(float64(height)*float64(maxDimension)/float64(width))))
	}
	return max(1, int(math.Round(float64(width)*float64(maxDimension)/float64(height)))), maxDimension
}

func resizeCover(ctx context.Context, img *image.NRGBA, width, height int) (*image.NRGBA, error) {
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	src := linearRGBA(img)
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	scaled, err := resize.ResizeE(uint(width), uint(height), src, resize.Lanczos3)
	if err != nil {
		return nil, err
	}
	dst, ok := scaled.(*image.RGBA64)
	if !ok {
		return nil, fmt.Errorf("expected 16-bit RGBA, got %T", scaled)
	}
	return encodeSRGB(dst), nil
}

func linearRGBA(src *image.NRGBA) *image.RGBA64 {
	dst := image.NewRGBA64(src.Bounds())
	for i := 0; i < len(src.Pix); i += 4 {
		alpha := float32(src.Pix[i+3]) / 255
		for c := range 3 {
			v := srgb.From8Bit(src.Pix[i+c]) * alpha
			binary.BigEndian.PutUint16(dst.Pix[2*(i+c):], linear.NormalisedTo16Bit(v))
		}
		binary.BigEndian.PutUint16(dst.Pix[2*(i+3):], uint16(src.Pix[i+3])*257)
	}
	return dst
}

func encodeSRGB(src *image.RGBA64) *image.NRGBA {
	dst := image.NewNRGBA(src.Bounds())
	for i := 0; i < len(dst.Pix); i += 4 {
		alpha := binary.BigEndian.Uint16(src.Pix[2*(i+3):])
		if alpha == 0 {
			continue
		}
		for c := range 3 {
			v := binary.BigEndian.Uint16(src.Pix[2*(i+c):])
			dst.Pix[i+c] = byte(srgb.To16Bit(float32(v)/float32(alpha)) >> 8)
		}
		dst.Pix[i+3] = byte((uint32(alpha) + 128) / 257)
	}
	return dst
}
