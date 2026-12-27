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
//	Handle Ctrl+k key interaction.
//	Responsibility: Global "Skip" operation.
//	Used primarily to skip the current commit during an interactive rebase
//	or similar multi-step git states where skipping is a valid option.
//	Asks first, and does nothing if there is nothing to skip.
//
// ------------------------------------
func handleNonTypingCtrlkKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if !m.ShowPopUp.Load() {
		if command := m.GitOperations.GitStateUniversalUtils.PausedCommandFor("skip"); command != "" {
			question := fmt.Sprintf(i18n.LANGUAGEMAPPING.SkipConfirmation, command)
			confirmPopUp.Open(m, question, nil, func(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
				services.GitStateUniversalUtilsSkipService(m)
				return m, nil
			})
		}
	}
	return m, nil
}
