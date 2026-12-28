package layout

import (
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	branchComponent "github.com/gohyuhan/gitti/tui/component/branch"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	worktreeComponent "github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the hints for what the user can do now, the most useful first
//
// ------------------------------------
func currentHints(m *types.GittiModel) []keymap.Hint {
	text := i18n.LANGUAGEMAPPING
	switch {
	case m.IsPanelFiltering.Load():
		return []keymap.Hint{keymap.KeepQuery.As(text.HintKeepFilter), keymap.CancelQuery.As(text.HintClearFilter)}
	case textview.IsTypingSearch(m):
		return hintsOf(keymap.KeepQuery, keymap.CancelQuery)
	}

	var hints []keymap.Hint
	if focused, _ := textview.Focused(m); focused != nil && focused == m.Search.Text && textview.HasSearch(m) {
		hints = append(hints, keymap.SwitchMatch, keymap.EndSearch.Hint())
	}
	if m.PopUp == nil && m.IsZoomed {
		hints = append(hints, keymap.Zoom.Hint())
	}
	if m.PopUp == nil && m.CurrentGitRepoStatus != "" && !m.IsLineEditingState.Load() {
		hints = append(hints, hintsOf(keymap.ContinueOperation, keymap.AbortOperation)...)
		if git.CanSkipGitState(m.CurrentGitRepoStatus) {
			hints = append(hints, keymap.SkipOperation.Hint())
		}
	}
	switch {
	case mode.IsMarking(m):
		return append(hints, keymap.UpDown.As(text.HintMarkMoreLines), keymap.CopyMarked.Hint(), keymap.EndMarking.Hint())
	case m.PopUp != nil:
		return append(hints, m.PopUp.Hints()...)
	}
	return append(hints, panelHints(m)...)
}

func hintsOf(actions ...keymap.Action) []keymap.Hint {
	hints := make([]keymap.Hint, len(actions))
	for i, action := range actions {
		hints[i] = action.Hint()
	}
	return hints
}

func panelHints(m *types.GittiModel) []keymap.Hint {
	switch m.CurrentSelectedComponent {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return branchHints(m)
		case constant.SHOW_TAG:
			if m.CurrentRepoTagInfoList.SelectedItem() == nil {
				return []keymap.Hint{keymap.SwitchList, keymap.FetchTags.Hint(), keymap.Filter.Hint(), keymap.Help.Hint()}
			}
			return withListHints(keymap.OpenTagActions, keymap.NewBranchFromTag, keymap.PushTag, keymap.DeleteTag, keymap.FetchTags)
		case constant.SHOW_REMOTE:
			if m.CurrentRepoRemoteInfoList.SelectedItem() == nil {
				return []keymap.Hint{keymap.AddRemote.Hint(), keymap.SwitchList, keymap.Filter.Hint(), keymap.Help.Hint()}
			}
			return withListHints(keymap.TrackRemote, keymap.AddRemote, keymap.EditRemote, keymap.RemoveRemote)
		case constant.SHOW_WORKTREE:
			if worktree, ok := m.CurrentRepoWorktreeInfoList.SelectedItem().(worktreeComponent.GitWorktreeItem); ok {
				return worktreeHints(worktree)
			}
		}
	case constant.ModifiedFilesComponentPanel:
		return fileHints(m)
	case constant.CommitLogOrRefLogComponentPanel:
		return commitHints(m)
	case constant.CommitFilesComponentPanel:
		if len(m.CurrentRepoCommitFilesList.Items()) == 0 {
			return hintsOf(keymap.LeaveCommitFiles, keymap.Filter, keymap.Help)
		}
		return append(hintsOf(keymap.OpenCommitFile, keymap.CheckoutCommitFile, keymap.DiscardCommitFile, keymap.LeaveCommitFiles, keymap.Filter, keymap.Copy),
			keymap.UpDown, keymap.Help.Hint())
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		return detailHints(m)
	case constant.StashComponentPanel:
		if len(m.CurrentRepoStashInfoList.Items()) == 0 {
			return hintsOf(keymap.Filter, keymap.Help)
		}
		return append(hintsOf(keymap.ApplyStash, keymap.PopStash, keymap.DropStash, keymap.OpenStash, keymap.Filter, keymap.Copy),
			keymap.UpDown, keymap.Help.Hint())
	case constant.LogComponentPanel:
		return hintsOf(keymap.OpenLog, keymap.ExportLog, keymap.StartSearch, keymap.Help)
	}
	return hintsOf(keymap.Commit, keymap.Push, keymap.Pull, keymap.Help) // they hold everywhere
}

// ------------------------------------
//
//	Return the hints of actions, and of what works in every list that shares its panel with others
//
// ------------------------------------
func withListHints(actions ...keymap.Action) []keymap.Hint {
	return append(hintsOf(actions...), keymap.SwitchList, keymap.Filter.Hint(), keymap.Copy.Hint(), keymap.Help.Hint())
}

