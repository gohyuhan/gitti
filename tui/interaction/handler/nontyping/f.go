package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'f' key interaction.
//	Responsibility: Initiates the "fetch" operation. Specifically checks if the user is in the
//	Tag component view. If no remotes exist, prompts to add one. If remotes exist,
//	either directly fetches tags (if 1 remote) or opens a popup to select which remote to fetch tags from.
//
// ------------------------------------
func handleNonTypingfKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if (m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel || m.DetailPanelParentComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel) &&
		m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_TAG {
		return m, remotePopUp.WithRemote(m, m.GitOperations.GitRemote.FetchRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
			tagPopUp.InitChooseFetchTagOptionPopUpModel(m, remoteName)
			return nil
		})
	}
	return m, nil
}
