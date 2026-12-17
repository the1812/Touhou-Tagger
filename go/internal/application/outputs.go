package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

const (
	OutputLRC   = "lrc"
	OutputCover = "cover"
)

const (
	OutputConflictExists    = "exists"
	OutputConflictDuplicate = "duplicate"
	OutputConflictInspect   = "inspect"
)

type PlanOutput struct {
	Kind      string
	Path      string
	ItemIndex int
	Replace   bool
}

type PlanOutputConflict struct {
	Kind   string
	Output PlanOutput
	Other  PlanOutput
	Err    error
}

func (conflict *PlanOutputConflict) Error() string {
	switch conflict.Kind {
	case OutputConflictExists:
		return fmt.Sprintf("output path already exists: %q", conflict.Output.Path)
	case OutputConflictDuplicate:
		return fmt.Sprintf("output file conflict: tracks %d and %d both target %q",
			conflict.Other.ItemIndex+1, conflict.Output.ItemIndex+1, conflict.Output.Path)
	default:
		return fmt.Sprintf("inspect output file %q: %v", conflict.Output.Path, conflict.Err)
	}
}

func (conflict *PlanOutputConflict) Unwrap() error {
	return conflict.Err
}

func lyricOutputs(plan PlanPreview, config domain.MetadataConfig) []PlanOutput {
	if config.Lyric == nil || config.Lyric.Output != domain.LyricLRC {
		return nil
	}
	outputs := make([]PlanOutput, 0, len(plan.Items))
	for index, item := range plan.Items {
		if item.Metadata.Lyric == "" {
			continue
		}
		outputs = append(outputs, PlanOutput{
			Kind:      OutputLRC,
			Path:      LRCPath(item.TargetPath),
			ItemIndex: index,
		})
	}
	return outputs
}

func InspectPlanOutputs(outputs []PlanOutput) []PlanOutputConflict {
	conflicts := make([]PlanOutputConflict, 0)
	seen := make(map[string]PlanOutput, len(outputs))
	for _, output := range outputs {
		key := pathKey(output.Path)
		if other, exists := seen[key]; exists {
			conflicts = append(conflicts, PlanOutputConflict{
				Kind:   OutputConflictDuplicate,
				Output: output,
				Other:  other,
			})
		} else {
			seen[key] = output
		}
		if info, err := os.Stat(output.Path); err == nil {
			if (output.Kind == OutputLRC || output.Replace) && info.Mode().IsRegular() {
				continue
			}
			conflicts = append(conflicts, PlanOutputConflict{
				Kind:   OutputConflictExists,
				Output: output,
			})
		} else if !os.IsNotExist(err) {
			conflicts = append(conflicts, PlanOutputConflict{
				Kind:   OutputConflictInspect,
				Output: output,
				Err:    err,
			})
		}
	}
	return conflicts
}

func LRCPath(audioPath string) string {
	return strings.TrimSuffix(audioPath, filepath.Ext(audioPath)) + ".lrc"
}
