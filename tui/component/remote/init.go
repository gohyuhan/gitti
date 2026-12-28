package remote

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the remote list widget from the latest configured git remotes, preserve the
//	previously selected remote by name, and return true if the selection changed (signals
//	that the detail panel needs to be reinitialized).
//
// ------------------------------------
func InitRemoteList(m *types.GittiModel) bool {
	latestRemoteArray := []list.Item{}

	previousSelectedRemote := m.CurrentRepoRemoteInfoList.SelectedItem()
	selectedRemotePosition := -1

	if previousSelectedRemote != nil {
		previousSelectedRemoteInfo := previousSelectedRemote.(GitRemoteItem)
		for index, remote := range m.GitOperations.GitRemote.Remote() {
			// we use branch name here to determine if it was the same branch as the branch name is unique
			// we need to +1 to the index as there will always be 1 item already in the list which is the checkout branch
			if remote.Name == previousSelectedRemoteInfo.Name {
				selectedRemotePosition = index
			}
			latestRemoteArray = append(latestRemoteArray, GitRemoteItem(remote))
		}
	} else {
		for _, remote := range m.GitOperations.GitRemote.Remote() {
			latestRemoteArray = append(latestRemoteArray, GitRemoteItem(remote))
		}
	}

	latestRemoteArray, selectedRemotePosition = utils.FilterListItems(latestRemoteArray, m.PanelFilterQuery[constant.SHOW_REMOTE], previousSelectedRemote, selectedRemotePosition)

	previousRemoteCount := len(m.CurrentRepoRemoteInfoList.Items())

	m.CurrentRepoRemoteInfoList = utils.NewPanelList(&m.CurrentRepoRemoteInfoList, latestRemoteArray, GitRemoteItemDelegate{})

	if len(latestRemoteArray) < 1 {
		return len(latestRemoteArray) != previousRemoteCount
	}

	if selectedRemotePosition >= 0 {
		m.CurrentRepoRemoteInfoList.Select(selectedRemotePosition)
		m.ListNavigationIndexPosition.RemoteComponent = selectedRemotePosition
	} else {
		if m.ListNavigationIndexPosition.RemoteComponent > len(m.CurrentRepoRemoteInfoList.Items())-1 {
			m.CurrentRepoRemoteInfoList.Select(len(m.CurrentRepoRemoteInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.RemoteComponent = len(m.CurrentRepoRemoteInfoList.Items()) - 1
		} else {
			m.CurrentRepoRemoteInfoList.Select(m.ListNavigationIndexPosition.RemoteComponent)
		}
	}

	if previousSelectedRemote == m.CurrentRepoRemoteInfoList.SelectedItem() {
		return false
	}

	return true
}
