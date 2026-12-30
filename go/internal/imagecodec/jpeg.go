package imagecodec

import (
	"bytes"
	"image"
	"math"

	"github.com/gen2brain/jpegn"
)

func qualityForSize(size int) int {
	quality := int(math.Round(92.647 - 1.683e-6*float64(size)))
	return min(100, max(1, quality))
}

func encodeJPEG(img *image.NRGBA, quality int) ([]byte, error) {
	// Preserve straight RGB when dropping alpha, as MozJPEG did with JCS_EXT_RGBA.
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	var buf bytes.Buffer
	err := jpegn.Encode(&buf, img, &jpegn.EncodeOptions{
		Quality:        quality,
		Progressive:    true,
		OptimizeCoding: true,
		Subsampling:    jpegn.Subsample444,
	})
	return buf.Bytes(), err
}
