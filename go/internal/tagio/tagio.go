package tagio

import (
	"context"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type CoverProcessor interface {
	Compress(context.Context, []byte, domain.CoverOptions) ([]byte, error)
}

type ReadOptions struct {
	IncludeRaw bool
}

type ReadResult struct {
	Metadata domain.Metadata
	Raw      any
}

type Reader interface {
	Read(context.Context, string, domain.MetadataConfig, ReadOptions) (ReadResult, error)
}

type WriteOptions struct {
	Config domain.MetadataConfig
	Cover  coverimage.Info
}

type Writer interface {
	Write(context.Context, string, domain.Metadata, WriteOptions) error
}

type Readers map[domain.AudioFormat]Reader

type Writers map[domain.AudioFormat]Writer
