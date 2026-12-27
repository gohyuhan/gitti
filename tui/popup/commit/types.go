package commit

import (
	"context"
	"sync/atomic"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	GitCommitPopUpModel holds two text inputs (message + description textarea),
//	a soft-wrap output viewport, a dot spinner, and atomic flags (IsProcessing,
//	HasError, ProcessSuccess, IsCancelled, InitialCommitStarted) for the git
//	commit popup. CancelFunc aborts an in-flight commit operation.
//
// ------------------------------------
type GitCommitPopUpModel struct {
	IsAmendCommit            bool            // to indicate is this is a normal commit or an amend commit operation
	MessageTextInput         textinput.Model // input index 1
	DescriptionTextAreaInput textarea.Model  // input index 2
	GitCommitOutputViewport  viewport.Model  // to log out the output from git operation
	Spinner                  spinner.Model   // spinner for showing processing state
	InitialCommitStarted     atomic.Bool     // indicated that this pop up session has start the first commit action
	IsProcessing             atomic.Bool     // indicator to prevent multiple thread spawning reacting to the key binding trigger
	HasError                 atomic.Bool     // indicate if git commit exitcode is not 0 (meaning have error)
	ProcessSuccess           atomic.Bool     // has the process sucessfuly executed
	IsCancelled              atomic.Bool     // flag to indicate if the operation was cancelled by user
	// CancelFunc is used to cancel the git commit operation
	CancelFunc context.CancelFunc
}

func (p *GitCommitPopUpModel) FocusedViewport() *viewport.Model { return &p.GitCommitOutputViewport }

// ------------------------------------
//
//	GitAmendCommitPopUpModel holds two text inputs (message + description textarea)
//	pre-filled from the latest commit, a soft-wrap output viewport, a dot spinner,
//	and atomic flags (IsProcessing, HasError, ProcessSuccess, IsCancelled,
//	InitialCommitStarted). CancelFunc aborts an in-flight amend operation.
//
// ------------------------------------
type GitAmendCommitPopUpModel struct {
	IsAmendCommit                bool            // to indicate is this is a normal commit or an amend commit operation
	MessageTextInput             textinput.Model // input index 1
	DescriptionTextAreaInput     textarea.Model  // input index 2
	GitAmendCommitOutputViewport viewport.Model  // to log out the output from git operation
	Spinner                      spinner.Model   // spinner for showing processing state
	InitialCommitStarted         atomic.Bool     // indicated that this pop up session has start the first commit action
	IsProcessing                 atomic.Bool     // indicator to prevent multiple thread spawning reacting to the key binding trigger
	HasError                     atomic.Bool     // indicate if git commit exitcode is not 0 (meaning have error)
	ProcessSuccess               atomic.Bool     // has the process sucessfuly executed
	IsCancelled                  atomic.Bool     // flag to indicate if the operation was cancelled by user
	// CancelFunc is used to cancel the git amend commit operation
	CancelFunc context.CancelFunc
}

func (p *GitAmendCommitPopUpModel) FocusedViewport() *viewport.Model {
	return &p.GitAmendCommitOutputViewport
}

// ------------------------------------
//
//	GitResetLatestCommitTypeOptionPopUpModel holds the option list for the reset
//	type selection popup targeting the latest commit, offering soft, hard, and
//	mixed reset modes.
//
// ------------------------------------
type GitResetLatestCommitTypeOptionPopUpModel struct {
	ResetLatestCommitTypeOptionList list.Model
}

func (p *GitResetLatestCommitTypeOptionPopUpModel) FocusedList() *list.Model {
	return &p.ResetLatestCommitTypeOptionList
}

// ------------------------------------
//
//	GitResetLatestCommitConfirmPromptPopUpModel holds the chosen reset type for
//	the latest-commit reset confirmation prompt.
//
// ------------------------------------
type GitResetLatestCommitConfirmPromptPopUpModel struct {
	GitResetLatestCommitType string
}

// ------------------------------------
//
//	GitResetLatestCommitTypeOptionItem carries the display name, info string, and
//	the reset type constant for a single reset mode choice.
//
// ------------------------------------
type GitResetLatestCommitTypeOptionItem struct {
	Name      string
	Info      string
	ResetType string
}

func (i GitResetLatestCommitTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitResetLatestCommitTypeOptionItem) OptionName() string        { return i.Name }
func (i GitResetLatestCommitTypeOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	GitResetToSelectedCommitTypeOptionPopUpModel holds the option list for the
//	reset type selection popup targeting a selected commit, plus the commit hash,
//	message, and author to display in the confirmation step.
//
// ------------------------------------
type GitResetToSelectedCommitTypeOptionPopUpModel struct {
	ResetToSelectedCommitTypeOptionList list.Model
	SelectedCommitHash                  string
	CommitInfoMessage                   string
	CommitInfoAuthor                    string
}

func (p *GitResetToSelectedCommitTypeOptionPopUpModel) FocusedList() *list.Model {
	return &p.ResetToSelectedCommitTypeOptionList
}

// ------------------------------------
//
//	GitResetToSelectedCommitConfirmPromptPopUpModel holds the reset type, target
//	commit hash, message, and author for the selected-commit reset confirmation
//	prompt popup.
//
// ------------------------------------
type GitResetToSelectedCommitConfirmPromptPopUpModel struct {
	GitResetToSelectedCommitType string
	SelectedCommitHash           string
	CommitInfoMessage            string
	CommitInfoAuthor             string
}

// ------------------------------------
//
//	GitResetToSelectedCommitTypeOptionItem carries the display name, info string,
//	and the reset type constant for a single reset mode choice.
//
// ------------------------------------
type GitResetToSelectedCommitTypeOptionItem struct {
	Name      string
	Info      string
	ResetType string
}

func (i GitResetToSelectedCommitTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitResetToSelectedCommitTypeOptionItem) OptionName() string        { return i.Name }
func (i GitResetToSelectedCommitTypeOptionItem) OptionDescription() string { return i.Info }

// Inputs returns the inputs in the order of the tab key
func (popUp *GitCommitPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.MessageTextInput, &popUp.DescriptionTextAreaInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *GitAmendCommitPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.MessageTextInput, &popUp.DescriptionTextAreaInput}
}
