package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/interaction/handler/nontyping"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle mouse interactions: a left click focuses a panel and selects a list row, the wheel
//	moves the list or text under the mouse, or the open popup
//
// ------------------------------------
func GittiMouseInteraction(msg tea.MouseMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if clickMsg, ok := msg.(tea.MouseClickMsg); ok && clickMsg.Mouse().Button == tea.MouseLeft {
		return handleLeftMouseClick(clickMsg, m)
	}
	if _, ok := msg.(tea.MouseWheelMsg); !ok {
		return m, nil
	}

	mouse := msg.Mouse()
	switch mouse.Button {
	case tea.MouseWheelLeft:
		handleSidewaysWheel(m, mouse, -1)
	case tea.MouseWheelRight:
		handleSidewaysWheel(m, mouse, 1)
	default:
		if move, ok := keyutil.MoveOfWheel(mouse.Button); ok {
			handleVerticalWheel(m, mouse, move)
		}
	}
	return m, nil
}

// ------------------------------------
//
//	Move the selection of the list under the mouse, or scroll the text under it. A list stays as it
//	is while lines of a file are edited or a filter is typed.
//
// ------------------------------------
func handleVerticalWheel(m *types.GittiModel, mouse tea.Mouse, move keyutil.Move) {
	if m.ShowPopUp.Load() {
		keyutil.MovePopUp(m, move)
		return
	}
	component, _ := layout.PanelAt(m, mouse.X, mouse.Y)
	switch component {
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		nontyping.MovePanel(m, component, move)
	case constant.LogComponentPanel:
		keyutil.Scroll(&m.CurrentLogComponentViewport, move)
	default:
		if !m.IsLineEditingState.Load() && !m.IsPanelFiltering.Load() {
			nontyping.MovePanel(m, component, move)
		}
	}
}

func handleSidewaysWheel(m *types.GittiModel, mouse tea.Mouse, columns int) {
	if m.ShowPopUp.Load() {
		keyutil.ScrollPopUpSideways(m, columns)
		return
	}
	if component, _ := layout.PanelAt(m, mouse.X, mouse.Y); component == constant.DetailComponentPanelTwo {
		keyutil.ScrollSideways(&m.DetailPanelTwoViewport, columns)
	} else {
		keyutil.ScrollSideways(&m.DetailPanelViewport, columns)
	}
}
