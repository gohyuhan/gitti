package discard

import (
	"charm.land/bubbles/v2/list"
)

// ------------------------------------
//
//	GitDiscardTypeOptionPopUpModel holds the discard type option list and the
//	target file path for the discard type selection popup. Only shown when a
//	file has both staged and unstaged changes (index and worktree).
//
// ------------------------------------
type GitDiscardTypeOptionPopUpModel struct {
	DiscardTypeOptionList list.Model
	FileDisplayName       string // the files list label, for display only
	FilePathName          string // the exact path, for the discard operation
}

func (popUp *GitDiscardTypeOptionPopUpModel) FocusedList() *list.Model {
	return &popUp.DiscardTypeOptionList
}

// ------------------------------------
//
//	GitDiscardConfirmPromptPopUpModel holds the discard type and the target file
//	path for the discard confirmation popup, shown before the discard executes.
//
// ------------------------------------
type GitDiscardConfirmPromptPopUpModel struct {
	DiscardType     string
	FileDisplayName string // the files list label, for display only
	FilePathName    string // the exact path, for the discard operation
	OldFilePathName string // for commit rename discard
	CommitHash      string // for commit file discard
}

// ------------------------------------
//
//	GitDiscardTypeOptionItem carries the display name, info string, and the
//	discard type constant for a single discard action choice.
//
// ------------------------------------
type GitDiscardTypeOptionItem struct {
	Name        string
	Info        string
	DiscardType string
}

func (i GitDiscardTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitDiscardTypeOptionItem) OptionName() string        { return i.Name }
func (i GitDiscardTypeOptionItem) OptionDescription() string { return i.Info }
