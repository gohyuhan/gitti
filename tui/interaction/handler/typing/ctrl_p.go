package typing

import (
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Ctrl+p key interaction during typing state.
//	Responsibility: Reads text from the system clipboard and inserts it at the cursor
//	position within the currently focused input field or text area.
//
// ------------------------------------
func handleTypingCtrlpKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	content, err := clipboard.ReadAll()
	if err != nil {
		return m, nil
	}
	return Paste(m, content)
}
