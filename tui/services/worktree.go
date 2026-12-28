package services

import (
	"context"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/initialize"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Add a worktree
//
// ------------------------------------
func AddNewWorktreeService(m *types.GittiModel, newWorktreeName string, worktreeBranchName string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationCreate,
		Title:     i18n.LANGUAGEMAPPING.NewWorktreeTitle,
		Waiting:   i18n.LANGUAGEMAPPING.AddingNewWorktree,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		return m.GitOperations.GitWorktree.AddNewWorktree(ctx, newWorktreeName, worktreeBranchName)
	})
}

// ------------------------------------
//
//	Prune stale worktree administrative files in the background
//
// ------------------------------------
func PruneWorktreesService(m *types.GittiModel) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitWorktree.PruneWorktrees()
	})
}

// ------------------------------------
//
//	Remove the worktree at worktreePath in the background
//
// ------------------------------------
func RemoveWorktreeService(m *types.GittiModel, worktreePath string) {
	runAnimatedGitOperation(m, settings.AnimationDelete, func() error {
		return m.GitOperations.GitWorktree.RemoveWorktree(worktreePath)
	})
}

// ------------------------------------
//
//	Lock the worktree at worktreePath in the background, with an optional lock reason
//
// ------------------------------------
func LockWorktreeService(m *types.GittiModel, worktreePath string, lockReason string) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitWorktree.LockWorktree(worktreePath, lockReason)
	})
}

// ------------------------------------
//
//	Unlock the worktree at worktreePath in the background
//
// ------------------------------------
func UnlockWorktreeService(m *types.GittiModel, worktreePath string) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitWorktree.UnlockWorktree(worktreePath)
	})
}

// ------------------------------------
//
//	Read the paths and settings of another worktree in the background, for FinishWorktreeSwitch
//
// ------------------------------------
func SwitchWorktreeService(m *types.GittiModel, worktreePath string) {
	m.WorktreeSwitchSequence++
	read := types.WorktreeReadEventDataStructure{Sequence: m.WorktreeSwitchSequence}
	go func() {
		read.Paths, read.Err = api.GetGitPathInfo(worktreePath)
		if read.Err == nil {
			read.CommitRequireSigning, read.TagRequireSigning, read.PushRequireSigning = api.CheckSigningRequiredOperation(read.Paths.TopLevelRepoPath)
		}
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{Event: constant.WORKTREE_READ_EVENT, Data: read}
	}()
}

// ------------------------------------
//
//	Let the running session work in the worktree that was read. Git runs in the current folder, so
//	the current folder, the command executor, the git operations, the state of the model and the
//	daemon all move to it, and everything is fetched again. After a failure nothing changes, and
//	neither when the user has chosen another worktree in the meantime.
//
// ------------------------------------
func FinishWorktreeSwitch(m *types.GittiModel, read types.WorktreeReadEventDataStructure) {
	if read.Sequence != m.WorktreeSwitchSequence {
		return
	}
	err := read.Err
	if err == nil {
		err = os.Chdir(read.Paths.TopLevelRepoPath)
	}
	if err != nil {
		Warn(m, logging.SWITCH_WORKTREE_OPS, "fail to switch to the worktree: "+err.Error())
		return
	}
	executor.GittiCmdExecutor.UpdateRepoPath(read.Paths.TopLevelRepoPath)

	gitOperations := api.InitGitOperations(read.Paths.AbsoluteGitRepoPath, read.Paths.AbsoluteWorktreePath, m.GitUpdateChannel, m.GittiLogger)
	initialize.ReinitGittiModel(m, read.Paths.TopLevelRepoPath, read.Paths.RepoName, gitOperations)
	m.GitCommitRequireSigning = read.CommitRequireSigning
	m.GitTagRequireSigning = read.TagRequireSigning
	m.GitPushRequireSigning = read.PushRequireSigning

	if api.GITDAEMON != nil {
		api.GITDAEMON.UpdateGitOperations(gitOperations)
		api.GITDAEMON.TriggerFullInfoFetch()
	}
	FetchDetailComponentPanelInfoService(m, true)
}
