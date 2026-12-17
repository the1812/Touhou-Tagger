package cli

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func TestSelectCandidateTreatsInvalidInteractiveInputAsCancellation(t *testing.T) {
	runner := terminal{
		input:  bufio.NewReader(strings.NewReader("cancel\n")),
		output: &bytes.Buffer{},
	}
	selected, ok, err := runner.selectCandidate(context.Background(), []domain.AlbumCandidate{
		{ID: "one", Name: "One"},
		{ID: "two", Name: "Two"},
	}, "query", true)
	if err != nil || ok || !reflect.DeepEqual(selected, domain.AlbumCandidate{}) {
		t.Fatalf("selectCandidate() = (%#v, %t, %v), want normal cancellation", selected, ok, err)
	}
}

func TestAlbumOptionsApplyExplicitFalseAndZero(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(directory, "thtag.json"),
		[]byte(`{
			"interactive":false,
			"cover":false,
			"lyric":true,
			"lyricType":"mixed",
			"lyricTime":false,
			"coverCompressResolution":0
		}`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	options := newOptions(config.DefaultSettings())
	options.Cover = true
	options.Settings.CoverCompressResolution = 1000
	actual, err := config.ResolveAlbum(directory, options.runtime())
	if err != nil {
		t.Fatal(err)
	}
	if actual.Interactive ||
		actual.Cover ||
		!actual.LyricEnabled ||
		actual.Lyric.Type != domain.LyricMixed ||
		actual.Lyric.Time ||
		actual.CoverCompressResolution != 0 {
		t.Fatalf("ResolveAlbum() ignored explicit false/zero: %#v", actual)
	}
}

func TestCLISeparatesLyricPreferenceFromRunFlag(t *testing.T) {
	stored := config.DefaultSettings()
	stored.LyricEnabled = false
	options := newOptions(stored)
	if options.Lyric || options.Settings.LyricEnabled {
		t.Fatalf("newOptions() enabled lyrics: %#v", options)
	}
	if options.runtime().Metadata().Lyric != nil {
		t.Fatal("runtime config kept disabled lyric preferences")
	}
	options.Lyric = true
	runtimeConfig := options.runtime().Metadata()
	if runtimeConfig.Lyric == nil {
		t.Fatal("runtime config ignored --lyric")
	}
	persistedConfig := options.Settings
	if persistedConfig.LyricEnabled || persistedConfig.Lyric != stored.Lyric {
		t.Fatal("running with --lyric changed the persisted GUI preference")
	}

	stored.LyricEnabled = true
	options = newOptions(stored)
	if options.Lyric || !options.Settings.LyricEnabled {
		t.Fatalf("newOptions() reused stored preference as a run flag: %#v", options)
	}
	if !options.Settings.LyricEnabled {
		t.Fatal("persisted lyric preference was lost")
	}
}
