package push

import (
	"context"
	"sync/atomic"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/api/git"
)

// ------------------------------------
//
//	ChoosePushTypePopUpModel holds the option list and the push target for the push
//	type selection popup. The list offers three choices: normal push, safe force-push
//	(--force-with-lease), and dangerous force-push (--force). While the target is not
//	chosen yet, Target is empty and the list offers the possible targets.
//
// ------------------------------------
type ChoosePushTypePopUpModel struct {
	PushOptionList list.Model
	Target         git.PushTarget
}

func (p *ChoosePushTypePopUpModel) FocusedList() *list.Model { return &p.PushOptionList }

// ------------------------------------
//
//	GitPushOptionItem carries the display name, command info string, and the
//	push type constant for a single push mode choice, or the target for a target choice
//	(its PushType is empty).
//
// ------------------------------------
type GitPushOptionItem struct {
	Name     string
	Info     string
	PushType string
	Target   git.PushTarget
}

func (i GitPushOptionItem) FilterValue() string {
	return i.Name
}

func (i GitPushOptionItem) OptionName() string        { return i.Name }
func (i GitPushOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	GitRemotePushPopUpModel holds the scrollable output viewport and dot spinner
//	for the git push progress popup, plus atomic flags (IsProcessing, HasError,
//	ProcessSuccess, IsCancelled) and a CancelFunc to abort the push operation.
//
// ------------------------------------
type GitRemotePushPopUpModel struct {
	GitRemotePushOutputViewport viewport.Model // to log out the output from git operation
	Spinner                     spinner.Model  // spinner for showing processing state
	IsProcessing                atomic.Bool    // indicator to prevent multiple thread spawning reacting to the key binding trigger
	HasError                    atomic.Bool    // indicate if git commit exitcode is not 0 (meaning have error)
	ProcessSuccess              atomic.Bool    // has the process sucessfuly executed
	IsCancelled                 atomic.Bool    // flag to indicate if the operation was cancelled by user
	// CancelFunc is used to cancel the git push operation
	CancelFunc context.CancelFunc
}

func (p *GitRemotePushPopUpModel) FocusedViewport() *viewport.Model {
	return &p.GitRemotePushOutputViewport
}
