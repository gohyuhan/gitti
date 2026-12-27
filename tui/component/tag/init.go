package tag

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the tag list widget from the latest git tag data, preserve the previously
//	selected tag by name, and return true if the selection changed (signals that the
//	detail panel needs to be reinitialized).
//
// ------------------------------------
func InitTagList(m *types.GittiModel) bool {
	latestTagArray := []list.Item{}

	previousSelectedTag := m.CurrentRepoTagInfoList.SelectedItem()
	selectedTagPosition := -1

	if previousSelectedTag != nil {
		previousSelectedTagInfo := previousSelectedTag.(GitTagItem)
		for index, tag := range m.GitOperations.GitTag.AllTag() {
			// we use branch name here to determine if it was the same branch as the branch name is unique
			// we need to +1 to the index as there will always be 1 item already in the list which is the checkout branch
			if tag.TagName == previousSelectedTagInfo.TagName {
				selectedTagPosition = index
			}
			latestTagArray = append(latestTagArray, GitTagItem(tag))
		}
	} else {
		for _, tag := range m.GitOperations.GitTag.AllTag() {
			latestTagArray = append(latestTagArray, GitTagItem(tag))
		}
	}

	latestTagArray, selectedTagPosition = utils.FilterListItems(latestTagArray, m.PanelFilterQuery[constant.SHOW_TAG], previousSelectedTag, selectedTagPosition)

	previousTagsCount := len(m.CurrentRepoTagInfoList.Items())

	m.CurrentRepoTagInfoList = utils.NewPanelList(&m.CurrentRepoTagInfoList, latestTagArray, GitTagItemDelegate{})

	if len(latestTagArray) < 1 {
		return len(latestTagArray) != previousTagsCount
	}

	if selectedTagPosition >= 0 {
		m.CurrentRepoTagInfoList.Select(selectedTagPosition)
		m.ListNavigationIndexPosition.TagComponent = selectedTagPosition
	} else {
		if m.ListNavigationIndexPosition.TagComponent > len(m.CurrentRepoTagInfoList.Items())-1 {
			m.CurrentRepoTagInfoList.Select(len(m.CurrentRepoTagInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.TagComponent = len(m.CurrentRepoTagInfoList.Items()) - 1
		} else {
			m.CurrentRepoTagInfoList.Select(m.ListNavigationIndexPosition.TagComponent)
		}
	}

	if previousSelectedTag == m.CurrentRepoTagInfoList.SelectedItem() {
		return false
	}

	return true
}
