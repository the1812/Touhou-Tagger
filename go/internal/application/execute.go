package application

import (
	"context"
	"fmt"
	"os"

	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type ExecutionResult struct {
	PathsUpdated bool
	Reusable     bool
	Written      int
	Renamed      int
	CoversSaved  int
	LRCFiles     int
	CoverPath    string
}

func (plan *Plan) Execute(ctx context.Context, events EventSink) (ExecutionResult, error) {
	result := ExecutionResult{Reusable: true}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := plan.preview.Issues.Err(); err != nil {
		return result, err
	}
	if err := plan.tag(ctx, &result, events); err != nil {
		return result, err
	}
	if path := plan.options.CoverPath; path != "" {
		if err := os.WriteFile(path, plan.options.Cover.Data, 0o644); err != nil {
			return result, fmt.Errorf("write cover %q: %w", path, err)
		}
		result.CoverPath = path
		result.CoversSaved = 1
	}
	candidate := plan.options.Candidate
	if candidate.Source != domain.LocalJSONSource {
		hint := ""
		if candidate.Name != "" && candidate.Name != plan.options.DefaultAlbumName {
			hint = candidate.Name
		}
		source := candidate.Source
		if source == plan.options.DefaultSource {
			source = ""
		}
		if err := config.SaveAlbumSelection(plan.preview.Directory, source, hint); err != nil {
			return result, err
		}
	}
	err := events.emit(domain.ProgressEvent{
		Stage: domain.StageComplete, Directory: plan.preview.Directory,
		Current: len(plan.preview.Items), Total: len(plan.preview.Items),
	})
	return result, err
}

func (plan *Plan) tag(ctx context.Context, result *ExecutionResult, events EventSink) error {
	items := plan.preview.Items
	if len(items) == 0 {
		return fmt.Errorf("write plan for %q is empty", plan.preview.Directory)
	}
	cover, err := plan.prepareCover(ctx, events)
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, exists := plan.writers[item.Format]; !exists {
			return fmt.Errorf("%w: no tag writer registered for %s file %q", domain.ErrUnsupportedFormat, item.Format, item.SourcePath)
		}
		if item.Format == domain.FormatFLAC && cover.Available() && !cover.IsJPEGOrPNG() {
			return fmt.Errorf("FLAC cover must be JPEG or PNG, got %s", cover.Format)
		}
	}
	options := tagio.WriteOptions{Config: plan.config, Cover: cover}
	if err := events.emit(domain.ProgressEvent{
		Stage: domain.StageRename, Directory: plan.preview.Directory, Total: len(items),
	}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := renameTwoPhase(items); err != nil {
		result.Reusable = false
		return err
	}
	result.PathsUpdated = true
	result.Renamed = plan.preview.RenameFiles
	outputs := make(map[int]string)
	for _, output := range plan.preview.Outputs {
		if output.Kind == OutputLRC {
			outputs[output.ItemIndex] = output.Path
		}
	}
	written := make([]bool, len(items))
	lyrics := make([]bool, len(items))
	err = processFiles(ctx, len(items), func(index int) error {
		item := items[index]
		if err := plan.writers[item.Format].Write(ctx, item.TargetPath, item.Metadata, options); err != nil {
			return fmt.Errorf("write metadata to %q: %w", item.TargetPath, err)
		}
		written[index] = true
		if path, exists := outputs[index]; exists {
			if err := os.WriteFile(path, []byte(item.Metadata.Lyric), 0o644); err != nil {
				return fmt.Errorf("write LRC %q: %w", path, err)
			}
			lyrics[index] = true
		}
		return nil
	}, func(index, completed int) error {
		return events.emit(domain.ProgressEvent{
			Stage: domain.StageWrite, Directory: plan.preview.Directory, Path: items[index].TargetPath,
			Current: completed, Total: len(items),
		})
	})
	for index := range items {
		if written[index] {
			result.Written++
		}
		if lyrics[index] {
			result.LRCFiles++
		}
	}
	return err
}

func (plan *Plan) prepareCover(ctx context.Context, events EventSink) (coverimage.Info, error) {
	cover := plan.options.Cover
	if !plan.preview.CompressCover {
		return cover, nil
	}
	if plan.coverProcessor == nil {
		return cover, fmt.Errorf("cover exceeds compression threshold but image codec is unavailable")
	}
	directory := plan.preview.Directory
	if err := events.emit(domain.ProgressEvent{Stage: domain.StageCompress, Directory: directory, Path: directory}); err != nil {
		return cover, err
	}
	data, err := plan.coverProcessor.Compress(ctx, cover.Data, domain.CoverOptions{MaxDimension: plan.config.CoverCompressResolution})
	if err != nil {
		return cover, fmt.Errorf("compress cover for %q: %w", directory, err)
	}
	cover = coverimage.Inspect(data)
	if cover.Err != nil {
		return cover, cover.Err
	}
	return cover, ctx.Err()
}

func (events EventSink) emit(event domain.ProgressEvent) error {
	if events != nil {
		if err := events(event); err != nil {
			return fmt.Errorf("emit %s progress: %w", event.Stage, err)
		}
	}
	return nil
}
