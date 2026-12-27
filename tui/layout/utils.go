package layout

import (
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Recompute and apply all panel widths and heights from the current terminal
//	dimensions and left-panel ratio. Called on every window-resize event.
//
// ------------------------------------
func TuiWindowSizing(m *types.GittiModel) {
	// Compute panel widths
	m.WindowLeftPanelWidth = int(float64(m.Width) * m.WindowLeftPanelRatio)
	m.DetailComponentPanelWidth = m.Width - m.WindowLeftPanelWidth

	m.WindowCoreContentHeight = m.Height - constant.MainPageKeyBindingLayoutPanelHeight - 2*constant.Padding

	// calculate the log component height based on the ratio of the window core content height
	logComponentHeight := int(float64(m.WindowCoreContentHeight) * constant.LogComponentHeightRatio)
	// if the calculated log component height is less than the minimum log component height,
	// set the log component height to the minimum log component height
	logComponentHeight = max(logComponentHeight, constant.MinLogComponentHeight)
	m.LogComponentPanelHeight = logComponentHeight
	m.DetailComponentPanelHeight = m.WindowCoreContentHeight - 2*constant.Padding - logComponentHeight

	// update the dynamic size of the left panel
	LeftPanelDynamicResize(m)

	ResizeDetailPanels(m)

	// log panel (the height is fixed)
	m.CurrentLogComponentViewport.SetWidth(m.DetailComponentPanelWidth - 2)
	m.CurrentLogComponentViewport.SetHeight(m.LogComponentPanelHeight)
}

// ------------------------------------
//
//	Resize the panels of the left column. The focused panel gets the most room and the others
//	share the rest. In a short window the others shrink to one line, so the focused one can show
//	more than a single item.
//
// ------------------------------------
func LeftPanelDynamicResize(m *types.GittiModel) {
	const borders = 2
	// every panel below the status panel, which always has one line
	panelCount := len(constant.ComponentPanelNavigationList) - 1
	available := m.WindowCoreContentHeight - 1 - panelCount*borders

	focused := focusedLeftPanel(m)
	var focusedHeight, otherHeight int
	switch {
	case focused == "":
		otherHeight = max(constant.MinUnSelectedComponentPanelHeight, available/panelCount)
	case m.Height < constant.CompactLeftPanelWindowHeight:
		otherHeight = constant.CompactPanelHeight
	default:
		otherHeight = max(constant.MinUnSelectedComponentPanelHeight, int(float64(available)*(1.0-constant.SelectedLeftPanelComponentHeightRatio))/(panelCount-1))
	}
	focusedHeight = available - otherHeight*(panelCount-1)

	heightOf := func(component string) int {
		if component == focused {
			return focusedHeight
		}
		return otherHeight
	}
	branchHeight := heightOf(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	m.LocalBranchesComponentPanelHeight = branchHeight
	m.TagsComponentPanelHeight = branchHeight
	m.RemoteComponentPanelHeight = branchHeight
	m.WorktreeComponentPanelHeight = branchHeight
	m.ModifiedFilesComponentPanelHeight = heightOf(constant.ModifiedFilesComponentPanel)
	if focused == "" {
		// the files get the lines that cannot be shared equally
		m.ModifiedFilesComponentPanelHeight = focusedHeight
	}
	commitHeight := heightOf(constant.CommitLogOrRefLogComponentPanel)
	m.CommitLogComponentPanelHeight = commitHeight
	m.RefLogComponentPanelHeight = commitHeight
	m.StashComponentPanelHeight = heightOf(constant.StashComponentPanel)

	// update all components Width and Height
	m.CurrentRepoBranchesInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoBranchesInfoList.SetHeight(m.LocalBranchesComponentPanelHeight)

	m.CurrentRepoTagInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoTagInfoList.SetHeight(m.TagsComponentPanelHeight)

	m.CurrentRepoRemoteInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoRemoteInfoList.SetHeight(m.RemoteComponentPanelHeight)

	m.CurrentRepoWorktreeInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoWorktreeInfoList.SetHeight(m.WorktreeComponentPanelHeight)

	m.CurrentRepoModifiedFilesInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoModifiedFilesInfoList.SetHeight(m.ModifiedFilesComponentPanelHeight)

	m.CurrentRepoCommitLogInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoCommitLogInfoList.SetHeight(m.CommitLogComponentPanelHeight)

	m.CurrentRepoCommitFilesList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoCommitFilesList.SetHeight(m.CommitLogComponentPanelHeight)

	m.CurrentRepoRefLogInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoRefLogInfoList.SetHeight(m.RefLogComponentPanelHeight)

	m.CurrentRepoStashInfoList.SetWidth(m.WindowLeftPanelWidth - 2)
	m.CurrentRepoStashInfoList.SetHeight(m.StashComponentPanelHeight)
}

// ------------------------------------
//
//	Return the left panel that gets the most room: the focused one, the one whose details have the
//	focus, or the branches while the status panel has it. "" when the log panel has the focus.
//
// ------------------------------------
func focusedLeftPanel(m *types.GittiModel) string {
	component := m.CurrentSelectedComponent
	if component == constant.DetailComponentPanel || component == constant.DetailComponentPanelTwo {
		component = m.DetailPanelParentComponent
	}
	switch component {
	case constant.GitStatusComponentPanel:
		return constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel
	case constant.CommitFilesComponentPanel:
		return constant.CommitLogOrRefLogComponentPanel
	case constant.LogComponentPanel:
		return ""
	}
	return component
}
