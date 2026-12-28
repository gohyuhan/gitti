package interaction

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Run an action of the focused input of a popup
//
// ------------------------------------
func runInInput(m *types.GittiModel, action keymap.Action) tea.Cmd {
	input := m.FocusedInput()
	switch action {
	case keymap.NextInput:
		moveFocus(m, 1)
	case keymap.PreviousInput:
		moveFocus(m, -1)
	case keymap.Paste:
		// read in the background, PasteFromClipboard inserts the text when it arrives
		popUp := m.PopUp
		return func() tea.Msg {
			content, err := clipboard.ReadAll()
			return types.ClipboardReadMsg{PopUp: popUp, Input: input, Content: content, Err: err}
		}
	case keymap.CopyInput:
		cmd, _ := services.StartCopy(m, input.Value())
		return cmd
	}
	return nil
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
