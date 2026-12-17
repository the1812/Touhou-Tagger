package application

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type DumpOptions struct {
	Cover      bool
	Debug      bool
	OutputPath string
}

func (service *Service) DumpMetadata(
	ctx context.Context,
	scan domain.AlbumScan,
	options DumpOptions,
) ([]domain.Metadata, error) {
	dump, err := service.ReadDump(ctx, scan, options.Debug)
	if err != nil {
		return nil, err
	}
	if err := service.saveDump(ctx, scan, dump, options); err != nil {
		return nil, err
	}
	return dump.Metadata, nil
}

func (service *Service) saveDump(ctx context.Context, scan domain.AlbumScan, dump MetadataDump, options DumpOptions) error {
	if len(scan.AudioFiles) == 0 {
		return fmt.Errorf("%w in %q", domain.ErrNoAudio, scan.Directory)
	}
	output := options.OutputPath
	if output == "" {
		output = filepath.Join(scan.Directory, "metadata.json")
	}
	for _, audio := range scan.AudioFiles {
		if pathKey(output) == pathKey(audio.Path) {
			return fmt.Errorf("metadata output cannot replace audio file %q", audio.Path)
		}
	}
	cover := dump.Cover()
	var coverPath string
	if options.Cover && len(cover) > 0 {
		info := coverimage.Inspect(cover)
		if info.Err != nil {
			return info.Err
		}
		coverPath = info.Path(filepath.Dir(output))
		if pathKey(output) == pathKey(coverPath) {
			return fmt.Errorf("metadata and cover output paths must differ: %q", output)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.WriteFile(output, dump.JSON, 0o644); err != nil {
		return fmt.Errorf("write metadata.json: %w", err)
	}
	if options.Debug {
		data, err := json.MarshalIndent(dump.Raw, "", "  ")
		if err != nil {
			return fmt.Errorf("encode metadata.debug.json: %w", err)
		}
		if err := os.WriteFile(filepath.Join(scan.Directory, "metadata.debug.json"), data, 0o644); err != nil {
			return fmt.Errorf("write metadata.debug.json: %w", err)
		}
	}
	if coverPath != "" {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.WriteFile(coverPath, cover, 0o644); err != nil {
			return fmt.Errorf("write cover %q: %w", coverPath, err)
		}
	}
	if err := service.events.emit(domain.ProgressEvent{
		Stage:     domain.StageComplete,
		Directory: scan.Directory,
		Current:   len(dump.Metadata),
		Total:     len(dump.Metadata),
	}); err != nil {
		return err
	}
	return nil
}
