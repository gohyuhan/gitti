package nontyping

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Ctrl+a key interaction.
//	Responsibility: Global "Abort" operation.
//	Attempts to actively abort ongoing multi-step git state operations
//	like an incomplete merge, rebase, or cherry-pick.
//	Asks first, and does nothing if there is nothing to abort.
//
// ------------------------------------
func handleNonTypingCtrlaKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if !m.ShowPopUp.Load() {
		if command := m.GitOperations.GitStateUniversalUtils.PausedCommandFor("abort"); command != "" {
			question := fmt.Sprintf(i18n.LANGUAGEMAPPING.AbortConfirmation, command)
			confirmPopUp.Open(m, question, nil, func(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
				services.GitStateUniversalUtilsAbortService(m)
				return m, nil
			})
		}
	}
	return m, nil
}
