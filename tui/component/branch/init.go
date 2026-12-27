package branch

import (
	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the branch list widget from the latest git branch data, preserve the previously
//	selected branch position, and clamp the selection index if the list shrinks.
//
// ------------------------------------
func InitBranchList(m *types.GittiModel) {
	currentCheckOut := m.GitOperations.GitBranch.CurrentCheckOut()
	latestBranchArray := []list.Item{
		GitBranchItem(currentCheckOut),
	}

	m.CheckOutBranch = currentCheckOut.BranchName

	previousSelectedBranch := m.CurrentRepoBranchesInfoList.SelectedItem()
	selectedBranchPosition := -1

	// a submitted rename (PendingBranchRename): once the branch data shows it (old name gone), keep
	// the cursor on the renamed branch if the old name is still the selection, then forget the
	// rename. Data read before the rename still lists the old name, so the rename is kept for the
	// next refresh. A failed rename or a newer user selection clears it earlier (see tui.go).
	if m.PendingBranchRename.OldBranchName != "" {
		oldBranchExists := currentCheckOut.BranchName == m.PendingBranchRename.OldBranchName
		newBranchExists := currentCheckOut.BranchName == m.PendingBranchRename.NewBranchName
		for _, branch := range m.GitOperations.GitBranch.AllBranches() {
			oldBranchExists = oldBranchExists || branch.BranchName == m.PendingBranchRename.OldBranchName
			newBranchExists = newBranchExists || branch.BranchName == m.PendingBranchRename.NewBranchName
		}
		if !oldBranchExists {
			isOldBranchStillSelected := previousSelectedBranch != nil && previousSelectedBranch.(GitBranchItem).BranchName == m.PendingBranchRename.OldBranchName
			if newBranchExists && isOldBranchStillSelected {
				previousSelectedBranch = GitBranchItem{BranchName: m.PendingBranchRename.NewBranchName}
			}
			m.PendingBranchRename = types.RenamedBranchInfo{}
		}
	}

	if previousSelectedBranch != nil {
		previousSelectedBranchInfo := previousSelectedBranch.(GitBranchItem)
		for index, branch := range m.GitOperations.GitBranch.AllBranches() {
			// we use branch name here to determine if it was the same branch as the branch name is unique
			// we need to +1 to the index as there will always be 1 item already in the list which is the checkout branch
			if branch.BranchName == previousSelectedBranchInfo.BranchName {
				selectedBranchPosition = index + 1
			}
			latestBranchArray = append(latestBranchArray, GitBranchItem(branch))
		}

		// if it previous selected branch name is the current checkout one, the position will be 0, as the checkout branch will always be the first in the list
		if currentCheckOut.BranchName == previousSelectedBranchInfo.BranchName {
			selectedBranchPosition = 0
		}
	} else {
		for _, branch := range m.GitOperations.GitBranch.AllBranches() {
			latestBranchArray = append(latestBranchArray, GitBranchItem(branch))
		}
	}

	latestBranchArray, selectedBranchPosition = utils.FilterListItems(latestBranchArray, m.PanelFilterQuery[constant.SHOW_LOCAL_BRANCH], previousSelectedBranch, selectedBranchPosition)

	m.CurrentRepoBranchesInfoList = utils.NewPanelList(&m.CurrentRepoBranchesInfoList, latestBranchArray, GitBranchItemDelegate{})

	if len(latestBranchArray) < 1 {
		return
	}

	if selectedBranchPosition >= 0 {
		m.CurrentRepoBranchesInfoList.Select(selectedBranchPosition)
		m.ListNavigationIndexPosition.LocalBranchComponent = selectedBranchPosition
	} else {
		if m.ListNavigationIndexPosition.LocalBranchComponent > len(m.CurrentRepoBranchesInfoList.Items())-1 {
			m.CurrentRepoBranchesInfoList.Select(len(m.CurrentRepoBranchesInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.LocalBranchComponent = len(m.CurrentRepoBranchesInfoList.Items()) - 1
		} else {
			m.CurrentRepoBranchesInfoList.Select(m.ListNavigationIndexPosition.LocalBranchComponent)
		}
	}
}
