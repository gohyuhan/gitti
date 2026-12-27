package nontyping

import (
	tea "charm.land/bubbletea/v2"
	commitlogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'a' key interaction.
//	Responsibility: Used contextually within popups. Specifically handles 'apply' actions
//	for git cherry-pick popups, shifting the model state to confirm the application
//	of cherry-picked commits.
//
// ------------------------------------
func handleNonTypingaKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp != nil {
		switch m.PopUp.(type) {
		case *commitlogPopUp.GitCherryPickPopUpModel, *commitlogPopUp.GitEditCherryPickPopUpModel:
			m.PopUp = &commitlogPopUp.GitCherryPickApplyConfirmPopUpModel{}
		}
	}
	return m, nil
}
