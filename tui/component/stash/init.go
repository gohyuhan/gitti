package stash

import (
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	"charm.land/bubbles/v2/list"
)

// ------------------------------------
//
//	Rebuild the stash list widget from the latest git stash data, preserve the previously
//	selected stash entry by ID, and return true if the selection changed (signals that the
//	detail panel needs to be reinitialized).
//
// ------------------------------------
func InitStashList(m *types.GittiModel) bool {
	latestStashArray := m.GitOperations.GitStash.AllStash()
	items := make([]list.Item, 0, len(latestStashArray))

	// get the previous selected stash and see if it was within the new list if yes get the latest position of the previous selected stash
	previousSelectedStash := m.CurrentRepoStashInfoList.SelectedItem()
	selectedStashPosition := -1

	if previousSelectedStash != nil {
		for index, stashInfo := range latestStashArray {
			if stashInfo.Id == previousSelectedStash.(GitStashItem).Id {
				selectedStashPosition = index
			}
			items = append(items, GitStashItem(stashInfo))
		}
	} else {
		for _, stashInfo := range latestStashArray {
			items = append(items, GitStashItem(stashInfo))
		}
	}
	items, selectedStashPosition = utils.FilterListItems(items, m.PanelFilterQuery[constant.StashComponentPanel], previousSelectedStash, selectedStashPosition)

	previousStashCount := len(m.CurrentRepoStashInfoList.Items())

	m.CurrentRepoStashInfoList = utils.NewPanelList(&m.CurrentRepoStashInfoList, items, GitStashItemDelegate{})

	if len(items) < 1 {
		return len(items) != previousStashCount
	}

	if selectedStashPosition >= 0 {
		m.CurrentRepoStashInfoList.Select(selectedStashPosition)
		m.ListNavigationIndexPosition.StashComponent = selectedStashPosition
	} else {
		if m.ListNavigationIndexPosition.StashComponent > len(m.CurrentRepoStashInfoList.Items())-1 {
			m.CurrentRepoStashInfoList.Select(len(m.CurrentRepoStashInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.StashComponent = len(m.CurrentRepoStashInfoList.Items()) - 1
		} else {
			m.CurrentRepoStashInfoList.Select(m.ListNavigationIndexPosition.StashComponent)
		}
	}

	if previousSelectedStash == m.CurrentRepoStashInfoList.SelectedItem() {
		return false
	}
	return true
}
