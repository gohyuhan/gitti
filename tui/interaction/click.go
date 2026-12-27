package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle a left mouse click on the main page: focus the clicked panel like its keybinding would,
//	and select the clicked row of a list. Ignored while a popup, line editing, or panel filter
//	typing is active.
//
// ------------------------------------
func handleLeftMouseClick(msg tea.MouseClickMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.ShowPopUp.Load() || m.IsLineEditingState.Load() || m.IsPanelFiltering.Load() {
		return m, nil
	}

	component, top := layout.PanelAt(m, msg.Mouse().X, msg.Mouse().Y)
	switch component {
	case "":
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		focusDetailPanel(m, component)
	case constant.LogComponentPanel:
		if m.CurrentSelectedComponent != component {
			m.CurrentSelectedComponent = component
			m.DetailPanelParentComponent = ""
			services.FetchDetailComponentPanelInfoService(m, true)
		}
	default:
		// the row must be known before the panel gets the focus, which resizes the panels.
		// the rows start below the top border and the title
		selectionChanged := selectClickedRow(m, component, msg.Mouse().Y-top-2)
		if m.CurrentSelectedComponent != component {
			m.CurrentSelectedComponent = component
			m.CurrentSelectedComponentIndex = leftPanelIndex(component)
			m.DetailPanelParentComponent = ""
			layout.LeftPanelDynamicResize(m)
			services.FetchDetailComponentPanelInfoService(m, true)
		} else if selectionChanged {
			services.FetchDetailComponentPanelInfoService(m, true)
		}
	}
	return m, nil
}

// ------------------------------------
//
//	Focus one of the detail panels. The panel that had the focus is remembered, so esc returns to it.
//
// ------------------------------------
func focusDetailPanel(m *types.GittiModel, component string) {
	switch m.CurrentSelectedComponent {
	case constant.GitStatusComponentPanel:
		return
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
	default:
		m.DetailPanelParentComponent = m.CurrentSelectedComponent
	}
	m.CurrentSelectedComponent = component
}

func leftPanelIndex(component string) int {
	if component == constant.CommitFilesComponentPanel {
		component = constant.CommitLogOrRefLogComponentPanel
	}
	for index, panel := range constant.ComponentPanelNavigationList {
		if panel == component {
			return index
		}
	}
	return 0
}

// ------------------------------------
//
//	Select the clicked row of a list panel, where row 0 is the first visible item. Returns true
//	when the selection changed.
//
// ------------------------------------
func selectClickedRow(m *types.GittiModel, component string, row int) bool {
	clickedList, navigationIndex := layout.PanelList(m, component)
	if clickedList == nil || row < 0 || row >= clickedList.Paginator.PerPage {
		return false
	}
	index := clickedList.Paginator.Page*clickedList.Paginator.PerPage + row
	if index >= len(clickedList.Items()) || index == clickedList.Index() {
		return false
	}
	clickedList.Select(index)
	*navigationIndex = index
	return true
}
