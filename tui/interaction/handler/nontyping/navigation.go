package nontyping

import (
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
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

	lineEditing := &m.LineEditingIndexPositionAndInfo
	switch component {
	case constant.DetailComponentPanel, constant.LogComponentPanel:
		if m.IsLineEditingState.Load() {
			moveLineEditingCursor(m, &m.DetailPanelViewport, move, &lineEditing.DetailPanelViewportActualCurrentIndex, &lineEditing.DetailPanelViewportIndexPosition)
		} else {
			keyutil.Scroll(&m.DetailPanelViewport, move)
		}
	case constant.DetailComponentPanelTwo:
		if m.IsLineEditingState.Load() {
			moveLineEditingCursor(m, &m.DetailPanelTwoViewport, move, &lineEditing.DetailPanelTwoViewportActualCurrentIndex, &lineEditing.DetailPanelTwoViewportIndexPosition)
		} else {
			keyutil.Scroll(&m.DetailPanelTwoViewport, move)
		}
	}
}

// ------------------------------------
//
//	Move the line editing cursor of vp and scroll so that it stays visible. lineIndex is its line
//	in the whole text, row its line on the screen.
//
// ------------------------------------
func moveLineEditingCursor(m *types.GittiModel, vp *viewport.Model, move keyutil.Move, lineIndex *int, row *int) {
	visibleRows := vp.VisibleLineCount()
	*lineIndex = move.Index(*lineIndex, vp.TotalLineCount(), visibleRows)
	if *lineIndex < vp.YOffset() {
		vp.SetYOffset(*lineIndex)
	} else if *lineIndex >= vp.YOffset()+visibleRows {
		vp.SetYOffset(*lineIndex - visibleRows + 1)
	}
	*row = *lineIndex - vp.YOffset()
	layout.SetLineEditingCursorViewportContent(m, m.DetailPanelViewport.VisibleLineCount(), m.DetailPanelTwoViewport.VisibleLineCount())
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
		keyutil.ScrollSideways(&m.DetailPanelTwoViewport, columns)
	default:
		keyutil.ScrollSideways(&m.DetailPanelViewport, columns)
	}
	return m, nil
}
