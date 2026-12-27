package commitfiles

import (
	"context"

	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Read the files that a commit touched, as list items
//
// ------------------------------------
func ReadCommitFiles(ctx context.Context, commitLog *git.GitCommitLog, commitHash string) []list.Item {
	touchedFiles := commitLog.GetCommitTouchedFiles(ctx, commitHash)
	items := make([]list.Item, 0, len(touchedFiles))
	for _, file := range touchedFiles {
		items = append(items, GitCommitFileItem{
			CommitHash:   commitHash,
			Status:       file.Status,
			FilePathname: file.FilePathname,
			OldPathname:  file.OldPathname,
		})
	}
	return items
}

// ------------------------------------
//
//	Clear cached commit files when exiting the panel
//
// ------------------------------------
func ClearCachedCommitFiles(m *types.GittiModel) {
	m.CommitFilesCache = nil
	m.CommitFilesCommitHash = ""
}

// ------------------------------------
//
//	Initialize or update the commit files list from in-memory cache.
//
// ------------------------------------
func InitCommitFilesList(m *types.GittiModel) bool {
	items := make([]list.Item, len(m.CommitFilesCache))
	copy(items, m.CommitFilesCache)

	previousPosition := m.ListNavigationIndexPosition.CommitFilesComponent
	var previousSelected list.Item
	if len(m.CurrentRepoCommitFilesList.Items()) > 0 {
		previousSelected = m.CurrentRepoCommitFilesList.SelectedItem()
	}

	// Apply panel filtering if active
	items, selectedPosition := utils.FilterListItems(items, m.PanelFilterQuery[constant.CommitFilesComponentPanel], previousSelected, previousPosition)

	shortHash := m.CommitFilesCommitHash
	if len(shortHash) > 7 {
		shortHash = shortHash[:7]
	}

	m.CurrentRepoCommitFilesList = utils.NewPanelList(&m.CurrentRepoCommitFilesList, items, GitCommitFileItemDelegate{})

	if len(items) > 0 {
		targetIndex := 0
		if selectedPosition >= 0 && selectedPosition < len(items) {
			targetIndex = selectedPosition
		}
		m.CurrentRepoCommitFilesList.Select(targetIndex)
		m.ListNavigationIndexPosition.CommitFilesComponent = targetIndex
		return true
	}

	return false
}
