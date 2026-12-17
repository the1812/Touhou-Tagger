package application

import (
	"context"
	"slices"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type PlanOptions struct {
	Candidate        domain.AlbumCandidate
	DefaultAlbumName string
	DefaultSource    string
	Cover            coverimage.Info
	CoverPath        string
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

func (service *Service) buildPlan(
	ctx context.Context,
	scan domain.AlbumScan,
	metadata []domain.Metadata,
	options PlanOptions,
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
	value := service.config
	preview.CompressCover = shouldCompressCover(options.Cover, value)
	preview.Outputs = lyricOutputs(preview, value)
	preview.LRCFiles = len(preview.Outputs)
	if options.CoverPath != "" {
		preview.Outputs = append(preview.Outputs, PlanOutput{
			Kind:      OutputCover,
			Path:      options.CoverPath,
			ItemIndex: -1,
			Replace:   scan.CoverPath != "" && pathKey(options.CoverPath) == pathKey(scan.CoverPath),
		})
	}
	preview.Issues = PlanIssues{
		CoverError: options.Cover.Err,
		Conflicts:  InspectPlanOutputs(preview.Outputs),
		Tracks:     inspectTracks(tracks, len(scan.AudioFiles)),
	}
	return &Plan{
		preview: preview, options: options, config: value,
		writers: service.writers, coverProcessor: service.coverProcessor,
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

func shouldCompressCover(cover coverimage.Info, value domain.MetadataConfig) bool {
	if !cover.Available() {
		return false
	}
	if value.CoverCompressSize > 0 && float64(len(cover.Data)) > value.CoverCompressSize*1024*1024 {
		return true
	}
	return value.CoverCompressResolution > 0 &&
		(cover.Width > value.CoverCompressResolution || cover.Height > value.CoverCompressResolution)
}
