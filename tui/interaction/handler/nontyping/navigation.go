package nontyping

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Handle the vertical navigation keys (arrows, page up/down, home, end and their letters): move
//	the selection of the focused list or scroll the focused text, in the open popup if there is one
//
// ------------------------------------
func handleNonTypingVerticalNavigation(m *types.GittiModel, move keyutil.Move) (*types.GittiModel, tea.Cmd) {
	if m.ShowPopUp.Load() {
		keyutil.MovePopUp(m, move)
	} else {
		MovePanel(m, m.CurrentSelectedComponent, move)
	}
	return m, nil
}

// ------------------------------------
//
//	Move the selection of a list panel, the line editing cursor, or the text of the detail panel
//
// ------------------------------------
func MovePanel(m *types.GittiModel, component string, move keyutil.Move) {
	if panelList, navigationIndex := layout.PanelList(m, component); panelList != nil {
		if keyutil.MoveSelection(panelList, move) {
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
			keyutil.Scroll(&detail.Viewport, move)
		}
	}
}

// ------------------------------------
//
//	Handle the left and right keys: scroll the text of the open popup or of the detail panel
//	sideways, to the left when columns is negative
//
// ------------------------------------
func handleNonTypingSidewaysNavigation(m *types.GittiModel, columns int) (*types.GittiModel, tea.Cmd) {
	switch {
	case m.ShowPopUp.Load():
		keyutil.ScrollPopUpSideways(m, columns)
	case m.CurrentSelectedComponent == constant.DetailComponentPanelTwo:
		keyutil.ScrollSideways(&m.Details[1].Viewport, columns)
	default:
		keyutil.ScrollSideways(&m.Details[0].Viewport, columns)
	}
	return m, nil
}
