package application

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

type stagedRename struct {
	source    string
	target    string
	temporary string
	completed bool
}

type moveFile func(string, string) error

func renameTwoPhase(items []domain.PlanItem) error {
	return renameTwoPhaseWith(items, os.Rename)
}

func renameTwoPhaseWith(items []domain.PlanItem, move moveFile) error {
	staged := make([]stagedRename, 0, len(items))
	for _, item := range items {
		if normalizedPath(item.SourcePath) == normalizedPath(item.TargetPath) {
			continue
		}
		temporary, err := reserveRenamePath(item.SourcePath)
		if err != nil {
			return errors.Join(err, rollbackStagedRenames(staged, move))
		}
		if err := move(item.SourcePath, temporary); err != nil {
			return errors.Join(
				fmt.Errorf("stage rename %q: %w", item.SourcePath, err),
				rollbackStagedRenames(staged, move),
			)
		}
		staged = append(staged, stagedRename{source: item.SourcePath, target: item.TargetPath, temporary: temporary})
	}
	for index := range staged {
		if err := move(staged[index].temporary, staged[index].target); err != nil {
			return errors.Join(
				fmt.Errorf("rename %q to %q: %w", staged[index].source, staged[index].target, err),
				rollbackStagedRenames(staged, move),
			)
		}
		staged[index].completed = true
	}
	return nil
}

func rollbackStagedRenames(staged []stagedRename, move moveFile) error {
	var result error
	blocked := make(map[string]bool)
	for index := len(staged) - 1; index >= 0; index-- {
		item := &staged[index]
		if !item.completed {
			continue
		}
		if err := move(item.target, item.temporary); err != nil {
			blocked[pathKey(item.target)] = true
			result = errors.Join(result, fmt.Errorf(
				"restage completed rename %q as %q: %w",
				item.target, item.temporary, err,
			))
			continue
		}
		item.completed = false
	}
	for index := len(staged) - 1; index >= 0; index-- {
		item := staged[index]
		if item.completed {
			continue
		}
		if blocked[pathKey(item.source)] {
			result = errors.Join(result, fmt.Errorf("cannot restore %q until another track is moved; retained at %q", item.source, item.temporary))
			continue
		}
		if err := move(item.temporary, item.source); err != nil {
			result = errors.Join(result, fmt.Errorf("restore %q to %q: %w", item.temporary, item.source, err))
		}
	}
	return result
}

func reserveRenamePath(sourcePath string) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(sourcePath), ".thtag-rename-*")
	if err != nil {
		return "", fmt.Errorf("reserve temporary path beside %q: %w", sourcePath, err)
	}
	path := file.Name()
	closeErr := file.Close()
	removeErr := os.Remove(path)
	if closeErr != nil || removeErr != nil {
		return "", fmt.Errorf("reserve temporary path beside %q: %w", sourcePath, errors.Join(closeErr, removeErr))
	}
	return path, nil
}
