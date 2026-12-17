package cli

import (
	"context"
	"fmt"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func (runner *Runner) runTag(ctx context.Context) error {
	if err := runner.prepareRun(); err != nil {
		return err
	}
	if runner.options.Debug {
		if _, err := fmt.Fprintf(runner.output, "Touhou Tagger %s\nGo metadata config: %+v\n", runner.versionText(), runner.options.runtime().Metadata()); err != nil {
			return err
		}
	}
	return runner.runDirectories(ctx, runner.tagDirectory)
}

func (runner *Runner) tagDirectory(
	ctx context.Context,
	directory string,
	batch bool,
) error {
	if err := runner.reportProgress(domain.ProgressEvent{Stage: domain.StageScan, Directory: directory}); err != nil {
		return err
	}
	album, err := application.OpenAlbum(ctx, directory, runner.options.runtime())
	if err != nil {
		return err
	}
	options := album.Options
	options.Interactive = options.Interactive && !runner.options.NoInteractive
	service := runner.baseService.With(options.Metadata(), runner.reportProgress)
	scan := album.Scan
	albumName := album.Name
	if !batch && options.Interactive {
		answer, err := runner.prompt(ctx, fmt.Sprintf("请输入专辑名称(%s): ", albumName))
		if err != nil {
			return err
		}
		if answer != "" {
			albumName = answer
		}
	}
	candidate := domain.AlbumCandidate{ID: scan.MetadataPath, Name: albumName, Source: domain.LocalJSONSource}
	if scan.MetadataPath == "" {
		candidates, err := service.SearchCandidates(ctx, albumName, application.SearchOptions{})
		if err != nil {
			return err
		}
		var selected bool
		candidate, selected, err = runner.selectCandidate(ctx, candidates, albumName, options.Interactive)
		if err != nil {
			return err
		}
		if !selected {
			return nil
		}
	}
	data, err := service.GetAlbumMetadata(ctx, scan, candidate)
	if err != nil {
		return err
	}
	if candidate.Source == domain.LocalJSONSource && len(data.Metadata) > 0 {
		candidate.Name = data.Metadata[0].Album
	}
	draft := service.NewPlanDraft(ctx, album, candidate, data, runner.defaultSource)
	for _, issue := range draft.Issues().Tracks {
		if issue.Code == application.EmptyArtists {
			if _, err := fmt.Fprintf(runner.errors, "警告：曲目 %d 没有艺术家。\n", issue.Index+1); err != nil {
				return err
			}
		}
	}
	if _, err := draft.Execute(ctx, runner.reportProgress); err != nil {
		return err
	}

	_, err = fmt.Fprintf(runner.errors, "成功写入了专辑信息: %s\n", candidate.Name)
	return err
}
