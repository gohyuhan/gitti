package panel

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/types"
)

// pressKey runs the action that a key has in the focused panel.
func pressKey(m *types.GittiModel, key string) tea.Cmd {
	_, action := mode.Resolve(keymap.Current, m, key)
	return Run(m, action)
}

func TestEveryActionOfThePanelsDoesSomething(t *testing.T) {
	runElsewhere := append([]keymap.Mode{
		keymap.NavigationMode, keymap.TextMode, keymap.SearchResultsMode, keymap.MarkingMode, keymap.InputMode,
		keymap.QueryMode, keymap.PopupMode,
	}, keymap.PopUpModes...)
	for _, of := range keymap.Modes() {
		if slices.Contains(runElsewhere, of) {
			continue
		}
		for _, action := range keymap.ActionsOf(of) {
			if !slices.ContainsFunc(panelActions, func(actions types.Actions) bool { return actions[action] != nil }) {
				t.Errorf("%s: nothing runs %q", of, action)
			}
		}
	}
}
