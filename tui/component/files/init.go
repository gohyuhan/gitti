package files

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the modified files list widget from the latest git status data, preserve the
//	previously selected file by path, and return true if the selection changed (signals that
//	the diff/detail panel needs to be reinitialized).
//
// ------------------------------------
func InitModifiedFilesList(m *types.GittiModel) bool {
	latestModifiedFilesArray := m.GitOperations.GitFiles.FilesStatus()
	items := make([]list.Item, 0, len(latestModifiedFilesArray))

	// get the previous selected file and see if it was within the new list if yes get the latest position of the previous selected file
	previousSelectedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
	selectedFilesPosition := -1

	for _, modifiedFile := range latestModifiedFilesArray {
		items = append(items, GitModifiedFilesItem(modifiedFile))
	}
	items, _ = utils.FilterListItems(items, m.PanelFilterQuery[constant.ModifiedFilesComponentPanel], nil, -1)

	// find the previous selected file by its exact path, which is unique (the display label can collide)
	if previousSelectedFile != nil {
		for modifiedFileIndex, modifiedFileItem := range items {
			if modifiedFileItem.(GitModifiedFilesItem).NewFilePathname == previousSelectedFile.(GitModifiedFilesItem).NewFilePathname {
				selectedFilesPosition = modifiedFileIndex
			}
		}
	}

	glowChangedFiles(m, items)
	previousModifiedFilesCount := len(m.CurrentRepoModifiedFilesInfoList.Items())

	m.CurrentRepoModifiedFilesInfoList = utils.NewPanelList(&m.CurrentRepoModifiedFilesInfoList, items, GitModifiedFilesItemDelegate{})

	if len(items) < 1 {
		return len(items) != previousModifiedFilesCount
	}

	if selectedFilesPosition >= 0 {
		m.CurrentRepoModifiedFilesInfoList.Select(selectedFilesPosition)
		m.ListNavigationIndexPosition.ModifiedFilesComponent = selectedFilesPosition
	} else {
		if m.ListNavigationIndexPosition.ModifiedFilesComponent > len(m.CurrentRepoModifiedFilesInfoList.Items())-1 {
			m.CurrentRepoModifiedFilesInfoList.Select(len(m.CurrentRepoModifiedFilesInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.ModifiedFilesComponent = len(m.CurrentRepoModifiedFilesInfoList.Items()) - 1
		} else {
			m.CurrentRepoModifiedFilesInfoList.Select(m.ListNavigationIndexPosition.ModifiedFilesComponent)
		}
	}

	if previousSelectedFile == m.CurrentRepoModifiedFilesInfoList.SelectedItem() {
		return false
	}
	return true
}

// ------------------------------------
//
//	Let the files glow whose state is no longer the one before the user staged or unstaged them
//
// ------------------------------------
func glowChangedFiles(m *types.GittiModel, items []list.Item) {
	if !motion.IsStagingRecent(m) {
		return
	}
	before := make(map[string]string, len(m.Motion.FilesBefore))
	for _, item := range m.Motion.FilesBefore {
		file := item.(GitModifiedFilesItem)
		before[file.NewFilePathname] = file.IndexState + file.WorkTree
	}
	changed := map[string]bool{}
	for _, item := range items {
		file := item.(GitModifiedFilesItem)
		if state, ok := before[file.NewFilePathname]; ok && state != file.IndexState+file.WorkTree {
			changed[file.NewFilePathname] = isStaged(state, file)
		}
	}
	if len(changed) > 0 {
		motion.GlowFiles(m, changed)
	}
}

// ------------------------------------
//
//	Return if a file, or some of its lines, went into the index. If not, they went out of it: nothing is
//	left there, or the work tree has changes that it did not have. before is the state of both.
//
// ------------------------------------
func isStaged(before string, after GitModifiedFilesItem) bool {
	isNothingStaged := after.IndexState == " " || after.IndexState == "?"
	hasNewChanges := before[1:] == " " && after.WorkTree != " "
	return !isNothingStaged && !hasNewChanges
}
