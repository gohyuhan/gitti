package interaction

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/interaction/panel"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	tea "charm.land/bubbletea/v2"
)

// ------------------------------------
//
//	Entry point for all Bubbletea key-press events. ctrl+c always quits. Every other key runs the
//	action that the keymap gives it now, or goes to the text that is typed.
//
// ------------------------------------
func GittiKeyInteraction(msg tea.KeyPressMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	key := msg.String()
	if key == keymap.ForceQuit {
		return m, panel.Quit(m)
	}
	if m.IsPanelFiltering.Load() && utils.CurrentPanelFilterKey(m) == "" {
		m.IsPanelFiltering.Store(false)
		return m, nil
	}

	keyMode, action := mode.Resolve(keymap.Current, m, key)
	switch {
	case m.IsPanelFiltering.Load():
		if action == "" {
			return updatePanelFilterInput(msg, m, utils.CurrentPanelFilterKey(m))
		}
	case textview.IsTypingSearch(m):
		if action == "" {
			return m, textview.UpdateSearch(m, msg)
		}
	case m.IsTyping():
		m.Selection = types.Selection{}
		if action == "" {
			return m, typeIntoInput(m, msg)
		}
	default:
		if cmd, isUsed := handleSelection(m, key, keyMode, action); isUsed {
			return m, cmd
		}
	}
	return m, runAction(m, keyMode, action)
}

// ------------------------------------
//
//	Run what a default key does now, whatever key the user has given to it
//
// ------------------------------------
func runDefaultKey(m *types.GittiModel, key string) tea.Cmd {
	keyMode, action := mode.Resolve(keymap.Default, m, key)
	return runAction(m, keyMode, action)
}

// ------------------------------------
//
//	Run an action of an active mode
//
// ------------------------------------
func runAction(m *types.GittiModel, keyMode keymap.Mode, action keymap.Action) tea.Cmd {
	switch keyMode {
	case "":
		return nil
	case keymap.QueryMode:
		endQuery(m, action)
		return nil
	case keymap.TextMode, keymap.SearchResultsMode:
		runInText(m, action)
		return nil
	case keymap.InputMode:
		return runInInput(m, action)
	case keymap.NavigationMode:
		navigate(m, action)
		return nil
	}
	if m.PopUp != nil && keyMode != keymap.EverywhereMode {
		if run := m.PopUp.Actions()[action]; run != nil {
			return run(m)
		}
		m.PopUp = nil // only keymap.Close is available without being listed
		return nil
	}
	return panel.Run(m, action)
}

// ------------------------------------
//
//	Move or scroll the open popup, or the focused panel
//
// ------------------------------------
func navigate(m *types.GittiModel, action keymap.Action) {
	if move, ok := movement.OfAction(action); ok {
		if m.PopUp != nil {
			movement.MovePopUp(m, move)
		} else {
			panel.Move(m, m.CurrentSelectedComponent, move)
		}
		return
	}
	columns := 1
	if action == keymap.ScrollLeft {
		columns = -1
	}
	if m.PopUp != nil {
		movement.ScrollPopUpSideways(m, columns)
	} else {
		panel.ScrollDetailSideways(m, columns)
	}
}

// ------------------------------------
//
//	Give a key without an action to the focused input. Enter is only text in an input with several
//	lines.
//
// ------------------------------------
func typeIntoInput(m *types.GittiModel, msg tea.KeyPressMsg) tea.Cmd {
	if _, isMultiLine := m.FocusedInput().(*textarea.Model); !isMultiLine && msg.String() == "enter" {
		return nil
	}
	return updateInput(m, msg)
}

// ------------------------------------
//
//	Entry point for text that the user pastes into the terminal. It goes to the input the
//	user types into, and is ignored while there is none, so it never runs as key bindings.
//
// ------------------------------------
func GittiPasteInteraction(msg tea.PasteMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch {
	case m.IsPanelFiltering.Load():
		if filterKey := utils.CurrentPanelFilterKey(m); filterKey != "" {
			return updatePanelFilterInput(tea.PasteMsg{Content: strings.TrimSpace(msg.Content)}, m, filterKey)
		}
	case textview.IsTypingSearch(m):
		return m, textview.UpdateSearch(m, tea.PasteMsg{Content: strings.TrimSpace(msg.Content)})
	case m.IsTyping():
		return m, pasteIntoInput(m, m.FocusedInput(), msg.Content)
	}
	return m, nil
}
