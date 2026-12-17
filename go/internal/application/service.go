package application

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	albumfs "github.com/the1812/Touhou-Tagger/go/internal/filesystem"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type EventSink func(domain.ProgressEvent) error

type Dependencies struct {
	Sources        source.Registry
	Readers        tagio.Readers
	Writers        tagio.Writers
	CoverProcessor tagio.CoverProcessor
}

type Service struct {
	sources        source.Registry
	readers        tagio.Readers
	writers        tagio.Writers
	coverProcessor tagio.CoverProcessor
	config         domain.MetadataConfig
	events         EventSink
}

func NewService(deps Dependencies) *Service {
	return &Service{
		sources:        slices.Clone(deps.Sources),
		readers:        maps.Clone(deps.Readers),
		writers:        maps.Clone(deps.Writers),
		coverProcessor: deps.CoverProcessor,
	}
}

func (service *Service) Sources() source.Registry { return slices.Clone(service.sources) }

func (service *Service) Config() domain.MetadataConfig { return service.config.Clone() }

func (service *Service) With(config domain.MetadataConfig, events EventSink) *Service {
	clone := *service
	clone.config = config.Clone()
	clone.events = events
	return &clone
}

type AlbumMetadata struct {
	Metadata    []domain.Metadata
	Cover       coverimage.Info
	CoverSource string
}

type SearchOptions struct {
	IncludeThumbnails bool
}

func (service *Service) ScanAlbum(
	ctx context.Context,
	directory string,
) (domain.AlbumScan, error) {
	if err := service.events.emit(domain.ProgressEvent{Stage: domain.StageScan, Directory: directory}); err != nil {
		return domain.AlbumScan{}, err
	}
	return albumfs.ScanAlbum(ctx, directory)
}

func (service *Service) SearchCandidates(
	ctx context.Context,
	query string,
	options SearchOptions,
) ([]domain.AlbumCandidate, error) {
	sourceName := service.config.Source
	metadataSource, exists := service.sources.FindSourceByID(sourceName)
	if !exists {
		return nil, fmt.Errorf("metadata source %q is not registered", sourceName)
	}
	searchable, ok := metadataSource.(source.SearchableSource)
	if !ok {
		return nil, fmt.Errorf("metadata source %q does not support search", sourceName)
	}
	if err := service.events.emit(domain.ProgressEvent{Stage: domain.StageSearch, Message: query}); err != nil {
		return nil, err
	}
	requestCtx := service.requestContext(ctx)
	return searchable.SearchCandidates(requestCtx, query, source.SearchOptions{
		IncludeThumbnails: options.IncludeThumbnails,
	})
}

func ReadLocalCover(path string) (coverimage.Info, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return coverimage.Info{}, fmt.Errorf("read local cover %q: %w", path, err)
	}
	cover := coverimage.Inspect(data)
	if cover.Err != nil {
		return coverimage.Info{}, fmt.Errorf("read local cover %q: %w", path, cover.Err)
	}
	if !cover.IsJPEGOrPNG() {
		return coverimage.Info{}, fmt.Errorf("local cover %q must be JPEG or PNG", path)
	}
	return cover, nil
}

func (service *Service) GetAlbumMetadata(
	ctx context.Context,
	scan domain.AlbumScan,
	candidate domain.AlbumCandidate,
) (AlbumMetadata, error) {
	if len(scan.AudioFiles) == 0 {
		return AlbumMetadata{}, fmt.Errorf("%w in %q", domain.ErrNoAudio, scan.Directory)
	}
	var cover coverimage.Info
	if scan.CoverPath != "" {
		var err error
		cover, err = ReadLocalCover(scan.CoverPath)
		if err != nil {
			return AlbumMetadata{}, err
		}
	}
	metadataSourceName := candidate.Source
	metadataID := candidate.ID
	if scan.MetadataPath != "" {
		metadataSourceName = domain.LocalJSONSource
		metadataID = scan.MetadataPath
	}
	metadataSource, exists := service.sources.FindSourceByID(metadataSourceName)
	if !exists {
		return AlbumMetadata{}, fmt.Errorf("metadata source %q is not registered", metadataSourceName)
	}
	if err := service.events.emit(domain.ProgressEvent{Stage: domain.StageFetch, Directory: scan.Directory, Message: metadataID}); err != nil {
		return AlbumMetadata{}, err
	}
	requestCtx := service.requestContext(ctx)
	metadata, err := metadataSource.GetMetadata(requestCtx, metadataID, source.FetchOptions{
		Cover: cover.Data,
		Lyric: service.config.Lyric,
	})
	if err != nil {
		return AlbumMetadata{}, err
	}
	coverSource := "local"
	if !cover.Available() {
		coverSource = metadataSourceName
		if len(metadata) > 0 {
			cover = coverimage.Inspect(metadata[0].CoverImage)
		}
	}
	return AlbumMetadata{Metadata: metadata, Cover: cover, CoverSource: coverSource}, nil
}

func (service *Service) requestContext(ctx context.Context) context.Context {
	return source.WithRequestPolicy(ctx, source.RequestPolicy{
		Timeout: time.Duration(service.config.Timeout) * time.Second,
		Retry:   service.config.Retry,
	})
}
