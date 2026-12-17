package bridge

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
)

func inspectPlanOutputs(conflicts []application.PlanOutputConflict) []StateIssue {
	issues := make([]StateIssue, 0)
	for _, conflict := range conflicts {
		switch conflict.Kind {
		case application.OutputConflictDuplicate:
			message := fmt.Sprintf(
				"曲目 %d 与曲目 %d 都会写入文件 %q。",
				conflict.Other.ItemIndex+1,
				conflict.Output.ItemIndex+1,
				filepath.Base(conflict.Output.Path),
			)
			issues = append(
				issues,
				outputStateIssue(conflict.Output, "output-target-conflict", message),
				outputStateIssue(conflict.Other, "output-target-conflict", message),
			)
		case application.OutputConflictExists:
			issues = append(issues, outputStateIssue(
				conflict.Output,
				conflict.Output.Kind+"-target-exists",
				fmt.Sprintf(
					"%s文件 %q 的目标位置已有同名文件或文件夹。",
					outputLabel(conflict.Output.Kind),
					filepath.Base(conflict.Output.Path),
				),
			))
		case application.OutputConflictInspect:
			issues = append(issues, outputStateIssue(
				conflict.Output,
				"output-target-inspection",
				fmt.Sprintf(
					"无法检查目标文件 %q：%v",
					filepath.Base(conflict.Output.Path),
					conflict.Err,
				),
			))
		}
	}
	return issues
}

func outputStateIssue(output application.PlanOutput, code, message string) StateIssue {
	if output.ItemIndex >= 0 {
		return itemError(code, message, trackID(output.ItemIndex))
	}
	return errorIssue(code, message)
}

func outputLabel(kind string) string {
	if kind == application.OutputCover {
		return "封面"
	}
	return "歌词"
}

func planIssues(problems application.PlanIssues) []StateIssue {
	issues := inspectPlanOutputs(problems.Conflicts)
	if problems.BuildError != nil {
		issues = append(issues, planBuildIssue(problems.BuildError))
	}
	if problems.CoverError != nil {
		issues = append(issues, errorIssue("invalid-cover", fmt.Sprintf("封面图片无法解码：%v", problems.CoverError)))
	}
	for _, issue := range problems.Tracks {
		id := trackID(issue.Index)
		switch issue.Code {
		case application.EmptyTitle:
			issues = append(issues, itemError(issue.Code, "曲目标题不能为空。", id))
		case application.EmptyArtists:
			issues = append(issues, itemWarning(issue.Code, "数据源未提供曲目艺术家，将以空值继续写入。", id))
		case application.TrackMismatch:
			issues = append(issues, itemError(issue.Code, "本地文件与元数据曲目无法一一对应。", id))
		}
	}
	return issues
}

func summaryPlanIssues(problems application.PlanIssues) []StateIssue {
	all := planIssues(problems)
	var mismatch *domain.TrackCountMismatchError
	hasMismatch := errors.As(problems.BuildError, &mismatch)
	seen := make(map[string]struct{}, len(all))
	result := make([]StateIssue, 0, len(all))
	for _, issue := range all {
		if hasMismatch && issue.Code == application.TrackMismatch && issue.ItemID != "" {
			continue
		}
		key := issue.Code + "\x00" + issue.Message
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		issue.ItemID = ""
		result = append(result, issue)
	}
	return result
}

func (session *planSession) previewLocked() PlanPreview {
	preview := session.draft.Preview()
	issues := []StateIssue{}
	byTrack := make(map[string][]StateIssue)
	cover := coverPreview(session.id, preview)
	for _, issue := range planIssues(preview.Issues) {
		switch {
		case issue.Code == "invalid-cover":
			cover.Issue = &issue
		case issue.ItemID != "":
			byTrack[issue.ItemID] = append(byTrack[issue.ItemID], issue)
		default:
			issues = append(issues, issue)
		}
	}
	items := make([]PlanItemPreview, len(preview.Items))
	for index, item := range preview.Items {
		metadata := item.Metadata
		row := PlanItemPreview{
			ID:          trackID(index),
			Format:      strings.ToUpper(string(item.Format)),
			DiscNumber:  metadata.DiscNumber,
			TrackNumber: metadata.TrackNumber,
			Title:       metadata.Title,
			Artists:     dtoSlice(metadata.Artists),
			Comments:    metadata.Comments,
		}
		if item.SourcePath != "" {
			row.SourceName = filepath.Base(item.SourcePath)
		}
		if item.TargetPath != "" {
			row.TargetName = filepath.Base(item.TargetPath)
			row.WillRename = item.SourcePath != item.TargetPath
		}
		row.Issues = dtoSlice(byTrack[row.ID])
		items[index] = row
	}
	album := AlbumMetadata{Artists: []string{}, Genres: []string{}}
	if len(preview.Items) > 0 {
		first := preview.Items[0].Metadata
		album = AlbumMetadata{
			Title: first.Album, AlbumOrder: first.AlbumOrder, Artists: dtoSlice(first.AlbumArtists),
			Year: first.Year, Genres: dtoSlice(first.Genres),
		}
	}
	return PlanPreview{
		PlanID:     session.id,
		Directory:  preview.Directory,
		Album:      album,
		Source:     preview.Source,
		Cover:      cover,
		Items:      items,
		Issues:     issues,
		CanExecute: preview.Issues.Err() == nil,
		Options: PlanOptions{
			WriteFiles:    preview.WriteFiles,
			RenameFiles:   preview.RenameFiles,
			CanSaveCover:  preview.CanSaveCover,
			SaveCover:     preview.SaveCover,
			CompressCover: preview.CompressCover,
			LRCFiles:      preview.LRCFiles,
		},
	}
}

func coverPreview(id string, preview application.DraftPreview) CoverPreview {
	if len(preview.Cover.Data) == 0 {
		return CoverPreview{Source: "none"}
	}
	cover := CoverPreview{
		Source:   preview.CoverSource,
		Width:    preview.Cover.Width,
		Height:   preview.Cover.Height,
		ByteSize: len(preview.Cover.Data),
	}
	if preview.Cover.Available() {
		cover.URL = fmt.Sprintf("/gui/preview/%s/cover", id)
	}
	return cover
}
