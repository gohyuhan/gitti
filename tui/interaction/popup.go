package interaction

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/interaction/panel"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle a key while a popup is open: the popup's own keys first, then the keys that work the
//	same in every popup. Every other key belongs to the panels behind the popup and is ignored.
//
// ------------------------------------
func handlePopUpKey(m *types.GittiModel, msg tea.KeyPressMsg) (*types.GittiModel, tea.Cmd) {
	key := msg.String()
	if action, ok := m.PopUp.Keys()[key]; ok {
		return m, action(m)
	}
	if key == "esc" {
		m.PopUp = nil
		return m, nil
	}
	if m.IsTyping() {
		return m, handleInputKey(m, msg)
	}
	if move, ok := movement.OfKey(key); ok {
		movement.MovePopUp(m, move)
		return m, nil
	}
	switch key {
	case "left", "h":
		movement.ScrollPopUpSideways(m, -1)
	case "right", "l":
		movement.ScrollPopUpSideways(m, 1)
	case "ctrl+s", "ctrl+u", "ctrl+g", "ctrl+l":
		return m, panel.HandleKey(m, key)
	}
	return m, nil
}

// ------------------------------------
//
//	Handle a key in a popup with inputs
//
// ------------------------------------
func handleInputKey(m *types.GittiModel, msg tea.KeyPressMsg) tea.Cmd {
	input := m.FocusedInput()
	switch msg.String() {
	case "tab":
		moveFocus(m, 1)
		return nil
	case "shift+tab":
		moveFocus(m, -1)
		return nil
	case "enter":
		if _, isMultiLine := input.(*textarea.Model); !isMultiLine {
			return nil
		}
	case "ctrl+p":
		// read in the background, PasteFromClipboard inserts the text when it arrives
		popUp := m.PopUp
		return func() tea.Msg {
			content, err := clipboard.ReadAll()
			return types.ClipboardReadMsg{PopUp: popUp, Input: input, Content: content, Err: err}
		}
	case "ctrl+y":
		cmd, _ := services.StartCopy(m, input.Value())
		return cmd
	}
	if _, ok := m.PopUp.(types.FilterPopUp); ok && moveFilteredList(m, msg.String()) {
		return nil
	}
	return updateInput(m, msg)
}

// ------------------------------------
//
//	Handle the navigation keys in a popup whose input filters a list: the arrow and page keys
//	move the selection. Returns false for a key that belongs to the input.
//
// ------------------------------------
func moveFilteredList(m *types.GittiModel, key string) bool {
	switch key {
	case "up", "down", "pgup", "pgdown":
		move, _ := movement.OfKey(key)
		movement.MovePopUp(m, move)
		return true
	}
	return false
}

// ------------------------------------
//
//	Give the focus to the next input of the popup, or to the previous one when step is -1. It
//	stops at the first and the last input.
//
// ------------------------------------
func moveFocus(m *types.GittiModel, step int) {
	popUp, ok := m.PopUp.(types.InputPopUp)
	if !ok {
		return
	}
	inputs := popUp.Inputs()
	focused := slices.IndexFunc(inputs, types.Input.Focused)
	if next := focused + step; focused >= 0 && next >= 0 && next < len(inputs) {
		types.FocusInput(popUp, inputs[next])
	}
}

// ------------------------------------
//
//	Deliver a message to the active input, and apply the new text if the input filters a list
//
// ------------------------------------
func updateInput(m *types.GittiModel, msg tea.Msg) tea.Cmd {
	return updateGivenInput(m, m.FocusedInput(), msg)
}

func updateGivenInput(m *types.GittiModel, input types.Input, msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch input := input.(type) {
	case *textinput.Model:
		*input, cmd = input.Update(msg)
	case *textarea.Model:
		*input, cmd = input.Update(msg)
	default:
		return nil
	}
	if popUp, ok := m.PopUp.(types.FilterPopUp); ok {
		popUp.ApplyFilter()
	}
	return cmd
}

// ------------------------------------
//
//	Insert the text of the clipboard into the input that had the focus when the user asked for it,
//	unless its popup was closed
//
// ------------------------------------
func PasteFromClipboard(m *types.GittiModel, read types.ClipboardReadMsg) tea.Cmd {
	popUp, ok := m.PopUp.(types.InputPopUp)
	if !ok || m.PopUp != read.PopUp || !slices.Contains(popUp.Inputs(), read.Input) {
		return nil
	}
	if read.Input.Focused() {
		return pasteIntoInput(m, read.Input, read.Content)
	}
	// an input takes text only while it has the focus
	read.Input.Focus()
	defer read.Input.Blur()
	return pasteIntoInput(m, read.Input, read.Content)
}

// ------------------------------------
//
//	Insert pasted text at the cursor of an input. A line break at the end is dropped for a
//	single line input, where it would become a space.
//
// ------------------------------------
func pasteIntoInput(m *types.GittiModel, input types.Input, content string) tea.Cmd {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if _, ok := input.(*textinput.Model); ok {
		content = strings.TrimRight(content, "\r\n")
	}
	return updateGivenInput(m, input, tea.PasteMsg{Content: content})
}
