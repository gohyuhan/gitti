package layout

import (
	"charm.land/bubbles/v2/list"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the list that a left panel shows, and where its selection is remembered. Both are nil
//	for a component without a list.
//
// ------------------------------------
func PanelList(m *types.GittiModel, component string) (*list.Model, *int) {
	selections := &m.ListNavigationIndexPosition
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return &m.CurrentRepoBranchesInfoList, &selections.LocalBranchComponent
		case constant.SHOW_TAG:
			return &m.CurrentRepoTagInfoList, &selections.TagComponent
		case constant.SHOW_REMOTE:
			return &m.CurrentRepoRemoteInfoList, &selections.RemoteComponent
		case constant.SHOW_WORKTREE:
			return &m.CurrentRepoWorktreeInfoList, &selections.WorktreeComponent
		}
	case constant.ModifiedFilesComponentPanel:
		return &m.CurrentRepoModifiedFilesInfoList, &selections.ModifiedFilesComponent
	case constant.CommitLogOrRefLogComponentPanel:
		switch m.CurrentCommitLogOrRefLogComponentShowing {
		case constant.SHOW_COMMITLOG:
			return &m.CurrentRepoCommitLogInfoList, &selections.CommitLogComponent
		case constant.SHOW_REFLOG:
			return &m.CurrentRepoRefLogInfoList, &selections.RefLogComponent
		}
	case constant.CommitFilesComponentPanel:
		return &m.CurrentRepoCommitFilesList, &selections.CommitFilesComponent
	case constant.StashComponentPanel:
		return &m.CurrentRepoStashInfoList, &selections.StashComponent
	}
	return nil, nil
}

// ------------------------------------
//
//	Return the component at a position of the screen and the row of its top border, or "" when
//	there is none
//
// ------------------------------------
func PanelAt(m *types.GittiModel, x int, y int) (component string, top int) {
	const borders = 2
	if x < 0 || y < 0 {
		return "", 0
	}
	if x < m.WindowLeftPanelWidth {
		commitPanel := constant.CommitLogOrRefLogComponentPanel
		if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel ||
			(m.CurrentSelectedComponent == constant.DetailComponentPanel && m.DetailPanelParentComponent == constant.CommitFilesComponentPanel) {
			commitPanel = constant.CommitFilesComponentPanel
		}
		for _, panel := range []struct {
			component string
			height    int
		}{
			{constant.GitStatusComponentPanel, 1},
			{constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel, m.LocalBranchesComponentPanelHeight},
			{constant.ModifiedFilesComponentPanel, m.ModifiedFilesComponentPanelHeight},
			{commitPanel, m.CommitLogComponentPanelHeight},
			{constant.StashComponentPanel, m.StashComponentPanelHeight},
		} {
			if y < top+panel.height+borders {
				return panel.component, top
			}
			top += panel.height + borders
		}
		return "", 0
	}

	bottom := m.DetailComponentPanelHeight + borders
	if y >= bottom {
		if y < bottom+m.LogComponentPanelHeight+borders {
			return constant.LogComponentPanel, bottom
		}
		return "", 0
	}
	height := m.DetailComponentPanelHeight
	if m.IsLineEditingState.Load() {
		// the title of the line editing mode is above the panels
		const titleHeight = 3
		top = titleHeight
		height -= titleHeight
	}
	if m.ShowDetailPanelTwo.Load() {
		if m.DetailComponentPanelLayout == constant.HORIZONTAL {
			if x >= m.WindowLeftPanelWidth+m.DetailComponentPanelWidth/2 {
				return constant.DetailComponentPanelTwo, top
			}
		} else if secondTop := top + height/2 + 1; y >= secondTop {
			return constant.DetailComponentPanelTwo, secondTop
		}
	}
	return constant.DetailComponentPanel, top
}
