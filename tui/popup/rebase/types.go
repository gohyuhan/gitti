package rebase

import (
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/tui/types"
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

// Inputs returns the inputs in the order of the tab key
func (popUp *GitRebaseBranchInputPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.BranchNameInput}
}
