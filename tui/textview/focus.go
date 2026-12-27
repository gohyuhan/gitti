package textview

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the text that the navigation keys scroll, or nil, and its line cursor or its first
//	visible line
//
// ------------------------------------
func Focused(m *types.GittiModel) (text *viewport.Model, line int) {
	if m.ShowPopUp.Load() {
		if popUp, ok := m.PopUpModel.(types.ViewportPopUp); ok {
			text = popUp.FocusedViewport()
		}
	} else {
		switch m.CurrentSelectedComponent {
		case constant.DetailComponentPanel, constant.LogComponentPanel: // the details show the whole log
			text = &m.Details[0].Viewport
		case constant.DetailComponentPanelTwo:
			text = &m.Details[1].Viewport
		}
	}
	if text == nil {
		return nil, 0
	}
	if cursor := lineCursor(m, text); cursor != nil {
		return text, *cursor
	}
	return text, positionAt(text, 0, 0).Line
}
