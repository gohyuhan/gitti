package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	commitfilesPopUp "github.com/gohyuhan/gitti/tui/popup/commitfiles"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle 'c' key interaction.
//	Responsibility: Initiates the "New Commit" flow. Opens the standard commit popup,
//	resets the commit output view, initializes the input model if necessary,
//	and places the user in typing mode to enter commit details.
//	When on CommitFilesComponentPanel, prompts confirmation to checkout the selected file.
//
// ------------------------------------
func handleNonTypingcKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp == nil {
		if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel {
			selectedItem := m.CurrentRepoCommitFilesList.SelectedItem()
			if selectedItem != nil {
				fileItem, ok := selectedItem.(commitfiles.GitCommitFileItem)
				if ok {
					commitfilesPopUp.InitGitCheckoutCommitFileConfirmPromptPopUpModel(m, fileItem.FilePathname, fileItem.FilePathname, fileItem.CommitHash)
				}
			}
			return m, nil
		}

		m.GitOperations.GitCommit.ClearGitCommitOutput()
		if draft, ok := m.CommitDraft.(*commitPopUp.GitCommitPopUpModel); ok {
			m.PopUp, m.CommitDraft = draft, nil
			draft.InitialCommitStarted.Store(false)
			draft.GitCommitOutputViewport.SetContent("")
		} else {
			commitPopUp.InitGitCommitPopUpModel(m)
		}
	}
	return m, nil
}
