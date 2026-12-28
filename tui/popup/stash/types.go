package stash

import (
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	GitStashMessagePopUpModel holds a focused text input for the user to type an
//	optional stash message. FilePathName is set when stashing a single file;
//	StashType distinguishes stash-file from stash-all operations.
//
// ------------------------------------
type GitStashMessagePopUpModel struct {
	StashMessageInput textinput.Model
	FilePathName      string
	StashType         string
}

// ------------------------------------
//
//	GitStashConfirmPromptPopUpModel holds the details for the stash confirmation
//	prompt shown before a stash is applied, popped or dropped. StashOperationType
//	selects the localized confirmation message; StashMessage and StashId name the
//	stash in it.
//
// ------------------------------------
type GitStashConfirmPromptPopUpModel struct {
	StashOperationType string
	StashMessage       string
	StashId            string
}

// Inputs returns the inputs in the order of the tab key
func (popUp *GitStashMessagePopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.StashMessageInput}
}
