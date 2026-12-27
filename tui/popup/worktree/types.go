package worktree

import (
	"charm.land/bubbles/v2/textinput"
)

// ------------------------------------
//
//	Holds the input state for the add-new-worktree pop-up
//
// ------------------------------------
type WorktreeAddNewWorktreePopUpModel struct {
	WorktreeNameTextInput       textinput.Model // input index 1
	WorktreeBranchNameTextInput textinput.Model // input index 2
	TotalInputCount             int             // to tell us how many input were there
	CurrentActiveInputIndex     int             // to tell us which input should be shown as highlighted/focus and be updated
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
