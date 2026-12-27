package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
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
		if text, line := textview.Focused(m); text != nil {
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
