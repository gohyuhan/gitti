package nontyping

import (
	tea "charm.land/bubbletea/v2"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'b' key interaction.
//	Responsibility: Opens the git blame popup for the currently focused file;
//	sets IsTyping to true so subsequent key events are routed to the popup.
//
// ------------------------------------
func handleNonTypingbKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp == nil {

		blamePopUp.InitBlamePopUpModel(m)

	}
	return m, nil
}