func branchHints(m *types.GittiModel) []keymap.Hint {
	branch, ok := m.CurrentRepoBranchesInfoList.SelectedItem().(branchComponent.GitBranchItem)
	switch {
	case !ok:
		return []keymap.Hint{keymap.SwitchList, keymap.Filter.Hint(), keymap.Help.Hint()}
	case branch.IsDetached: // without a name that can be copied
		return append(hintsOf(keymap.NewBranch, keymap.MergeBranches, keymap.RebaseBranch), keymap.SwitchList, keymap.Filter.Hint(), keymap.Help.Hint())
	case branch.IsCheckedOut:
		return withListHints(keymap.NewBranch, keymap.MergeBranches, keymap.RebaseBranch, keymap.RenameBranch)
	}
	return withListHints(keymap.SwitchBranch, keymap.NewBranch, keymap.MergeBranches, keymap.DeleteBranch, keymap.RenameBranch)
}

// ------------------------------------
//
//	Return the hints of a worktree. The main one cannot be removed or locked, gitti runs in the
//	current one, so it cannot be removed, and a prunable one has no folder to switch to.
//
// ------------------------------------
func worktreeHints(worktree worktreeComponent.GitWorktreeItem) []keymap.Hint {
	switch {
	case worktree.IsMain && worktree.IsInCurrentWorktree:
		return withListHints(keymap.AddWorktree, keymap.PruneWorktrees)
	case worktree.IsMain:
		return withListHints(keymap.SwitchWorktree, keymap.AddWorktree, keymap.PruneWorktrees)
	case worktree.IsInCurrentWorktree:
		return withListHints(keymap.AddWorktree, keymap.LockWorktree, keymap.PruneWorktrees)
	case worktree.IsPrunable:
		return withListHints(keymap.RemoveWorktree, keymap.AddWorktree, keymap.LockWorktree, keymap.PruneWorktrees)
	}
	return withListHints(keymap.SwitchWorktree, keymap.AddWorktree, keymap.RemoveWorktree, keymap.LockWorktree, keymap.PruneWorktrees)
}

func fileHints(m *types.GittiModel) []keymap.Hint {
	file, ok := m.CurrentRepoModifiedFilesInfoList.SelectedItem().(filesComponent.GitModifiedFilesItem)
	switch {
	case !ok:
		return hintsOf(keymap.Push, keymap.Pull, keymap.Filter, keymap.Help)
	case file.HasConflict:
		return hintsOf(keymap.ResolveConflict, keymap.StageFile, keymap.OpenFile, keymap.EditFile, keymap.Filter, keymap.Copy, keymap.Help)
	}
	stage := keymap.StageFile.Hint()
	isUntracked := file.IndexState == "?" && file.WorkTree == "?"
	if isFullyStaged := file.IndexState != " " && file.WorkTree == " "; isFullyStaged {
		stage = keymap.StageFile.As(i18n.LANGUAGEMAPPING.HintUnstageFile)
	}
	hints := append([]keymap.Hint{stage}, hintsOf(keymap.Commit, keymap.OpenFile, keymap.DiscardFile, keymap.StashFile, keymap.StashAll)...)
	if isUntracked {
		hints = append(hints, keymap.IgnoreFile.Hint())
	}
	return append(hints, hintsOf(keymap.EditFile, keymap.Filter, keymap.Copy, keymap.Help)...)
}

func commitHints(m *types.GittiModel) []keymap.Hint {
	commits, actions := &m.CurrentRepoCommitLogInfoList, []keymap.Action{
		keymap.OpenCommitFiles, keymap.InteractiveRebase, keymap.ResetToCommit, keymap.ResetLatestCommit, keymap.RevertCommit,
		keymap.CherryPick, keymap.CreateTag,
	}
	if m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_REFLOG {
		commits, actions = &m.CurrentRepoRefLogInfoList, []keymap.Action{
			keymap.OpenReflogEntry, keymap.NewBranchFromReflog, keymap.ResetToReflogEntry, keymap.CherryPickReflogEntry, keymap.InteractiveRebase,
		}
	}
	if len(commits.Items()) == 0 {
		return []keymap.Hint{keymap.SwitchList, keymap.Filter.Hint(), keymap.Help.Hint()}
	}
	return append(hintsOf(actions...), keymap.SwitchList, keymap.Filter.Hint(), keymap.Copy.Hint(), keymap.UpDown, keymap.Help.Hint())
}

func detailHints(m *types.GittiModel) []keymap.Hint {
	if m.IsLineEditingState.Load() {
		return append(hintsOf(keymap.StageLine, keymap.DiscardLine, keymap.LeaveLineEditing),
			keymap.UpDown.As(i18n.LANGUAGEMAPPING.HintMoveLine), keymap.LeftRight, keymap.StartSearch.Hint(), keymap.Help.Hint())
	}
	var hints []keymap.Hint
	if m.DetailPanelParentComponent == constant.ModifiedFilesComponentPanel {
		hints = append(hints, keymap.EditLines.Hint())
	}
	return append(hints, keymap.LeaveDetails.Hint(), keymap.UpDown, keymap.LeftRight, keymap.StartSearch.Hint(), keymap.Help.Hint())
}
