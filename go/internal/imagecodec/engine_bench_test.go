package imagecodec

import (
	"context"
	"testing"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func BenchmarkResize(b *testing.B) {
	input := loadExampleCover(b)
	decoded, _, err := coverimage.Decode(input)
	if err != nil {
		b.Fatal(err)
	}
	img := toStraightRGBA(decoded)
	b.ReportAllocs()
	b.SetBytes(int64(len(img.Pix)))
	for b.Loop() {
		if _, err := resizeCover(b.Context(), img, 1000, 670); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJPEG(b *testing.B) {
	input := loadExampleCover(b)
	decoded, _, err := coverimage.Decode(input)
	if err != nil {
		b.Fatal(err)
	}
	img, err := resizeCover(b.Context(), toStraightRGBA(decoded), 1000, 670)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(img.Pix)))
	for b.Loop() {
		if _, err := encodeJPEG(img, qualityForSize(len(input))); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCompressReuse(b *testing.B) {
	ctx := context.Background()
	input := loadExampleCover(b)
	engine := New()
	options := domain.CoverOptions{MaxDimension: 1000}
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	var output []byte
	for b.Loop() {
		engine.cache = coverCache{}
		var err error
		output, err = engine.Compress(ctx, input, options)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(len(output)), "output-B")
}

func BenchmarkCompressCachedCover(b *testing.B) {
	ctx := context.Background()
	input := loadExampleCover(b)
	engine := New()
	options := domain.CoverOptions{MaxDimension: 1000}
	if _, err := engine.Compress(ctx, input, options); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	for b.Loop() {
		if _, err := engine.Compress(ctx, input, options); err != nil {
			b.Fatal(err)
		}
	}
}
