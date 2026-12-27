package pull

import (
	"context"
	"sync/atomic"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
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

func (p *ChooseGitPullTypePopUpModel) FocusedList() *list.Model { return &p.PullTypeOptionList }

// ------------------------------------
//
//	GitPullOutputPopUpModel holds the scrollable output viewport and dot spinner
//	for the git pull progress popup, plus atomic flags (IsProcessing, HasError,
//	ProcessSuccess, IsCancelled) and a CancelFunc to abort the pull operation.
//
// ------------------------------------
type GitPullOutputPopUpModel struct {
	PullType              string
	GitPullOutputViewport viewport.Model // to log out the output from git operation
	Spinner               spinner.Model  // spinner for showing processing state
	IsProcessing          atomic.Bool    // indicator to prevent multiple thread spawning reacting to the key binding trigger
	HasError              atomic.Bool    // indicate if git commit exitcode is not 0 (meaning have error)
	ProcessSuccess        atomic.Bool    // has the process sucessfuly executed
	IsCancelled           atomic.Bool    // flag to indicate if the operation was cancelled by user
	// CancelFunc is used to cancel the git pull operation
	CancelFunc context.CancelFunc
}

func (p *GitPullOutputPopUpModel) FocusedViewport() *viewport.Model { return &p.GitPullOutputViewport }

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
