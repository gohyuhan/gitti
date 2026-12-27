package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/types"
)

func handleNonTypingOKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	return launchEditor(m, m.RepoPath)
}
