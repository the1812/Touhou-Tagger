package application

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/coverimage"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/tagio"
)

func TestInspectPlanOutputsAllowsUpdatesAndRejectsConflicts(t *testing.T) {
	directory := t.TempDir()
	lyric := domain.DefaultLyricConfig()
	lyric.Output = domain.LyricLRC
	config := domain.MetadataConfig{Lyric: &lyric}
	target := filepath.Join(directory, "01 Song.mp3")
	plan := PlanPreview{Items: []domain.PlanItem{{
		TargetPath: target,
		Metadata:   domain.Metadata{Lyric: "lyrics"},
	}}}
	if err := os.WriteFile(LRCPath(target), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}
	if conflicts := InspectPlanOutputs(lyricOutputs(plan, config)); len(conflicts) != 0 {
		t.Fatalf("existing LRC cannot be updated: %#v", conflicts)
	}
	if err := os.Remove(LRCPath(target)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(LRCPath(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if conflicts := InspectPlanOutputs(lyricOutputs(plan, config)); len(conflicts) != 1 || conflicts[0].Kind != OutputConflictExists {
		t.Fatalf("expected directory conflict, got %#v", conflicts)
	}

	plan.Items = append(plan.Items, domain.PlanItem{
		TargetPath: filepath.Join(directory, "01 Song.flac"),
		Metadata:   domain.Metadata{Lyric: "other lyrics"},
	})
	conflicts := InspectPlanOutputs(lyricOutputs(plan, config))
	foundDuplicate := false
	for _, conflict := range conflicts {
		foundDuplicate = foundDuplicate || conflict.Kind == OutputConflictDuplicate
	}
	if !foundDuplicate {
		t.Fatalf("InspectPlanOutputs() conflicts = %#v, want duplicate", conflicts)
	}
}

func TestLyricOutputsIgnoresDisabledLyricPreference(t *testing.T) {
	lyric := domain.DefaultLyricConfig()
	lyric.Output = domain.LyricLRC
	plan := PlanPreview{Items: []domain.PlanItem{{
		TargetPath: "01 Song.mp3",
		Metadata:   domain.Metadata{Lyric: "lyrics"},
	}}}
	settings := config.DefaultSettings()
	settings.Lyric = lyric
	if outputs := lyricOutputs(plan, settings.Metadata()); len(outputs) != 0 {
		t.Fatalf("lyricOutputs() = %#v with lyrics disabled", outputs)
	}
}

func TestPlanExecuteUpdatesExistingLRC(t *testing.T) {
	directory := t.TempDir()
	audioPath := filepath.Join(directory, "01 Song.mp3")
	if err := os.WriteFile(audioPath, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	lyric := domain.DefaultLyricConfig()
	lyric.Output = domain.LyricLRC
	scan := domain.AlbumScan{Directory: directory, AudioFiles: []domain.AudioFile{{Path: audioPath, Format: domain.FormatMP3}}}
	metadata := []domain.Metadata{{Title: "Song", TrackNumber: "1", DiscNumber: "1"}}

	if err := os.WriteFile(LRCPath(audioPath), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}
	writer := &recordingWriter{}
	service := Service{
		config:  domain.MetadataConfig{Lyric: &lyric},
		writers: tagio.Writers{domain.FormatMP3: writer},
	}
	for _, lyric := range []string{"first update", "second update"} {
		metadata[0].Lyric = lyric
		plan, err := service.buildPlan(context.Background(), scan, metadata, PlanOptions{Candidate: domain.AlbumCandidate{Source: "local-json"}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := plan.Execute(context.Background(), service.events); err != nil {
			t.Fatal(err)
		}
		actual, err := os.ReadFile(LRCPath(audioPath))
		if err != nil {
			t.Fatal(err)
		}
		if string(actual) != lyric {
			t.Fatalf("LRC = %q, want %q", actual, lyric)
		}
	}
	if writer.writes != 2 {
		t.Fatalf("writer calls = %d, want 2", writer.writes)
	}
}

func TestPlanExecuteOverwritesCoverCreatedAfterPreview(t *testing.T) {
	directory := t.TempDir()
	audio := filepath.Join(directory, "01 Song.mp3")
	writeTestFile(t, audio, "audio")
	path := filepath.Join(directory, "cover.jpg")
	service := Service{writers: tagio.Writers{domain.FormatMP3: &recordingWriter{}}}
	scan := domain.AlbumScan{Directory: directory, AudioFiles: []domain.AudioFile{{Path: audio, Format: domain.FormatMP3}}}
	plan, err := service.buildPlan(t.Context(), scan, []domain.Metadata{{Title: "Song"}}, PlanOptions{
		Candidate: domain.AlbumCandidate{Source: "local-json"},
		CoverPath: path, Cover: coverimage.Info{Data: []byte("new cover")},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, "existing cover")
	if _, err := plan.Execute(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, path, "new cover")
}
