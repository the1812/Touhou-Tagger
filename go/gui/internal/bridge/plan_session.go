package bridge

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
)

type planSession struct {
	mu    sync.Mutex
	id    string
	owner string
	draft *application.PlanDraft
}

func (session *planSession) updateAlbum(ctx context.Context, album AlbumMetadata) PlanPreview {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.draft.UpdateAlbum(ctx, application.AlbumEdit(album))
	return session.previewLocked()
}

func (session *planSession) updateTrack(ctx context.Context, trackID string, track TrackMetadata) (PlanPreview, error) {
	session.mu.Lock()
	defer session.mu.Unlock()
	index := trackIndex(trackID, session.draft.TrackCount())
	if index < 0 {
		return PlanPreview{}, fmt.Errorf("该文件没有对应的专辑曲目")
	}
	session.draft.UpdateTrack(ctx, index, application.TrackEdit(track))
	return session.previewLocked(), nil
}

func (session *planSession) setSaveCover(ctx context.Context, enabled bool) PlanPreview {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.draft.SetSaveCover(ctx, enabled)
	return session.previewLocked()
}

func (session *planSession) execute(ctx context.Context, operationID string, events application.EventSink) (WriteOperationResult, bool, error) {
	session.mu.Lock()
	defer session.mu.Unlock()
	started := time.Now()
	applied, err := session.draft.Execute(ctx, events)
	result := WriteOperationResult{
		OperationID: operationID,
		Kind:        "workspace",
		Succeeded:   applied.Written,
		Renamed:     applied.Renamed,
		CoversSaved: applied.CoversSaved,
		LRCFiles:    applied.LRCFiles,
		DurationMS:  time.Since(started).Milliseconds(),
		Message:     fmt.Sprintf("已完成 %d 首曲目的写入。", applied.Written),
	}
	if applied.Reusable && session.owner == "workspace" {
		preview := session.previewLocked()
		result.Plan = &preview
	}
	return result, applied.Reusable, err
}

func (session *planSession) preview() PlanPreview {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.previewLocked()
}

func (session *planSession) canExecute() bool {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.draft.CanExecute()
}

func (session *planSession) stateIssues() []StateIssue {
	session.mu.Lock()
	defer session.mu.Unlock()
	return summaryPlanIssues(session.draft.Issues())
}

func (session *planSession) replaces(other *planSession) bool {
	if session.owner != other.owner {
		return false
	}
	return session.owner == "workspace" || equalPath(session.draft.Directory(), other.draft.Directory())
}
