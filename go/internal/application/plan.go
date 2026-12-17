package application

import (
	"context"
	"maps"
	"slices"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type CoverOutput struct {
	Path string
	Data []byte
}

type PlanOptions struct {
	Candidate        domain.AlbumCandidate
	DefaultAlbumName string
	DefaultSource    string
	Cover            *CoverOutput
}

type PlanPreview struct {
	Directory     string
	Items         []domain.PlanItem
	Outputs       []PlanOutput
	Issues        PlanIssues
	CompressCover bool
	RenameFiles   int
	LRCFiles      int
}

type Plan struct {
	preview        PlanPreview
	options        PlanOptions
	config         domain.MetadataConfig
	writers        tagio.Writers
	coverProcessor tagio.CoverProcessor
}

func (service *Service) CreatePlan(
	ctx context.Context,
	scan domain.AlbumScan,
	metadata []domain.Metadata,
	options PlanOptions,
) (*Plan, error) {
	return service.buildPlan(ctx, scan, metadata, options, nil, true)
}

func (service *Service) buildPlan(
	ctx context.Context,
	scan domain.AlbumScan,
	metadata []domain.Metadata,
	options PlanOptions,
	coverErr error,
	emit bool,
) (*Plan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tracks := make([]domain.Metadata, len(metadata))
	for index, item := range metadata {
		tracks[index] = item.Clone()
	}
	preview, err := createPreview(scan, tracks)
	if err != nil {
		return nil, err
	}
	value := service.Config
	if value.Lyric != nil {
		lyric := *value.Lyric
		value.Lyric = &lyric
	}
	if len(preview.Items) > 0 && value.CoverCompressSize > 0 {
		preview.CompressCover = float64(len(preview.Items[0].Metadata.CoverImage)) > value.CoverCompressSize*1024*1024
	}
	preview.Outputs = lyricOutputs(preview, value)
	preview.LRCFiles = len(preview.Outputs)
	if options.Cover != nil {
		cover := *options.Cover
		options.Cover = &cover
		preview.Outputs = append(preview.Outputs, PlanOutput{
			Kind:      OutputCover,
			Path:      cover.Path,
			ItemIndex: -1,
			Replace:   scan.CoverPath != "" && pathKey(cover.Path) == pathKey(scan.CoverPath),
		})
	}
	preview.Issues = PlanIssues{
		CoverError: coverErr,
		Conflicts:  InspectPlanOutputs(preview.Outputs),
		Tracks:     inspectTracks(tracks, len(scan.AudioFiles)),
	}
	if emit {
		if err := service.emit(domain.ProgressEvent{
			Stage: domain.StagePlan, Directory: scan.Directory, Total: len(preview.Items),
		}); err != nil {
			return nil, err
		}
	}
	return &Plan{
		preview: preview, options: options, config: value,
		writers: maps.Clone(service.Writers), coverProcessor: service.CoverProcessor,
	}, nil
}

func (plan *Plan) Preview() PlanPreview {
	preview := plan.preview
	preview.Items = slices.Clone(preview.Items)
	for index := range preview.Items {
		preview.Items[index].Metadata = preview.Items[index].Metadata.Clone()
	}
	preview.Outputs = slices.Clone(preview.Outputs)
	preview.Issues = preview.Issues.clone()
	return preview
}
