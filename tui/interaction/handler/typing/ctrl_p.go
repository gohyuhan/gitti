package typing

import (
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Ctrl+p key interaction during typing state.
//	Responsibility: Reads the text of the system clipboard. It is inserted at the cursor of the
//	focused input when it arrives.
//
// ------------------------------------
func handleTypingCtrlpKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	popUp := m.PopUpModel
	return m, func() tea.Msg {
		content, err := clipboard.ReadAll()
		return types.ClipboardReadMsg{PopUp: popUp, Content: content, Err: err}
	}
}
