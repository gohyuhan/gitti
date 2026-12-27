package typing

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Ctrl+y key interaction during typing state.
//	Responsibility: Copies the entire content of the currently focused input field
//	or text area into the system clipboard.
//
// ------------------------------------
func handleTypingCtrlyKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	var content string
	input, textArea := activeInput(m)
	switch {
	case input != nil:
		content = input.Value()
	case textArea != nil:
		content = textArea.Value()
	}

	cmd, _ := services.StartCopy(m, content)
	return m, cmd
}
