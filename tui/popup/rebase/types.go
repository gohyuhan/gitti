package rebase

import (
	"charm.land/bubbles/v2/textinput"
)

// ------------------------------------
//
//	GitRebaseBranchInputPopUpModel holds a focused text input for the branch name
//	to rebase onto, and the optional remote name (empty for local branches).
//
// ------------------------------------
type GitRebaseBranchInputPopUpModel struct {
	BranchNameInput textinput.Model
	Remote          string
}
