package typing

import (
	tea "charm.land/bubbletea/v2"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/rebase"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle ESC key interaction during typing state.
//	Responsibility: Acts as a primary cancellation mechanism when the user is in an input field.
//	It clears input models, resets state flags, and dismisses active popups without saving.
//
// ------------------------------------
func handleTypingESCKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch m.PopUp.(type) {
	case *commitPopUp.GitCommitPopUpModel:
		services.GitCommitCancelService(m)
	case *commitPopUp.GitAmendCommitPopUpModel:
		services.GitAmendCommitCancelService(m)
	case *remotePopUp.AddRemotePromptPopUpModel:
		services.GitAddRemoteCancelService(m)
	case *blamePopUp.BlamePopUpModel:
		popUp, ok := m.PopUp.(*blamePopUp.BlamePopUpModel)
		if ok {
			if popUp.ShowingBlameInfo {
				popUp.ResetSelectedBlameFile()
			} else {
				m.PopUp = nil
			}
		}
	case *branchPopUp.ChooseRemoteBranchOptionPopUpModel:
		popUp, ok := m.PopUp.(*branchPopUp.ChooseRemoteBranchOptionPopUpModel)
		if ok {
			if popUp.FilteringInput.Value() != "" {
				popUp.FilteringInput.SetValue("")
				popUp.RemoteBranchOptionList.SetFilterText("")
			} else {
				m.PopUp = nil
			}
		}
	case *branchPopUp.CreateNewBranchPopUpModel,
		*stashPopUp.GitStashMessagePopUpModel,
		*branchPopUp.CreateBranchBasedOnRemotePopUpModel,
		*tagPopUp.CreateTagPopUpModel,
		*remotePopUp.EditRemotePromptPopUpModel,
		*rebasePopUp.GitRebaseBranchInputPopUpModel,
		*interactiverebasePopUp.InteractiveRebaseFixupSquashCommitPopUpModel,
		*interactiverebasePopUp.InteractiveRebaseRewordCommitPopUpModel,
		*worktreePopUp.WorktreeAddNewWorktreePopUpModel,
		*worktreePopUp.WorktreeLockReasonInputPopUpModel:
		m.PopUp = nil
	}
	return m, nil
}
