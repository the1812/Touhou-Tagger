package bootstrap

import (
	"net/http"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
	"github.com/the1812/Touhou-Tagger/go/internal/source/discogs"
	"github.com/the1812/Touhou-Tagger/go/internal/source/doujinmeta"
	"github.com/the1812/Touhou-Tagger/go/internal/source/localjson"
	"github.com/the1812/Touhou-Tagger/go/internal/source/musicbrainz"
	"github.com/the1812/Touhou-Tagger/go/internal/source/thbwiki"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
	flactag "github.com/the1812/Touhou-Tagger/go/internal/tagio/flac"
	id3tag "github.com/the1812/Touhou-Tagger/go/internal/tagio/id3"
)

const (
	DefaultTHBWikiURL    = "https://thwiki.cc"
	DefaultDoujinMetaURL = "https://doujin-meta.vercel.app"
)

type Options struct {
	Config         domain.MetadataConfig
	Events         application.EventSink
	CoverProcessor tagio.CoverProcessor
	Client         *http.Client
	Sources        source.Registry
	THBWikiURL     string
	DoujinMetaURL  string
	LyricsCache    *thbwiki.LyricsCache
}

func NewService(options Options) (*application.Service, error) {
	sources := options.Sources
	if sources == nil {
		client := options.Client
		if client == nil {
			client = &http.Client{}
		}
		thbWikiURL := options.THBWikiURL
		if thbWikiURL == "" {
			thbWikiURL = DefaultTHBWikiURL
		}
		doujinMetaURL := options.DoujinMetaURL
		if doujinMetaURL == "" {
			doujinMetaURL = DefaultDoujinMetaURL
		}
		thbWiki, err := thbwiki.New(client, thbWikiURL)
		if err != nil {
			return nil, err
		}
		if options.LyricsCache != nil {
			thbWiki.SetLyricsCache(options.LyricsCache)
		}
		doujinMeta, err := doujinmeta.New(client, doujinMetaURL)
		if err != nil {
			return nil, err
		}
		sources = source.Registry{
			thbWiki,
			doujinMeta,
			musicbrainz.New(client),
			discogs.New(client),
			localjson.Source{},
		}
	}
	return application.NewService(application.Dependencies{
		CoverProcessor: options.CoverProcessor,
		Sources:        sources,
		Readers: tagio.Readers{
			domain.FormatMP3:  id3tag.Reader{},
			domain.FormatFLAC: flactag.Reader{},
		},
		Writers: tagio.Writers{
			domain.FormatMP3:  id3tag.Writer{},
			domain.FormatFLAC: flactag.Writer{},
		},
	}).With(options.Config, options.Events), nil
}
