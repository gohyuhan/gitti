package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/interaction/handler/nontyping"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle mouse interactions: a left click acts on what is under the mouse, a drag moves the border
//	between the left and the right panels or marks a text, which is copied when the button is
//	released, and the wheel moves the list or text under the mouse, or the open popup
//
// ------------------------------------
func GittiMouseInteraction(msg tea.MouseMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	mouse := msg.Mouse()
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if mouse.Button == tea.MouseLeft {
			return handleLeftMouseClick(msg, m)
		}
		return m, nil
	case tea.MouseMotionMsg:
		return drag(m, mouse)
	case tea.MouseReleaseMsg:
		model, cmd := drag(m, mouse)
		m.Mouse.IsDividerDragged = false
		if m.Selection.State == types.SelectionDragged {
			cmd = copySelection(m)
		} else {
			m.Selection = types.Selection{}
		}
		return model, cmd
	}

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
//	Move the border between the left and the right panels along with the mouse while it is dragged,
//	or mark the text up to the mouse
//
// ------------------------------------
func drag(m *types.GittiModel, mouse tea.Mouse) (*types.GittiModel, tea.Cmd) {
	if !m.Mouse.IsDividerDragged {
		textview.Drag(m, mouse.X, mouse.Y)
		return m, nil
	}
	return nontyping.SetLeftPanelRatio(m, layout.LeftPanelRatio(m, mouse.X+m.Mouse.DividerGrab))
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
		keyutil.ScrollSideways(&m.Details[1].Viewport, columns)
	} else {
		keyutil.ScrollSideways(&m.Details[0].Viewport, columns)
	}
}
