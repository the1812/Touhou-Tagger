package imagecodec

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func TestCompressResizesAndEncodesProgressiveJPEG(t *testing.T) {
	ctx := context.Background()
	engine := New()

	input := loadExampleCover(t)
	output, err := engine.Compress(ctx, input, domain.CoverOptions{MaxDimension: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if len(output) >= len(input) {
		t.Fatalf("compressed cover is not smaller: input=%d output=%d", len(input), len(output))
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("decode compressed JPEG config: %v", err)
	}
	if config.Width != 1000 || config.Height != 670 {
		t.Fatalf("unexpected compressed dimensions: %dx%d", config.Width, config.Height)
	}
	if !isProgressiveJPEG(output) {
		t.Fatal("compressed cover is not a progressive JPEG")
	}
	const squooshBaselineSize = 153815
	sizeDifference := len(output) - squooshBaselineSize
	if sizeDifference < 0 {
		sizeDifference = -sizeDifference
	}
	if float64(sizeDifference)/squooshBaselineSize > 0.05 {
		t.Fatalf("compressed size differs from Squoosh baseline: got %d, baseline %d", len(output), squooshBaselineSize)
	}

	source, err := jpeg.Decode(bytes.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	resized, err := resizeCover(ctx, toStraightRGBA(source), 1000, 670)
	if err != nil {
		t.Fatal(err)
	}
	reference := resized.Pix
	encoded, err := jpeg.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatal(err)
	}
	encodedRGBA := toStraightRGBA(encoded)
	var squaredError float64
	for offset := 0; offset < len(reference); offset += 4 {
		for channel := range 3 {
			difference := float64(reference[offset+channel]) - float64(encodedRGBA.Pix[offset+channel])
			squaredError += difference * difference
		}
	}
	meanSquaredError := squaredError / float64(len(reference)/4*3)
	psnr := 10 * math.Log10(255*255/meanSquaredError)
	const squooshBaselinePSNR = 36.922
	const maximumPSNRLoss = 0.1
	if psnr < squooshBaselinePSNR-maximumPSNRLoss {
		t.Fatalf("visual quality fell below the Squoosh baseline: got %.3f dB, baseline %.3f dB", psnr, squooshBaselinePSNR)
	}
}

func TestCompressCachesIdenticalCover(t *testing.T) {
	ctx := context.Background()
	engine := New()
	input := loadExampleCover(t)
	options := domain.CoverOptions{MaxDimension: 256}
	first, err := engine.Compress(ctx, input, options)
	if err != nil {
		t.Fatal(err)
	}
	cached := &engine.cache.output[0]
	second, err := engine.Compress(ctx, input, options)
	if err != nil {
		t.Fatal(err)
	}
	if cached != &engine.cache.output[0] || !bytes.Equal(first, second) {
		t.Fatal("identical cover was not reused")
	}
	if &first[0] == cached || &second[0] == cached {
		t.Fatal("compression exposed cached bytes")
	}
	options.MaxDimension = 255
	third, err := engine.Compress(ctx, input, options)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, third) {
		t.Fatal("different cover options unexpectedly reused the cached output")
	}
}

func TestTargetDimensions(t *testing.T) {
	tests := []struct {
		name                  string
		width, height, limit  int
		wantWidth, wantHeight int
	}{
		{name: "landscape", width: 4078, height: 2734, limit: 1000, wantWidth: 1000, wantHeight: 670},
		{name: "portrait", width: 2734, height: 4078, limit: 1000, wantWidth: 670, wantHeight: 1000},
		{name: "no upscale", width: 600, height: 400, limit: 1000, wantWidth: 600, wantHeight: 400},
		{name: "disabled", width: 4078, height: 2734, limit: 0, wantWidth: 4078, wantHeight: 2734},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			width, height := targetDimensions(test.width, test.height, test.limit)
			if width != test.wantWidth || height != test.wantHeight {
				t.Fatalf("got %dx%d, want %dx%d", width, height, test.wantWidth, test.wantHeight)
			}
		})
	}
}

func TestQualityForSize(t *testing.T) {
	if quality := qualityForSize(1_117_911); quality != 91 {
		t.Fatalf("example cover quality = %d, want 91", quality)
	}
	if quality := qualityForSize(100_000_000); quality != 1 {
		t.Fatalf("large cover quality = %d, want clamped 1", quality)
	}
}

func TestCompressRejectsCanceledContext(t *testing.T) {
	engine := New()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	output, err := engine.Compress(ctx, loadExampleCover(t), domain.CoverOptions{MaxDimension: 256})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if len(output) != 0 {
		t.Fatal("canceled compression returned image data")
	}
}

func loadExampleCover(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "example.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func isProgressiveJPEG(data []byte) bool {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return false
	}
	for offset := 2; offset+1 < len(data); {
		if data[offset] != 0xff {
			return false
		}
		for offset < len(data) && data[offset] == 0xff {
			offset++
		}
		if offset >= len(data) {
			return false
		}
		marker := data[offset]
		offset++
		if marker == 0xc2 {
			return true
		}
		if marker == 0xc0 || marker == 0xda || marker == 0xd9 {
			return false
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd8 {
			continue
		}
		if offset+2 > len(data) {
			return false
		}
		length := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if length < 2 || offset+length > len(data) {
			return false
		}
		offset += length
	}
	return false
}
