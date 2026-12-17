package application

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func createPreview(scan domain.AlbumScan, metadata []domain.Metadata) (PlanPreview, error) {
	metadata = domain.ExpandMetadata(metadata, nil)
	if len(scan.AudioFiles) != len(metadata) {
		return PlanPreview{}, &domain.TrackCountMismatchError{Directory: scan.Directory, Files: len(scan.AudioFiles), Tracks: len(metadata)}
	}
	width := int(math.Log10(float64(max(len(metadata), 1)))) + 1
	if width < 2 {
		width = 2
	}
	renames := 0
	items := make([]domain.PlanItem, len(metadata))
	sourcePaths := make(map[string]struct{}, len(scan.AudioFiles))
	for _, audio := range scan.AudioFiles {
		sourcePaths[pathKey(audio.Path)] = struct{}{}
	}
	targetPaths := make(map[string]string, len(metadata))
	for index, track := range metadata {
		audio := scan.AudioFiles[index]
		baseName := fmt.Sprintf("%0*s %s%s", width, track.TrackNumber, track.Title, filepath.Ext(audio.Path))
		baseName = sanitizeFilename(baseName)
		if baseName == "" || baseName == filepath.Ext(audio.Path) {
			return PlanPreview{}, fmt.Errorf("track %d produces an empty target filename", index+1)
		}
		target := filepath.Join(filepath.Dir(audio.Path), baseName)
		key := pathKey(target)
		if previous, exists := targetPaths[key]; exists {
			return PlanPreview{}, &domain.FileConflictError{Path: target, OtherPath: previous}
		}
		targetPaths[key] = target
		if _, sourceTarget := sourcePaths[key]; !sourceTarget {
			if _, err := os.Stat(target); err == nil {
				return PlanPreview{}, &domain.FileConflictError{Path: target}
			} else if !os.IsNotExist(err) {
				return PlanPreview{}, fmt.Errorf("inspect target file %q: %w", target, err)
			}
		}
		if normalizedPath(audio.Path) != normalizedPath(target) {
			renames++
		}
		items[index] = domain.PlanItem{
			SourcePath: audio.Path,
			TargetPath: target,
			Format:     audio.Format,
			Metadata:   track,
		}
	}
	return PlanPreview{Directory: scan.Directory, Items: items, RenameFiles: renames}, nil
}

func sanitizeFilename(value string) string {
	value = strings.Map(func(character rune) rune {
		switch character {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return -1
		default:
			return character
		}
	}, value)
	value = strings.TrimRight(value, ". ")
	if !utf8.ValidString(value) {
		return ""
	}
	return value
}

func pathKey(path string) string {
	return strings.ToLower(normalizedPath(path))
}

func normalizedPath(path string) string {
	cleaned, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		cleaned = filepath.Clean(path)
	}
	return cleaned
}
