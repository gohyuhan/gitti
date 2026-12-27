package nontyping

import (
	tea "charm.land/bubbletea/v2"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'A' key interaction.
//	Responsibility: Opens the popup to amend the latest commit.
//
// ------------------------------------
func handleNonTypingAKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if !m.ShowPopUp.Load() {
		commitPopUp.OpenAmendCommit(m)
	}
	return m, nil
}
