package application

import (
	"fmt"
	"slices"
	"strings"

	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

const (
	EmptyTitle    = "empty-title"
	EmptyArtists  = "empty-artists"
	TrackMismatch = "track-count-mismatch"
)

type TrackIssue struct {
	Index int
	Code  string
}

type PlanIssues struct {
	BuildError error
	CoverError error
	Conflicts  []PlanOutputConflict
	Tracks     []TrackIssue
}

func (issues PlanIssues) clone() PlanIssues {
	issues.Conflicts = slices.Clone(issues.Conflicts)
	issues.Tracks = slices.Clone(issues.Tracks)
	return issues
}

func (issues PlanIssues) Err() error {
	if issues.BuildError != nil {
		return issues.BuildError
	}
	if issues.CoverError != nil {
		return issues.CoverError
	}
	if len(issues.Conflicts) > 0 {
		return &issues.Conflicts[0]
	}
	for _, issue := range issues.Tracks {
		if issue.Code == EmptyTitle {
			return fmt.Errorf("track %d has an empty title", issue.Index+1)
		}
	}
	return nil
}

func inspectTracks(tracks []domain.Metadata, audioCount int) []TrackIssue {
	var issues []TrackIssue
	for index, item := range tracks {
		if strings.TrimSpace(item.Title) == "" {
			issues = append(issues, TrackIssue{index, EmptyTitle})
		}
		if len(item.Artists) == 0 {
			issues = append(issues, TrackIssue{index, EmptyArtists})
		}
	}
	for index := min(len(tracks), audioCount); index < max(len(tracks), audioCount); index++ {
		issues = append(issues, TrackIssue{index, TrackMismatch})
	}
	return issues
}
