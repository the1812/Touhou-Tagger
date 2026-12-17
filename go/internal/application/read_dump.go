package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type MetadataDump struct {
	Metadata []domain.Metadata
	Raw      []any
	JSON     []byte
}

func (dump MetadataDump) Cover() []byte {
	for _, item := range dump.Metadata {
		if len(item.CoverImage) > 0 {
			return item.CoverImage
		}
	}
	return nil
}

func (service *Service) ReadDump(ctx context.Context, scan domain.AlbumScan, includeRaw bool) (MetadataDump, error) {
	files := scan.AudioFiles
	dump := MetadataDump{Metadata: make([]domain.Metadata, len(files))}
	if includeRaw {
		dump.Raw = make([]any, len(files))
	}
	err := processFiles(ctx, len(files), func(index int) error {
		audio := files[index]
		reader, exists := service.readers[audio.Format]
		if !exists {
			return fmt.Errorf("%w: no tag reader registered for %s file %q", domain.ErrUnsupportedFormat, audio.Format, audio.Path)
		}
		result, err := reader.Read(ctx, audio.Path, service.config, tagio.ReadOptions{IncludeRaw: includeRaw})
		if err != nil {
			return fmt.Errorf("read metadata from %q: %w", audio.Path, err)
		}
		dump.Metadata[index] = result.Metadata
		if includeRaw {
			dump.Raw[index] = result.Raw
		}
		return nil
	}, func(index, completed int) error {
		return service.events.emit(domain.ProgressEvent{
			Stage: domain.StageRead, Directory: scan.Directory, Path: files[index].Path,
			Current: completed, Total: len(files),
		})
	})
	if err != nil {
		return MetadataDump{}, err
	}
	serializable := make([]domain.Metadata, len(dump.Metadata))
	for index, item := range dump.Metadata {
		serializable[index] = item.WithoutCover()
	}
	dump.JSON, err = json.MarshalIndent(domain.SimplifyMetadata(serializable), "", "  ")
	if err != nil {
		return MetadataDump{}, fmt.Errorf("encode metadata.json: %w", err)
	}
	return dump, nil
}
