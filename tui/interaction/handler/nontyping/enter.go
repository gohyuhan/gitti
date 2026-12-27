package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/branch"
	"github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/component/remote"
	"github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Enter key interaction.
//	Responsibility: Core confirmation and drill-down action. Depends heavily on context:
//	- Active Popup (e.g., choosing remote, selecting branch type, confirming discard): Executes the chosen workflow or triggers git commands (push, pull, reset, discard, tag operations, etc.).
//	- Interactive Rebase Option Popup: Confirms the selected operation type and navigates to the next popup (fixup/squash, reword, or drop selection).
//	- Interactive Rebase Selection Popups: Validates selection and transitions to the output popup; forks into signing or async service path.
//	- Component Panels (when no popup active): Typically drills down into a "detail view" for the selected item (e.g., viewing diffs for a file, showing commit details), or triggers context menus like switching branches.
//
// ------------------------------------
func handleNonTypingEnterKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch m.CurrentSelectedComponent {
	case constant.ModifiedFilesComponentPanel:
		if len(m.CurrentRepoModifiedFilesInfoList.Items()) > 0 {
			m.CurrentSelectedComponent = constant.DetailComponentPanel
			m.DetailPanelParentComponent = constant.ModifiedFilesComponentPanel
		}
	case constant.CommitLogOrRefLogComponentPanel:
		switch m.CurrentCommitLogOrRefLogComponentShowing {
		case constant.SHOW_COMMITLOG:
			selectedItem := m.CurrentRepoCommitLogInfoList.SelectedItem()
			if selectedItem != nil {
				commitItem, ok := selectedItem.(commitlog.GitCommitLogItem)
				if ok {
					m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
					services.ShowCommitFilesService(m, commitItem.Hash)
					return m, nil
				}
			}
		case constant.SHOW_REFLOG:
			if len(m.CurrentRepoRefLogInfoList.Items()) > 0 {
				m.CurrentSelectedComponent = constant.DetailComponentPanel
				m.DetailPanelParentComponent = constant.CommitLogOrRefLogComponentPanel
			}
		}
	case constant.CommitFilesComponentPanel:
		if len(m.CurrentRepoCommitFilesList.Items()) > 0 {
			m.CurrentSelectedComponent = constant.DetailComponentPanel
			m.DetailPanelParentComponent = constant.CommitFilesComponentPanel
		}
	case constant.StashComponentPanel:
		if len(m.CurrentRepoStashInfoList.Items()) > 0 {
			m.CurrentSelectedComponent = constant.DetailComponentPanel
			m.DetailPanelParentComponent = constant.StashComponentPanel
		}
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			selectedLocalBranchItem := m.CurrentRepoBranchesInfoList.SelectedItem()
			if selectedLocalBranchItem != nil {
				currentSelectedLocalBranch := selectedLocalBranchItem.(branch.GitBranchItem)
				// only proceed if the local branch selected is not current checkedout branch
				// we can't switch from current checkout branch to current checkout branch, do we
				if !currentSelectedLocalBranch.IsCheckedOut {
					branchPopUp.InitChooseSwitchBranchTypePopUpModel(m, currentSelectedLocalBranch.BranchName, false)
				}
			}
		case constant.SHOW_TAG:
			currentSelectedTag := m.CurrentRepoTagInfoList.SelectedItem()
			if currentSelectedTag != nil {
				selectedTag := currentSelectedTag.(tag.GitTagItem)
				tagPopUp.InitChooseTagActionPopUpModel(m, selectedTag.TagName)
			}
		case constant.SHOW_REMOTE:
			currentSelectedRemote := m.CurrentRepoRemoteInfoList.SelectedItem()
			if currentSelectedRemote != nil {
				selectedRemote := currentSelectedRemote.(remote.GitRemoteItem)
				remotePopUp.InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m, selectedRemote.Name, selectedRemote.Url)
			}
		case constant.SHOW_WORKTREE:
			currentSelectedWorktree := m.CurrentRepoWorktreeInfoList.SelectedItem()
			if currentSelectedWorktree != nil {
				selectedWorktree := currentSelectedWorktree.(worktree.GitWorktreeItem)
				// can't switch into the worktree we're already in, and a prunable
				// (stale/missing) worktree is not a valid switch target
				if selectedWorktree.IsInCurrentWorktree || selectedWorktree.IsPrunable {
					return m, nil
				}
				services.SwitchWorktreeService(m, selectedWorktree.WorktreePath)
			}

		}
	case constant.LogComponentPanel:
		m.CurrentSelectedComponent = constant.DetailComponentPanel
		m.DetailPanelParentComponent = constant.LogComponentPanel
	}
	return m, nil
}
