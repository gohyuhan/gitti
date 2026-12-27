package resolve

import (
	"charm.land/bubbles/v2/list"
)

// ------------------------------------
//
//	GitResolveConflictOptionPopUpModel holds the conflicted file path and the
//	option list for the resolve conflict popup, which offers reset, accept-ours,
//	and accept-theirs actions.
//
// ------------------------------------
type GitResolveConflictOptionPopUpModel struct {
	FilePathName              string
	ResolveConflictOptionList list.Model
}

func (popUp *GitResolveConflictOptionPopUpModel) FocusedList() *list.Model {
	return &popUp.ResolveConflictOptionList
}

// ------------------------------------
//
//	GitResolveConflictOptionItem carries the display name, info string, and the
//	resolve type constant for a single resolution choice.
//
// ------------------------------------
type GitResolveConflictOptionItem struct {
	Name        string
	Info        string
	ResolveType string
}

func (i GitResolveConflictOptionItem) FilterValue() string {
	return i.Name
}

func (i GitResolveConflictOptionItem) OptionName() string        { return i.Name }
func (i GitResolveConflictOptionItem) OptionDescription() string { return i.Info }
