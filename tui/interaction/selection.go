package interaction

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Handle a key while a text is marked: the navigation keys mark more or fewer lines, "y" copies
//	them, and "v" and esc end the marking. Any other key ends it too, and then does what it always
//	does. "v" starts to mark lines of the focused text. Returns false for a key that is not used.
//
// ------------------------------------
func handleSelectionKey(m *types.GittiModel, key string) (cmd tea.Cmd, isUsed bool) {
	if !textview.HasSelection(m) || key == "v" && m.Selection.State == types.SelectionCopied {
		m.Selection = types.Selection{}
		if key != "v" {
			return nil, false
		}
		if text, line := focusedText(m); text != nil {
			textview.StartWithKeys(m, text, line)
		}
		return nil, true
	}

	if m.Selection.State == types.SelectionByKeys {
		if move, ok := keyutil.MoveOfKey(key); ok {
			textview.MoveEnd(m, move.Index)
			return nil, true
		}
		switch key {
		case "y":
			return copySelection(m), true
		case "left", "h":
			keyutil.ScrollSideways(m.Selection.Text, -1)
			return nil, true
		case "right", "l":
			keyutil.ScrollSideways(m.Selection.Text, 1)
			return nil, true
		}
	}
	m.Selection = types.Selection{}
	return nil, key == "esc" || key == "v"
}

// ------------------------------------
//
//	Copy the marked text. It stays marked until the next key or click.
//
// ------------------------------------
func copySelection(m *types.GittiModel) tea.Cmd {
	m.Selection.State = types.SelectionCopied
	cmd, _ := services.StartCopy(m, textview.SelectedText(m))
	return cmd
}

// ------------------------------------
//
//	Return the text that the navigation keys scroll, and its line cursor or its first visible line
//
// ------------------------------------
func focusedText(m *types.GittiModel) (*viewport.Model, int) {
	if m.ShowPopUp.Load() {
		if popUp, ok := m.PopUpModel.(types.ViewportPopUp); ok {
			if text := popUp.FocusedViewport(); text != nil {
				return text, textview.FirstVisibleLine(text)
			}
		}
		return nil, 0
	}
	component := m.CurrentSelectedComponent
	if component == constant.LogComponentPanel {
		component = constant.DetailComponentPanel // it shows the whole log
	}
	detail := utils.DetailPanel(m, component)
	if detail == nil {
		return nil, 0
	}
	if m.IsLineEditingState.Load() {
		return &detail.Viewport, detail.Line
	}
	return &detail.Viewport, textview.FirstVisibleLine(&detail.Viewport)
}
