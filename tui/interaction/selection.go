package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle a key while a text is marked: the navigation actions mark more or fewer lines, and there
//	are actions to copy them and to end the marking. Any other key ends it too, and then does what
//	it always does. Returns false for a key that is not used.
//
// ------------------------------------
func handleSelection(m *types.GittiModel, key string, keyMode keymap.Mode, action keymap.Action) (cmd tea.Cmd, isUsed bool) {
	if !textview.HasSelection(m) {
		return nil, false
	}
	if mode.IsMarking(m) && (keyMode == keymap.MarkingMode || keyMode == keymap.NavigationMode) {
		return runInMarking(m, action), true
	}
	isMarkingAgain := m.Selection.State == types.SelectionCopied && action == keymap.StartMarking
	m.Selection = types.Selection{}
	return nil, !isMarkingAgain && keymap.Current.Action(keymap.MarkingMode, key) == keymap.EndMarking
}

func runInMarking(m *types.GittiModel, action keymap.Action) tea.Cmd {
	if move, ok := movement.OfAction(action); ok {
		textview.MoveEnd(m, move.Index)
		return nil
	}
	switch action {
	case keymap.CopyMarked:
		return copySelection(m)
	case keymap.EndMarking:
		m.Selection = types.Selection{}
	case keymap.ScrollLeft:
		movement.ScrollSideways(m.Selection.Text, -1)
	case keymap.ScrollRight:
		movement.ScrollSideways(m.Selection.Text, 1)
	}
	return nil
}

// ------------------------------------
//
//	Copy the marked text
//
// ------------------------------------
func copySelection(m *types.GittiModel) tea.Cmd {
	m.Selection.State = types.SelectionCopied
	cmd, _ := services.StartCopy(m, textview.SelectedText(m))
	return cmd
}
