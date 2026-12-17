package source

import (
	"context"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

const MaxSearchCount = 20

type SearchOptions struct {
	IncludeThumbnails bool
}

type FetchOptions struct {
	Cover []byte
	Lyric *domain.LyricConfig
}

type MetadataSource interface {
	ID() string
	Name() string
	GetMetadata(context.Context, string, FetchOptions) ([]domain.Metadata, error)
}

type SearchableSource interface {
	MetadataSource
	SearchCandidates(context.Context, string, SearchOptions) ([]domain.AlbumCandidate, error)
}

type Registry []MetadataSource

func (registry Registry) FindSourceByID(id string) (MetadataSource, bool) {
	for _, provider := range registry {
		if provider.ID() == id {
			return provider, true
		}
	}
	return nil, false
}

func (registry Registry) ListSearchableSources() []SearchableSource {
	var searchable []SearchableSource
	for _, provider := range registry {
		if item, ok := provider.(SearchableSource); ok {
			searchable = append(searchable, item)
		}
	}
	return searchable
}
