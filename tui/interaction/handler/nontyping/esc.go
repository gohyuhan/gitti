package nontyping

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	commitfilesPopUp "github.com/gohyuhan/gitti/tui/popup/commitfiles"
	commitlogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	copypopup "github.com/gohyuhan/gitti/tui/popup/copypopup"
	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	failurePopUp "github.com/gohyuhan/gitti/tui/popup/failure"
	filesPopUp "github.com/gohyuhan/gitti/tui/popup/files"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	pullPopUp "github.com/gohyuhan/gitti/tui/popup/pull"
	pushPopUp "github.com/gohyuhan/gitti/tui/popup/push"
	reflogPopUp "github.com/gohyuhan/gitti/tui/popup/reflog"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	resolvePopUp "github.com/gohyuhan/gitti/tui/popup/resolve"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Esc key interaction.
//	Responsibility: Universal "cancel" or "back" operation.
//	- If operations are processing (pushing, pulling, etc.), blocking esc prevents interruption.
//	- Cancels out of active background git services if possible.
//	- Dismisses almost any active open popup, returning the user to the underlying view.
//	- If in Detail line-editing mode, exits that specific mode back to the parent panel.
//
// ------------------------------------
func handleNonTypingEscKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp != nil {
		switch m.PopUp.(type) {
		case *outputPopUp.PopUp:
			outputPopUp.Close(m)
		case *failurePopUp.GitOperationFailedPopUpModel:
			failurePopUp.Close(m)
		case *confirmPopUp.ConfirmPopUpModel:
			confirmPopUp.Close(m)
		case *keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel,
			*copypopup.Model,
			*remotePopUp.ChooseRemotePopUpModel,
			*pushPopUp.ChoosePushTypePopUpModel,
			*branchPopUp.ChooseNewBranchTypeOptionPopUpModel,
			*branchPopUp.ChooseSwitchBranchTypePopUpModel,
			*pullPopUp.ChooseGitPullTypePopUpModel,
			*discardPopUp.GitDiscardTypeOptionPopUpModel,
			*discardPopUp.GitDiscardConfirmPromptPopUpModel,
			*stashPopUp.GitStashConfirmPromptPopUpModel,
			*resolvePopUp.GitResolveConflictOptionPopUpModel,
			*branchPopUp.GitDeleteBranchConfirmPromptPopUpModel,
			*commitPopUp.GitResetLatestCommitTypeOptionPopUpModel,
			*commitPopUp.GitResetLatestCommitConfirmPromptPopUpModel,
			*commitPopUp.GitResetToSelectedCommitTypeOptionPopUpModel,
			*commitPopUp.GitResetToSelectedCommitConfirmPromptPopUpModel,
			*commitlogPopUp.GitCherryPickPopUpModel,
			*commitlogPopUp.GitEditCherryPickPopUpModel,
			*commitlogPopUp.GitCherryPickOptionSelectionPopUpModel,
			*commitlogPopUp.GitCherryPickApplyConfirmPopUpModel,
			*filesPopUp.GitDiscardFileLineChangeConfirmPopUpModel,
			*tagPopUp.CreateTagConfirmationPopUpModel,
			*tagPopUp.ChooseTagActionPopUpModel,
			*tagPopUp.ChooseDeleteTagOptionPopUpModel,
			*tagPopUp.ChooseRemoteForDeleteRemoteTagPopUpModel,
			*tagPopUp.ChoosePushTagOptionPopUpModel,
			*tagPopUp.ChooseFetchTagOptionPopUpModel,
			*remotePopUp.RemoveRemoteConfirmationPopUpModel,
			*remotePopUp.RemoteAsTrackingUpstreamConfirmationPopUpModel,
			*commitlogPopUp.GitRevertParentOptionSelectionPopUpModel,
			*commitlogPopUp.GitRevertConfirmationPopUpModel,
			*reflogPopUp.GitCherryPickFromRefLogApplyConfirmationPopUpModel,
			*branchPopUp.ChooseBranchOptionForMergePopUpModel,
			*interactiverebasePopUp.InteractiveRebaseOptionPopUpModel,
			*interactiverebasePopUp.InteractiveRebaseFixupSquashSelectionPopUpModel,
			*interactiverebasePopUp.InteractiveRebaseRewordSelectionPopUpModel,
			*interactiverebasePopUp.InteractiveRebaseDropSelectionPopUpModel,
			*worktreePopUp.WorktreeRemoveWorktreeConfirmationPopUpModel,
			*commitfilesPopUp.GitCheckoutCommitFileConfirmPromptPopUpModel:
			// simple closing of the pop up
			m.PopUp = nil
		}
		return m, nil
	} else {
		switch m.CurrentSelectedComponent {
		case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
			if m.IsLineEditingState.Load() {
				layout.LeaveLineEditing(m)
			} else {
				m.CurrentSelectedComponent = m.DetailPanelParentComponent
				m.DetailPanelParentComponent = ""
			}
		case constant.LogComponentPanel:
			m.CurrentSelectedComponent = constant.ComponentPanelNavigationList[m.CurrentSelectedComponentIndex]
			services.FetchDetailComponentPanelInfoService(m, true)
		case constant.CommitFilesComponentPanel:
			delete(m.PanelFilterQuery, constant.CommitFilesComponentPanel)
			m.CurrentSelectedComponent = constant.CommitLogOrRefLogComponentPanel
			m.CurrentRepoCommitFilesList = list.New(nil, commitfiles.GitCommitFileItemDelegate{}, 0, 0)
			m.ListNavigationIndexPosition.CommitFilesComponent = 0
			commitfiles.ClearCachedCommitFiles(m)
			services.FetchDetailComponentPanelInfoService(m, true)
			return m, nil
		}
	}
	return m, nil
}
