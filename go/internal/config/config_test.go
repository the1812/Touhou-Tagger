package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func TestSharedConfigRoundTrip(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	value := DefaultSettings()
	value.LyricEnabled = true
	value.CoverCompressSize = 2
	value.CoverCompressResolution = 1000
	if err := Save(value); err != nil {
		t.Fatal(err)
	}
	actual, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, value) {
		t.Fatalf("Load() = %#v, want %#v", actual, value)
	}
}

func TestAlbumSelectionPreservesUnknownFieldsAndZeroOverrides(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "thtag.json")
	input := []byte(`{"source":"thb-wiki","coverCompressResolution":0,"future":{"keep":true}}`)
	if err := os.WriteFile(path, input, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SaveAlbumSelection(directory, "doujin-meta", "Selected Album"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var future map[string]bool
	if err := json.Unmarshal(raw["future"], &future); err != nil || !future["keep"] {
		t.Fatalf("future field changed: %s (%v)", raw["future"], err)
	}
	options, err := LoadAlbum(directory)
	if err != nil {
		t.Fatal(err)
	}
	if options.DefaultAlbumHint != "Selected Album" || options.Source == nil || *options.Source != "doujin-meta" || options.CoverCompressResolution == nil || *options.CoverCompressResolution != 0 {
		t.Fatalf("unexpected album options: %#v", options)
	}
	if err := SaveAlbumSelection(directory, "", ""); err != nil {
		t.Fatal(err)
	}
	options, err = LoadAlbum(directory)
	if err != nil {
		t.Fatal(err)
	}
	if options.DefaultAlbumHint != "Selected Album" || options.Source != nil {
		t.Fatalf("source-only selection changed the album hint: %#v", options)
	}
}

func TestResolveAlbumAppliesMetadataAndRunOverrides(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(directory, "thtag.json"),
		[]byte(`{
			"defaultAlbumHint":"Selected Album",
			"source":"doujin-meta",
			"interactive":false,
			"cover":false,
			"lyric":true,
			"lyricType":"mixed",
			"lyricOutput":"lrc",
			"lyricTime":false,
			"lyricCacheSize":32,
			"translationSeparator":" | ",
			"commentLanguage":"jpn",
			"coverCompressSize":0,
			"coverCompressResolution":0,
			"separator":"; ",
			"timeout":12,
			"retry":2
		}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	base := DefaultSettings()
	base.CoverCompressSize = 2
	base.CoverCompressResolution = 1000
	actual, err := ResolveAlbum(directory, RuntimeOptions{StoredSettings: base, Interactive: true, Cover: true})
	if err != nil {
		t.Fatal(err)
	}
	if actual.DefaultAlbumHint != "Selected Album" ||
		actual.Interactive ||
		actual.Cover {
		t.Fatalf("unexpected run options: %#v", actual)
	}
	if actual.Source != "doujin-meta" ||
		!actual.LyricEnabled ||
		actual.CommentLanguage != "jpn" ||
		actual.CoverCompressSize != 0 ||
		actual.CoverCompressResolution != 0 ||
		actual.Separator != "; " ||
		actual.Timeout != 12 ||
		actual.Retry != 2 {
		t.Fatalf("unexpected metadata config: %#v", actual)
	}
	if actual.Lyric.Type != domain.LyricMixed ||
		actual.Lyric.Output != domain.LyricLRC ||
		actual.Lyric.Time ||
		actual.Lyric.MaxCacheSize != 32 ||
		actual.Lyric.TranslationSeparator != " | " {
		t.Fatalf("unexpected lyric config: %#v", actual.Lyric)
	}
}

func TestResolveAlbumCanDisableLyrics(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "thtag.json"), []byte(`{"lyric":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	base := DefaultSettings()
	lyric := domain.DefaultLyricConfig()
	base.Lyric = lyric
	base.LyricEnabled = true
	actual, err := ResolveAlbum(directory, RuntimeOptions{StoredSettings: base})
	if err != nil {
		t.Fatal(err)
	}
	if actual.Metadata().Lyric != nil || actual.Lyric != lyric {
		t.Fatalf("ResolveAlbum() metadata = %#v, want disabled lyrics with preferences", actual)
	}
}

func TestResolveAlbumRejectsExplicitInvalidOverrides(t *testing.T) {
	for name, input := range map[string]string{
		"empty separator":    `{"separator":""}`,
		"invalid lyric type": `{"lyric":false,"lyricType":"invalid"}`,
		"negative cover":     `{"coverCompressSize":-1}`,
		"zero timeout":       `{"timeout":0}`,
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			if err := os.WriteFile(filepath.Join(directory, "thtag.json"), []byte(input), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := ResolveAlbum(directory, RuntimeOptions{StoredSettings: DefaultSettings()}); err == nil {
				t.Fatal("ResolveAlbum() accepted invalid album config")
			}
		})
	}
}

func TestLoadLegacyConfigKeepsLyricsDisabled(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		path,
		[]byte(`{
			"lyric":{
				"type":"mixed",
				"output":"lrc",
				"time":false,
				"translationSeparator":" | ",
				"maxCacheSize":32
			},
			"source":"thb-wiki",
			"commentLanguage":"zho",
			"coverCompressSize":0,
			"coverCompressResolution":0,
			"separator":" / ",
			"timeout":30,
			"retry":3
		}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	actual, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if actual.LyricEnabled {
		t.Fatal("legacy config unexpectedly enabled lyrics")
	}
	if actual.Lyric.Type != domain.LyricMixed ||
		actual.Lyric.Output != domain.LyricLRC {
		t.Fatalf("legacy lyric preferences were not preserved: %#v", actual.Lyric)
	}
}
