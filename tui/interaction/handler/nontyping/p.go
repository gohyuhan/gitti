package nontyping

import (
	tea "charm.land/bubbletea/v2"
	pushPopUp "github.com/gohyuhan/gitti/tui/popup/push"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'p' key interaction.
//	Responsibility: Initiates the "push" operation.
//	Checks for existing remotes; if none exist, prompts to add one.
//	If remotes exist, it figures out the appropriate remote to push to,
//	often opening a popup for the user to select the push argument (e.g., force push)
//	or the specific remote if multiple exist.
//
// ------------------------------------
func handleNonTypingpKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.GitOperations.GitRemote.CheckRemoteExist(false) {
		if reason := services.NothingToPushReason(m); reason != "" {
			services.ShowPushProblem(m, []string{reason})
			return m, nil
		}
	}
	return m, remotePopUp.WithRemote(m, m.GitOperations.GitRemote.PushRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
		pushPopUp.InitChoosePushTypePopUpModel(m, m.GitOperations.GitCommit.PushTargets(remoteName, m.CheckOutBranch))
		return nil
	})
}
