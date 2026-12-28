package panel

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/component/reflog"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	commitLogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	reflogPopUp "github.com/gohyuhan/gitti/tui/popup/reflog"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var commitActions = types.Actions{
	keymap.OpenCommitFiles:   showCommitFiles,
	keymap.OpenCommit:        openDetail(constant.CommitLogOrRefLogComponentPanel, func(m *types.GittiModel) *list.Model { return &m.CurrentRepoCommitLogInfoList }),
	keymap.InteractiveRebase: openInteractiveRebase,
	keymap.ResetToCommit:     resetToCommit,
	keymap.ResetLatestCommit: resetLatestCommit,
	keymap.CreateTag:         createTag,
	keymap.RevertCommit:      revertCommit,
	keymap.CherryPick:        cherryPickCommits,
}

var reflogActions = types.Actions{
	keymap.OpenReflogEntry:       openDetail(constant.CommitLogOrRefLogComponentPanel, func(m *types.GittiModel) *list.Model { return &m.CurrentRepoRefLogInfoList }),
	keymap.InteractiveRebase:     openInteractiveRebase,
	keymap.NewBranchFromReflog:   newBranchFromReflog,
	keymap.ResetToReflogEntry:    resetToReflogEntry,
	keymap.CherryPickReflogEntry: cherryPickReflogEntry,
}

func showCommitFiles(m *types.GittiModel) tea.Cmd {
	if commit, ok := selected[commitlog.GitCommitLogItem](&m.CurrentRepoCommitLogInfoList); ok {
		m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
		services.ShowCommitFilesService(m, commit.Hash)
	}
	return nil
}

func openInteractiveRebase(m *types.GittiModel) tea.Cmd {
	if len(m.CurrentRepoCommitLogInfoList.Items()) > 0 {
		interactiverebasePopUp.InitInteractiveRebaseOptionPopUpModel(m)
	}
	return nil
}

func resetToCommit(m *types.GittiModel) tea.Cmd {
	if commit, ok := selected[commitlog.GitCommitLogItem](&m.CurrentRepoCommitLogInfoList); ok {
		commitPopUp.InitGitResetToSelectedCommitTypeOptionPopUpModel(m, commit.Hash, commit.Message, commit.Author)
	}
	return nil
}

func resetLatestCommit(m *types.GittiModel) tea.Cmd {
	if len(m.CurrentRepoCommitLogInfoList.Items()) > 1 {
		commitPopUp.InitGitResetLatestCommitTypeOptionPopUpModel(m)
	}
	return nil
}

func createTag(m *types.GittiModel) tea.Cmd {
	if commit, ok := selected[commitlog.GitCommitLogItem](&m.CurrentRepoCommitLogInfoList); ok {
		tagPopUp.InitCreateTagPopUpModel(m, commit.Hash, commit.Message)
	}
	return nil
}

// ------------------------------------
//
//	Ask before the selected commit is reverted. A merge commit asks first which parent stays.
//
// ------------------------------------
func revertCommit(m *types.GittiModel) tea.Cmd {
	commit, ok := selected[commitlog.GitCommitLogItem](&m.CurrentRepoCommitLogInfoList)
	if !ok {
		return nil
	}
	var parents []git.CommitHashParentInfo
	if len(commit.Parents) > 1 {
		parents = services.GetCommitHashParentInfoService(m, commit.Hash)
	}
	if len(parents) > 1 {
		commitLogPopUp.InitGitRevertParentOptionSelectionPopUpModel(m, commit.Hash, parents)
	} else {
		commitLogPopUp.InitGitRevertConfirmationPopUpModel(m, commit.Hash, 0)
	}
	return nil
}

func cherryPickCommits(m *types.GittiModel) tea.Cmd {
	if len(m.CurrentRepoCommitLogInfoList.Items()) == 0 {
		return nil
	}
	if len(m.CherryPickedCommitInfo.CherryPickedCommitMap) == 0 {
		commitLogPopUp.InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
	} else {
		commitLogPopUp.InitGitCherryPickOptionSelectionPopUpModel(m)
	}
	return nil
}

func newBranchFromReflog(m *types.GittiModel) tea.Cmd {
	if entry, ok := selected[reflog.GitRefLogItem](&m.CurrentRepoRefLogInfoList); ok {
		branchPopUp.InitCreateNewBranchPopUpModel(m, git.NEWBRANCHBASEDONCOMMITHASH, entry.Hash)
	}
	return nil
}

func resetToReflogEntry(m *types.GittiModel) tea.Cmd {
	if entry, ok := selected[reflog.GitRefLogItem](&m.CurrentRepoRefLogInfoList); ok {
		commitPopUp.InitGitResetToSelectedCommitTypeOptionPopUpModel(m, entry.Hash, "", "")
	}
	return nil
}

func cherryPickReflogEntry(m *types.GittiModel) tea.Cmd {
	if entry, ok := selected[reflog.GitRefLogItem](&m.CurrentRepoRefLogInfoList); ok {
		reflogPopUp.InitGitCherryPickFromRefLogApplyConfirmationPopUpModel(m, entry.Hash, entry.Head, entry.Action, entry.ActionInfo)
	}
	return nil
}
