package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/reflog"
	"github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/constant"
	commitLogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	reflogPopUp "github.com/gohyuhan/gitti/tui/popup/reflog"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Ctrl+p key interaction.
//	Responsibility: Contextual "cherry-pick mode" management.
//	- Active Cherry-pick Popup: Switches between simple cherry-pick view and apply-confirm view.
//	- Log Panel / Branch Panel: Triggers opening the initial cherry-pick interface or option
//	  selection menu if commits are already queued.
//
// ------------------------------------
func handleNonTypingCtrlpKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp != nil {
		switch m.PopUp.(type) {
		case *commitLogPopUp.GitEditCherryPickPopUpModel, *commitLogPopUp.GitCherryPickApplyConfirmPopUpModel:
			commitLogPopUp.InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
		}
	} else {
		if (m.CurrentSelectedComponent == constant.CommitLogOrRefLogComponentPanel || m.DetailPanelParentComponent == constant.CommitLogOrRefLogComponentPanel) &&
			len(m.CurrentRepoCommitLogInfoList.Items()) > 0 && m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_COMMITLOG {
			if len(m.CherryPickedCommitInfo.CherryPickedCommitMap) < 1 {
				commitLogPopUp.InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
			} else {
				commitLogPopUp.InitGitCherryPickOptionSelectionPopUpModel(m)
			}
		} else if (m.CurrentSelectedComponent == constant.CommitLogOrRefLogComponentPanel || m.DetailPanelParentComponent == constant.CommitLogOrRefLogComponentPanel) &&
			len(m.CurrentRepoRefLogInfoList.Items()) > 0 && m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_REFLOG {
			selectedReflog := m.CurrentRepoRefLogInfoList.SelectedItem()
			if selectedReflog != nil {
				parsedSelectedReflog := selectedReflog.(reflog.GitRefLogItem)
				reflogPopUp.InitGitCherryPickFromRefLogApplyConfirmationPopUpModel(m, parsedSelectedReflog.Hash, parsedSelectedReflog.Head, parsedSelectedReflog.Action, parsedSelectedReflog.ActionInfo)
			}
		} else if (m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel || m.DetailPanelParentComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel) &&
			len(m.CurrentRepoTagInfoList.Items()) > 0 && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_TAG {
			selectedTag := m.CurrentRepoTagInfoList.SelectedItem()
			if selectedTag == nil {
				return m, nil
			}
			if !m.GitOperations.GitRemote.CheckRemoteExist(false) {
				// if no remote found, we add one
				showAddRemotePromptPopUp(m)
			} else {
				remotes := m.GitOperations.GitRemote.PushRemote()
				if len(remotes) == 1 {
					// only one remote found so, we will default to that remote
					tagPopUp.InitChoosePushTagOptionPopUpModel(m, remotes[0].Name, selectedTag.(tag.GitTagItem).TagName)
				} else if len(remotes) > 1 {
					// if remote is more than 1 let user choose which remote
					remotePopUp.InitChooseRemotePopUpModel(m, remotes, constant.TAGPUSHACTION)
				}
			}
		} else if (m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel || m.DetailPanelParentComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel) &&
			len(m.CurrentRepoWorktreeInfoList.Items()) > 0 && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_WORKTREE {
			services.PruneWorktreesService(m)
		}
	}
	return m, nil
}
