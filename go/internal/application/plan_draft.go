package application

import (
	"context"
	"slices"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type AlbumEdit struct {
	Title      string
	AlbumOrder string
	Artists    []string
	Year       string
	Genres     []string
}

type TrackEdit struct {
	DiscNumber  string
	TrackNumber string
	Title       string
	Artists     []string
	Comments    string
}

type DraftPreview struct {
	PlanPreview
	Source       string
	CoverSource  string
	Cover        CoverInfo
	SaveCover    bool
	CanSaveCover bool
	WriteFiles   int
}

type PlanDraft struct {
	service     *Service
	scan        domain.AlbumScan
	tracks      []domain.Metadata
	options     PlanOptions
	cover       CoverInfo
	coverSource string
	plan        *Plan
	buildErr    error
}

func (service *Service) NewPlanDraft(
	ctx context.Context,
	album Album,
	candidate domain.AlbumCandidate,
	data AlbumMetadata,
	defaultSource string,
) *PlanDraft {
	draft := &PlanDraft{
		service:     service,
		scan:        album.Scan,
		tracks:      slices.Clone(data.Metadata),
		coverSource: data.CoverSource,
		options:     PlanOptions{Candidate: candidate, DefaultAlbumName: album.Name, DefaultSource: defaultSource},
	}
	draft.scan.AudioFiles = slices.Clone(album.Scan.AudioFiles)
	if len(data.Cover) > 0 {
		draft.cover = InspectCover(data.Cover)
		for index := range draft.tracks {
			draft.tracks[index].CoverImage = data.Cover
		}
	}
	draft.SetSaveCover(ctx, album.Options.Cover)
	return draft
}

func (draft *PlanDraft) Directory() string { return draft.scan.Directory }
func (draft *PlanDraft) Cover() CoverInfo  { return draft.cover }
func (draft *PlanDraft) TrackCount() int   { return len(draft.tracks) }

func (draft *PlanDraft) UpdateAlbum(ctx context.Context, album AlbumEdit) {
	for index := range draft.tracks {
		item := &draft.tracks[index]
		item.Album = album.Title
		item.AlbumOrder = album.AlbumOrder
		item.AlbumArtists = slices.Clone(album.Artists)
		item.Year = album.Year
		item.Genres = slices.Clone(album.Genres)
	}
	draft.rebuild(ctx, true)
}

func (draft *PlanDraft) UpdateTrack(ctx context.Context, index int, track TrackEdit) {
	item := &draft.tracks[index]
	item.DiscNumber = track.DiscNumber
	item.TrackNumber = track.TrackNumber
	item.Title = track.Title
	item.Artists = slices.Clone(track.Artists)
	item.Comments = track.Comments
	draft.rebuild(ctx, true)
}

func (draft *PlanDraft) SetSaveCover(ctx context.Context, enabled bool) {
	draft.options.Cover = nil
	if enabled && draft.cover.Available() {
		path := draft.scan.CoverPath
		if path == "" {
			path = draft.cover.path(draft.scan.Directory)
		}
		draft.options.Cover = &CoverOutput{Path: path, Data: draft.cover.Data}
	}
	draft.rebuild(ctx, true)
}

func (draft *PlanDraft) rebuild(ctx context.Context, emit bool) {
	draft.plan, draft.buildErr = draft.service.buildPlan(ctx, draft.scan, draft.tracks, draft.options, draft.cover.Err, emit)
}

func (draft *PlanDraft) Issues() PlanIssues {
	if draft.plan != nil {
		return draft.plan.Preview().Issues
	}
	return PlanIssues{
		BuildError: draft.buildErr,
		CoverError: draft.cover.Err,
		Tracks:     inspectTracks(draft.tracks, len(draft.scan.AudioFiles)),
	}
}

func (draft *PlanDraft) CanExecute() bool {
	return draft.plan != nil && draft.plan.Preview().Issues.Err() == nil
}

func (draft *PlanDraft) Preview() DraftPreview {
	preview := DraftPreview{
		Source:       draft.options.Candidate.Source,
		CoverSource:  draft.coverSource,
		Cover:        draft.cover,
		CanSaveCover: draft.cover.Available(),
		SaveCover:    draft.options.Cover != nil,
	}
	if draft.plan != nil {
		preview.PlanPreview = draft.plan.Preview()
		preview.WriteFiles = len(preview.Items)
		return preview
	}
	preview.Issues = draft.Issues()
	preview.Directory = draft.scan.Directory
	preview.Items = make([]domain.PlanItem, max(len(draft.tracks), len(draft.scan.AudioFiles)))
	for index, file := range draft.scan.AudioFiles {
		preview.Items[index].SourcePath = file.Path
		preview.Items[index].Format = file.Format
	}
	for index, track := range draft.tracks {
		preview.Items[index].Metadata = track.Clone()
	}
	return preview
}

func (draft *PlanDraft) Execute(ctx context.Context, events EventSink) (ExecutionResult, error) {
	if draft.buildErr != nil {
		return ExecutionResult{Reusable: true}, draft.buildErr
	}
	preview := draft.plan.Preview()
	result, err := draft.plan.Execute(ctx, events)
	if result.PathsUpdated {
		for index, item := range preview.Items {
			draft.scan.AudioFiles[index].Path = item.TargetPath
		}
	}
	if result.CoverPath != "" {
		draft.scan.CoverPath = result.CoverPath
	}
	candidate := draft.options.Candidate
	if err == nil && candidate.Source != "local-json" && candidate.Name != "" {
		draft.options.DefaultAlbumName = candidate.Name
	}
	if result.Reusable {
		draft.rebuild(context.WithoutCancel(ctx), false)
	}
	return result, err
}
