package reflog

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the reflog list widget from the latest git reflog data, preserve the previously
//	selected entry by hash, and return true if the selection changed (signals that the detail
//	panel needs to be reinitialized).
//
// ------------------------------------
func InitGitRefLogList(m *types.GittiModel) bool {
	latestRefLogArray := m.GitOperations.GitRefLog.RefLog()
	items := make([]list.Item, 0, len(latestRefLogArray))

	// get the previous selected file and see if it was within the new list if yes get the latest position of the previous selected file
	previousSelectedRefLog := m.CurrentRepoRefLogInfoList.SelectedItem()
	selectedRefLogPosition := -1

	if previousSelectedRefLog != nil {
		for index, refLog := range latestRefLogArray {
			// we use reflog hash here to determine if it was the same file as the reflog hash is unique
			if refLog.Hash == previousSelectedRefLog.(GitRefLogItem).Hash {
				selectedRefLogPosition = index
			}
			items = append(items, GitRefLogItem(refLog))
		}
	} else {
		for _, refLog := range latestRefLogArray {
			items = append(items, GitRefLogItem(refLog))
		}
	}

	items, selectedRefLogPosition = utils.FilterListItems(items, m.PanelFilterQuery[constant.SHOW_REFLOG], previousSelectedRefLog, selectedRefLogPosition)

	previousRefLogCount := len(m.CurrentRepoRefLogInfoList.Items())

	m.CurrentRepoRefLogInfoList = utils.NewPanelList(&m.CurrentRepoRefLogInfoList, items, GitRefLogItemDelegate{})

	if len(items) < 1 {
		return len(items) != previousRefLogCount
	}

	if selectedRefLogPosition >= 0 {
		m.CurrentRepoRefLogInfoList.Select(selectedRefLogPosition)
		m.ListNavigationIndexPosition.RefLogComponent = selectedRefLogPosition
	} else {
		if m.ListNavigationIndexPosition.RefLogComponent > len(m.CurrentRepoRefLogInfoList.Items())-1 {
			m.CurrentRepoRefLogInfoList.Select(len(m.CurrentRepoRefLogInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.RefLogComponent = len(m.CurrentRepoRefLogInfoList.Items()) - 1
		} else {
			m.CurrentRepoRefLogInfoList.Select(m.ListNavigationIndexPosition.RefLogComponent)
		}
	}

	if previousSelectedRefLog == m.CurrentRepoRefLogInfoList.SelectedItem() {
		return false
	}
	return true
}
