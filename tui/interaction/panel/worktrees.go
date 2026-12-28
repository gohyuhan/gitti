package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/keymap"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var worktreeActions = types.Actions{
	keymap.SwitchWorktree: switchWorktree,
	keymap.AddWorktree:    addWorktree,
	keymap.LockWorktree:   lockOrUnlockWorktree,
	keymap.RemoveWorktree: removeWorktree,
	keymap.PruneWorktrees: pruneWorktrees,
}

func switchWorktree(m *types.GittiModel) tea.Cmd {
	item, ok := selected[worktree.GitWorktreeItem](&m.CurrentRepoWorktreeInfoList)
	// a prunable worktree has no folder any more
	if ok && !item.IsInCurrentWorktree && !item.IsPrunable {
		services.SwitchWorktreeService(m, item.WorktreePath)
	}
	return nil
}

func addWorktree(m *types.GittiModel) tea.Cmd {
	worktreePopUp.InitWorktreeAddNewWorktreePopUpModel(m)
	return nil
}

func lockOrUnlockWorktree(m *types.GittiModel) tea.Cmd {
	item, ok := selected[worktree.GitWorktreeItem](&m.CurrentRepoWorktreeInfoList)
	if !ok || item.IsMain { // git does not lock the main worktree
		return nil
	}
	if item.IsLocked {
		services.UnlockWorktreeService(m, item.WorktreePath)
	} else {
		worktreePopUp.InitWorktreeLockReasonInputPopUpModel(m, item.WorktreePath)
	}
	return nil
}

func removeWorktree(m *types.GittiModel) tea.Cmd {
	item, ok := selected[worktree.GitWorktreeItem](&m.CurrentRepoWorktreeInfoList)
	// the main worktree cannot be removed, and removing the worktree gitti runs in would delete
	// its own working directory
	if ok && !item.IsMain && !item.IsInCurrentWorktree {
		worktreePopUp.InitWorktreeRemoveWorktreeConfirmationPopUpModel(m, item.WorktreePath)
	}
	return nil
}

func pruneWorktrees(m *types.GittiModel) tea.Cmd {
	if len(m.CurrentRepoWorktreeInfoList.Items()) > 0 {
		services.PruneWorktreesService(m)
	}
	return nil
}
