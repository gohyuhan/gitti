package panel

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Move the selection of a list panel, the line editing cursor, or the text of the detail panel
//
// ------------------------------------
func Move(m *types.GittiModel, component string, move movement.Move) {
	if panelList, navigationIndex := layout.PanelList(m, component); panelList != nil {
		if movement.MoveSelection(panelList, move) {
			*navigationIndex = panelList.Index()
			if component == m.CurrentSelectedComponent || component == m.DetailPanelParentComponent {
				services.FetchDetailComponentPanelInfoService(m, true)
			}
		}
		return
	}

	if component == constant.LogComponentPanel {
		component = constant.DetailComponentPanel // it shows the whole log
	}
	if detail := utils.DetailPanel(m, component); detail != nil {
		if m.IsLineEditingState.Load() {
			layout.MoveLineCursor(detail, move.Index)
		} else {
			movement.Scroll(&detail.Viewport, move)
		}
	}
}

func scrollDetailSideways(m *types.GittiModel, columns int) tea.Cmd {
	detail := &m.Details[0]
	if m.CurrentSelectedComponent == constant.DetailComponentPanelTwo {
		detail = &m.Details[1]
	}
	movement.ScrollSideways(&detail.Viewport, columns)
	return nil
}

func focusPanel(m *types.GittiModel, index int) tea.Cmd {
	if component := constant.ComponentPanelNavigationList[index]; m.CurrentSelectedComponent != component {
		m.CurrentSelectedComponent = component
		m.CurrentSelectedComponentIndex = index
		m.DetailPanelParentComponent = ""
		services.FetchDetailComponentPanelInfoService(m, true)
	}
	return nil
}

func focusPanelNextTo(m *types.GittiModel, step int) tea.Cmd {
	if index := m.CurrentSelectedComponentIndex + step; index >= 0 && index < len(constant.ComponentPanelNavigationList) {
		return focusPanel(m, index)
	}
	return nil
}

func focusLog(m *types.GittiModel) tea.Cmd {
	if m.CurrentSelectedComponent != constant.LogComponentPanel {
		m.CurrentSelectedComponent = constant.LogComponentPanel
		m.DetailPanelParentComponent = ""
		services.FetchDetailComponentPanelInfoService(m, true)
	}
	return nil
}

// ------------------------------------
//
//	Show the list next to the current one in a panel that has several lists
//
// ------------------------------------
func showListNextTo(m *types.GittiModel, step int) tea.Cmd {
	var showing *string
	var lists []string
	switch m.CurrentSelectedComponent {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		showing = &m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing
		lists = []string{constant.SHOW_LOCAL_BRANCH, constant.SHOW_TAG, constant.SHOW_REMOTE, constant.SHOW_WORKTREE}
	case constant.CommitLogOrRefLogComponentPanel:
		showing = &m.CurrentCommitLogOrRefLogComponentShowing
		lists = []string{constant.SHOW_COMMITLOG, constant.SHOW_REFLOG}
	default:
		return nil
	}
	if index := slices.Index(lists, *showing) + step; index >= 0 && index < len(lists) {
		*showing = lists[index]
		services.FetchDetailComponentPanelInfoService(m, true)
	}
	return nil
}

// ------------------------------------
//
//	Start typing the filter of the focused list
//
// ------------------------------------
func filterList(m *types.GittiModel) tea.Cmd {
	filterKey := utils.CurrentPanelFilterKey(m)
	if m.IsLineEditingState.Load() || filterKey == "" {
		return nil
	}
	if m.PanelFilterQuery == nil {
		m.PanelFilterQuery = make(map[string]string)
	}
	m.PanelFilterInput.SetValue(m.PanelFilterQuery[filterKey])
	m.PanelFilterInput.CursorEnd()
	m.IsPanelFiltering.Store(true)
	return nil
}
