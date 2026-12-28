package branch

import (
	"fmt"
	"strings"
	"unicode/utf8"

	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *ChooseNewBranchTypeOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseNewBranchTypeOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedOption := popUp.NewBranchTypeOptionList.SelectedItem()
	if selectedOption == nil {
		return nil
	}
	newBranchType := selectedOption.(GitNewBranchTypeOptionItem).NewBranchType
	switch newBranchType {
	case git.NEWBRANCHBASEDONREMOTEUSERINPUT:
		return remotePopUp.WithRemote(m, m.GitOperations.GitRemote.FetchRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
			InitCreateBranchBasedOnRemotePopUpModel(m, remoteName)
			return nil
		})
	case git.NEWBRANCHBASEDONREMOTEUSERSELECT:
		InitChooseRemoteBranchOptionPopUpModel(m)
	default:
		InitCreateNewBranchPopUpModel(m, newBranchType, "")
	}
	return nil
}

func (popUp *ChooseSwitchBranchTypePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseSwitchBranchTypePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedSwitchItem := popUp.SwitchTypeOptionList.SelectedItem()
	if selectedSwitchItem == nil {
		return nil
	}
	selectedOption := selectedSwitchItem.(GitSwitchBranchTypeOptionItem)
	return services.GitSwitchBranchService(m, popUp.BranchName, selectedOption.SwitchBranchType, popUp.IsTag)
}

func (popUp *GitDeleteBranchConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitDeleteBranchConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if !popUp.IsCounted {
		return nil
	}
	return services.GitDeleteBranchService(m, popUp.BranchName)
}

func (popUp *ChooseBranchOptionForMergePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.PickBranch: popUp.pick, keymap.NextBranchList: popUp.next, keymap.PreviousBranchList: popUp.previous}
}

func (popUp *ChooseBranchOptionForMergePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	var branchesNames []string
	for _, branch := range popUp.SelectedBranchList.Items() {
		branchesNames = append(branchesNames, branch.(GitMergeBranchOptionItem).BranchName)
	}
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitBranch.GitMergeWithSigning(branchesNames)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_MERGE_WITH_SIGNING_OPS)
	}
	return services.GitMergeService(m, branchesNames)
}

func (popUp *ChooseBranchOptionForMergePopUpModel) pick(m *types.GittiModel) tea.Cmd {
	UpdateChooseBranchOptionForMergePopUpModel(m)
	return nil
}

func (popUp *ChooseBranchOptionForMergePopUpModel) next(m *types.GittiModel) tea.Cmd {
	if popUp.BranchOptionSectionSelected.Load() {
		popUp.BranchOptionSectionSelected.Store(false)
		popUp.SelectedBranchSectionSelected.Store(true)
	}
	return nil
}

func (popUp *ChooseBranchOptionForMergePopUpModel) previous(m *types.GittiModel) tea.Cmd {
	if popUp.SelectedBranchSectionSelected.Load() {
		popUp.BranchOptionSectionSelected.Store(true)
		popUp.SelectedBranchSectionSelected.Store(false)
	}
	return nil
}

func (popUp *CreateNewBranchPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *CreateNewBranchPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	// we direclty close the pop up and trigger the branch creation operation
	validBranchName, _ := api.IsBranchNameValid(popUp.NewBranchNameInput.Value())
	if len(validBranchName) > 0 {
		var renameBranchCmd tea.Cmd
		switch popUp.CreateType {
		case git.NEWBRANCH:
			services.GitCreateNewBranchService(m, validBranchName)
		case git.NEWBRANCHANDSWITCH:
			services.GitCreateNewBranchAndSwitchService(m, validBranchName)
		case git.NEWBRANCHBASEDONCOMMITHASH:
			services.GitCreateNewBranchBasedOnCommitHashService(m, validBranchName, popUp.CommitHash)
		case git.NEWBRANCHBASEDONTAG:
			services.GitCreateNewBranchBasedOnTagAndSwitchService(m, validBranchName, popUp.BasedOnTagName)
		case git.RENAMEBRANCH:
			// recheck: a merge, rebase, am, cherry-pick, revert or notes merge may have started while the popup was open
			if m.CurrentGitRepoStatus != "" {
				services.Warn(m, logging.RENAME_LOCAL_BRANCH_OPS, fmt.Sprintf("Cannot rename branch while %s is in progress", m.CurrentGitRepoStatus))
				break
			}
			// same name: just close the popup
			if validBranchName == popUp.OldBranchName {
				break
			}
			// record the rename before git runs, so a branch refresh that lands before the result can
			// already follow it; run git in the background (a slow git hook must not freeze the UI)
			oldBranchName := popUp.OldBranchName
			newBranchName := validBranchName
			gitBranch := m.GitOperations.GitBranch // read the model here, never from the background command
			m.PendingBranchRename = types.RenamedBranchInfo{OldBranchName: oldBranchName, NewBranchName: newBranchName}
			renamePopUp := m.PopUp
			renameBranchCmd = func() tea.Msg {
				isRenamed, err := gitBranch.GitRenameBranch(oldBranchName, newBranchName)
				return types.BranchRenameFinishedMsg{OldBranchName: oldBranchName, NewBranchName: newBranchName, IsRenamed: isRenamed, Err: err, PopUp: renamePopUp}
			}
		}
		m.PopUp = nil
		return renameBranchCmd
	}
	return nil
}

func (popUp *CreateBranchBasedOnRemotePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *CreateBranchBasedOnRemotePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	// we direclty close the pop up and trigger the branch creation operation
	validBranchName, _ := api.IsBranchNameValid(popUp.RemoteBranchNameInput.Value())
	remoteOrigin := popUp.RemoteOrigin
	if utf8.RuneCountInString(validBranchName) > 0 {
		return services.CreateNewBranchBasedOnRemoteService(m, remoteOrigin, validBranchName)
	}
	return nil
}

func (popUp *ChooseRemoteBranchOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.Close: popUp.close}
}

func (popUp *ChooseRemoteBranchOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedRemoteBranch := popUp.RemoteBranchOptionList.SelectedItem()
	if selectedRemoteBranch != nil {
		branchName := selectedRemoteBranch.(RemoteBranchItem).BranchName
		if remote, branch, isRemoteBranch := strings.Cut(branchName, "/"); isRemoteBranch {
			return services.CreateNewBranchBasedOnRemoteService(m, remote, branch)
		}
	}
	return nil
}

// ------------------------------------
//
//	Clear the filter, or close the popup when there is none
//
// ------------------------------------
func (popUp *ChooseRemoteBranchOptionPopUpModel) close(m *types.GittiModel) tea.Cmd {
	if popUp.FilteringInput.Value() != "" {
		popUp.FilteringInput.SetValue("")
		popUp.RemoteBranchOptionList.SetFilterText("")
	} else {
		m.PopUp = nil
	}
	return nil
}

func (popUp *ChooseRemoteBranchOptionPopUpModel) ApplyFilter() {
	popUp.RemoteBranchOptionList.SetFilterText(popUp.FilteringInput.Value())
}
