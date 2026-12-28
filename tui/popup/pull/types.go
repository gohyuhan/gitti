package pull

import (
	"charm.land/bubbles/v2/list"
)

// ------------------------------------
//
//	ChooseGitPullTypePopUpModel holds the option list for the pull strategy
//	selection popup, which offers three choices: git pull, git pull --rebase,
//	and git pull --no-rebase (merge).
//
// ------------------------------------
type ChooseGitPullTypePopUpModel struct {
	PullTypeOptionList list.Model
}

func (popUp *ChooseGitPullTypePopUpModel) FocusedList() *list.Model { return &popUp.PullTypeOptionList }

// ------------------------------------
//
//	GitPullTypeOptionItem carries the display name, command info string, and the
//	pull type constant for a single pull strategy choice.
//
// ------------------------------------
type GitPullTypeOptionItem struct {
	Name     string
	Info     string
	PullType string
}

func (i GitPullTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitPullTypeOptionItem) OptionName() string        { return i.Name }
func (i GitPullTypeOptionItem) OptionDescription() string { return i.Info }
