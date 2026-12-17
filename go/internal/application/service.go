package application

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	albumfs "github.com/the1812/Touhou-Tagger/go/internal/filesystem"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

type EventSink func(domain.ProgressEvent) error

type Service struct {
	Sources        source.Registry
	Readers        tagio.Readers
	Writers        tagio.Writers
	CoverProcessor tagio.CoverProcessor
	Config         domain.MetadataConfig
	Events         EventSink
}

func (service *Service) With(config domain.MetadataConfig, events EventSink) *Service {
	clone := *service
	clone.Config = config
	if config.Lyric != nil {
		lyric := *config.Lyric
		clone.Config.Lyric = &lyric
	}
	clone.Events = events
	return &clone
}

type AlbumMetadata struct {
	Metadata    []domain.Metadata
	Cover       []byte
	CoverSource string
}

type SearchOptions struct {
	IncludeThumbnails bool
}

func (service *Service) ScanAlbum(
	ctx context.Context,
	directory string,
) (domain.AlbumScan, error) {
	if err := service.emit(domain.ProgressEvent{Stage: domain.StageScan, Directory: directory}); err != nil {
		return domain.AlbumScan{}, err
	}
	return albumfs.ScanAlbum(ctx, directory)
}

func (service *Service) SearchCandidates(
	ctx context.Context,
	query string,
	sourceName string,
	options SearchOptions,
) ([]domain.AlbumCandidate, error) {
	metadataSource, exists := service.Sources[sourceName]
	if !exists {
		return nil, fmt.Errorf("metadata source %q is not registered", sourceName)
	}
	if err := service.emit(domain.ProgressEvent{Stage: domain.StageSearch, Message: query}); err != nil {
		return nil, err
	}
	requestCtx := service.requestContext(ctx)
	return metadataSource.SearchCandidates(requestCtx, query, source.SearchOptions{
		IncludeThumbnails: options.IncludeThumbnails,
	})
}

func ReadLocalCover(path string) ([]byte, error) {
	cover, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read local cover %q: %w", path, err)
	}
	if mime := http.DetectContentType(cover); mime != "image/jpeg" && mime != "image/png" {
		return nil, fmt.Errorf("local cover %q must be JPEG or PNG", path)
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
	var cover []byte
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
		metadataSourceName = "local-json"
		metadataID = scan.MetadataPath
	}
	metadataSource, exists := service.Sources[metadataSourceName]
	if !exists {
		return AlbumMetadata{}, fmt.Errorf("metadata source %q is not registered", metadataSourceName)
	}
	if err := service.emit(domain.ProgressEvent{Stage: domain.StageFetch, Directory: scan.Directory, Message: metadataID}); err != nil {
		return AlbumMetadata{}, err
	}
	requestCtx := service.requestContext(ctx)
	metadata, err := metadataSource.GetMetadata(requestCtx, metadataID, source.FetchOptions{
		Cover: cover,
		Lyric: service.Config.Lyric,
	})
	if err != nil {
		return AlbumMetadata{}, err
	}
	coverSource := "local"
	if len(cover) == 0 {
		coverSource = metadataSourceName
		if len(metadata) > 0 {
			cover = metadata[0].CoverImage
		}
	}
	return AlbumMetadata{Metadata: metadata, Cover: cover, CoverSource: coverSource}, nil
}

func (service *Service) requestContext(ctx context.Context) context.Context {
	return source.WithRequestPolicy(ctx, source.RequestPolicy{
		Timeout: time.Duration(service.Config.Timeout) * time.Second,
		Retry:   service.Config.Retry,
	})
}

func (service *Service) emit(event domain.ProgressEvent) error {
	return service.Events.emit(event)
}
