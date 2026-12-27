package services

import (
	"context"
	"fmt"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Switch to a branch or a tag
//
// ------------------------------------
func GitSwitchBranchService(m *types.GittiModel, branchName string, switchType string, isTag bool) tea.Cmd {
	switchBranch, waiting := m.GitOperations.GitBranch.GitSwitchBranch, i18n.LANGUAGEMAPPING.SwitchBranchPopUpSwitchProcessing
	if switchType == git.SWITCHBRANCHWITHCHANGES {
		switchBranch, waiting = m.GitOperations.GitBranch.GitSwitchBranchWithChanges, i18n.LANGUAGEMAPPING.SwitchBranchPopUpSwitchWithChangesProcessing
	}
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationSwitchBranch,
		Title:     fmt.Sprintf(i18n.LANGUAGEMAPPING.SwitchBranchSwitchingToPopUpTitle, branchName),
		Waiting:   waiting,
	}, func(context.Context) ([]string, bool) { return switchBranch(branchName, isTag) })
}

// ------------------------------------
//
//	For create new branch
//
// ------------------------------------
func GitCreateNewBranchService(m *types.GittiModel, validBranchName string) {
	runAnimatedGitOperation(m, settings.AnimationCreate, func() error {
		if utf8.RuneCountInString(validBranchName) < 1 {
			return nil
		}
		return m.GitOperations.GitBranch.GitCreateNewBranch(validBranchName)
	})
}

// ------------------------------------
//
//	For create new branch and switch
//
// ------------------------------------
func GitCreateNewBranchAndSwitchService(m *types.GittiModel, validBranchName string) {
	runAnimatedGitOperation(m, settings.AnimationCreate, func() error {
		return m.GitOperations.GitBranch.GitCreateNewBranchAndSwitch(validBranchName)
	})
}

// ------------------------------------
//
//	Delete a local branch
//
// ------------------------------------
func GitDeleteBranchService(m *types.GittiModel, branchName string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationDelete,
		Title:     i18n.LANGUAGEMAPPING.GitDeleteBranchTitle,
		Waiting:   i18n.LANGUAGEMAPPING.DeletingBranch,
	}, func(context.Context) ([]string, bool) { return m.GitOperations.GitBranch.DeleteLocalBranch(branchName) })
}

// ------------------------------------
//
//	Create a local branch that follows a branch of a remote
//
// ------------------------------------
func CreateNewBranchBasedOnRemoteService(m *types.GittiModel, remoteName string, branchName string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationCreate,
		Title:     i18n.LANGUAGEMAPPING.CreatingNewBranchBasedOnRemoteTitle,
		Waiting:   i18n.LANGUAGEMAPPING.CreatingNewBranchBasedOnRemoteProcessing,
	}, func(context.Context) ([]string, bool) {
		return m.GitOperations.GitBranch.GitCreateNewBranchBasedOnRemote(remoteName, branchName)
	})
}

// ------------------------------------
//
//	For create new branch based on commit hash (trigger from reflog component panel)
//
// ------------------------------------
func GitCreateNewBranchBasedOnCommitHashService(m *types.GittiModel, validBranchName string, commitHash string) {
	runAnimatedGitOperation(m, settings.AnimationCreate, func() error {
		if utf8.RuneCountInString(validBranchName) < 1 || utf8.RuneCountInString(commitHash) < 1 {
			return nil
		}
		return m.GitOperations.GitBranch.GitCreateNewBranchBasedOnCommitHash(validBranchName, commitHash)
	})
}

// ------------------------------------
//
//	For create new branch based on tag and switch
//
// ------------------------------------
func GitCreateNewBranchBasedOnTagAndSwitchService(m *types.GittiModel, validBranchName string, tagName string) {
	runAnimatedGitOperation(m, settings.AnimationCreate, func() error {
		if utf8.RuneCountInString(validBranchName) < 1 || utf8.RuneCountInString(tagName) < 1 {
			return nil
		}
		return m.GitOperations.GitBranch.GitCreateNewBranchBasedOnTagAndSwitch(validBranchName, tagName)
	})
}

// ------------------------------------
//
//	Merge branches into the current branch
//
// ------------------------------------
func GitMergeService(m *types.GittiModel, branchesName []string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationMerge,
		Title:     i18n.LANGUAGEMAPPING.GitMergeOutputTitle,
		Waiting:   i18n.LANGUAGEMAPPING.BranchMerging,
		Height:    16,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		return m.GitOperations.GitBranch.GitMerge(ctx, branchesName)
	})
}

// ------------------------------------
//
//	Count the commits that are lost with the branch in the background, for the delete confirmation
//
// ------------------------------------
func CountCommitsOnlyOnBranchService(m *types.GittiModel, popUp types.PopUp, branchName string) {
	gitBranch := m.GitOperations.GitBranch
	go func() {
		count, err := gitBranch.CountCommitsOnlyOnBranch(branchName)
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.COMMITS_ONLY_ON_BRANCH_COUNTED_EVENT,
			Data:  types.CommitsOnlyOnBranchEventDataStructure{PopUp: popUp, Count: count, Err: err},
		}
	}()
}
