package panel

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/component/branch"
	"github.com/gohyuhan/gitti/tui/keymap"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/rebase"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var branchActions = types.Actions{
	keymap.SwitchBranch:  switchBranch,
	keymap.NewBranch:     newBranch,
	keymap.RenameBranch:  renameBranch,
	keymap.DeleteBranch:  deleteBranch,
	keymap.MergeBranches: mergeBranches,
	keymap.RebaseBranch:  rebaseBranch,
}

func switchBranch(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[branch.GitBranchItem](&m.CurrentRepoBranchesInfoList); ok && !item.IsCheckedOut {
		branchPopUp.InitChooseSwitchBranchTypePopUpModel(m, item.BranchName, false)
	}
	return nil
}

func newBranch(m *types.GittiModel) tea.Cmd {
	branchPopUp.InitChooseNewBranchTypePopUpModel(m)
	return nil
}

func renameBranch(m *types.GittiModel) tea.Cmd {
	item, ok := selected[branch.GitBranchItem](&m.CurrentRepoBranchesInfoList)
	if !ok {
		return nil
	}
	// renaming in the middle of a merge, rebase, am, cherry-pick, revert or notes merge could break that operation
	if m.CurrentGitRepoStatus != "" {
		services.Warn(m, logging.RENAME_LOCAL_BRANCH_OPS, fmt.Sprintf("Cannot rename branch while %s is in progress", m.CurrentGitRepoStatus))
		return nil
	}
	// a detached HEAD is not a branch, so there is nothing to rename
	if !item.IsDetached {
		branchPopUp.InitRenameBranchPopUpModel(m, item.BranchName)
	}
	return nil
}

func deleteBranch(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[branch.GitBranchItem](&m.CurrentRepoBranchesInfoList); ok && !item.IsCheckedOut {
		branchPopUp.InitGitDeleteBranchConfirmPromptPopUpModel(m, item.BranchName)
	}
	return nil
}

func mergeBranches(m *types.GittiModel) tea.Cmd {
	branchPopUp.InitChooseBranchOptionForMergePopUpModel(m)
	return nil
}

func rebaseBranch(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[branch.GitBranchItem](&m.CurrentRepoBranchesInfoList); !ok || !item.IsCheckedOut {
		return nil
	}
	_ = m.GitOperations.GitRemote.CheckRemoteExist(false)
	// the remote without a name stands for a local branch
	remotes := append([]git.GitRemoteInfo{{}}, m.GitOperations.GitRemote.FetchRemote()...)
	remotePopUp.InitChooseRemotePopUpModel(m, remotes, func(m *types.GittiModel, remoteName string) tea.Cmd {
		rebasePopUp.InitGitRebaseBranchInputPopUpModel(m, remoteName)
		return nil
	})
	return nil
}
