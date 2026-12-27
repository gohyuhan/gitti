package worktree

import (
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Holds the input state for the add-new-worktree pop-up
//
// ------------------------------------
type WorktreeAddNewWorktreePopUpModel struct {
	WorktreeNameTextInput       textinput.Model // input index 1
	WorktreeBranchNameTextInput textinput.Model // input index 2
}

// ------------------------------------
//
//	Holds the input state for the lock-reason pop-up of a worktree
//
// ------------------------------------
type WorktreeLockReasonInputPopUpModel struct {
	WorktreePath                string          // path of the worktree to be locked
	WorktreeLockReasonTextInput textinput.Model // input for the lock reason
}

// ------------------------------------
//
//	Holds the state for the remove-worktree confirmation pop-up
//
// ------------------------------------
type WorktreeRemoveWorktreeConfirmationPopUpModel struct {
	WorktreePath string // path of the worktree to be removed
}

// Inputs returns the inputs in the order of the tab key
func (popUp *WorktreeAddNewWorktreePopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.WorktreeNameTextInput, &popUp.WorktreeBranchNameTextInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *WorktreeLockReasonInputPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.WorktreeLockReasonTextInput}
}
