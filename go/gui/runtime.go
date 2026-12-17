package main

import (
	"github.com/the1812/Touhou-Tagger/go/gui/internal/bridge"
	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/bootstrap"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

func runtimeOptions(
	coverProcessor tagio.CoverProcessor,
) (bridge.ServiceFactory, []bridge.SourceOption, error) {
	baseService, err := bootstrap.NewService(bootstrap.Options{
		CoverProcessor: coverProcessor,
	})
	if err != nil {
		return nil, nil, err
	}
	factory := func(
		config domain.MetadataConfig,
		events application.EventSink,
	) (*application.Service, error) {
		return baseService.With(config, events), nil
	}
	return factory, []bridge.SourceOption{
		{Value: "thb-wiki", Label: "THBWiki", SupportsSearch: true},
		{Value: "doujin-meta", Label: "Doujin Meta", SupportsSearch: true},
		{Value: "music-brainz", Label: "MusicBrainz", SupportsSearch: true},
		{Value: "discogs", Label: "Discogs", SupportsSearch: true},
		{Value: "local-json", Label: "本地 metadata.json", SupportsSearch: false},
	}, nil
}
