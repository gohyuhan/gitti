package worktree

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *WorktreeRemoveWorktreeConfirmationPopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm}
}

func (popUp *WorktreeRemoveWorktreeConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	m.PopUp = nil
	services.RemoveWorktreeService(m, popUp.WorktreePath)
	return nil
}

func (popUp *WorktreeAddNewWorktreePopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm}
}

func (popUp *WorktreeAddNewWorktreePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	// we directly close the pop up and trigger the new worktree creation operation
	newWorktreeName := popUp.WorktreeNameTextInput.Value()
	checkoutWorktreeBranchName := popUp.WorktreeBranchNameTextInput.Value()
	if utf8.RuneCountInString(newWorktreeName) > 0 {
		return services.AddNewWorktreeService(m, newWorktreeName, checkoutWorktreeBranchName)
	}
	return nil
}

func (popUp *WorktreeLockReasonInputPopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm}
}

func (popUp *WorktreeLockReasonInputPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	lockReason := popUp.WorktreeLockReasonTextInput.Value()
	services.LockWorktreeService(m, popUp.WorktreePath, lockReason)
	m.PopUp = nil
	return nil
}
