package remote

import (
	"context"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	AddRemotePromptPopUpModel holds the two text inputs (remote name and URL),
//	an output viewport for the add-remote result, atomic state flags, a cancel
//	function for aborting the operation, and a flag indicating whether this repo
//	has no remote configured yet.
//
// ------------------------------------
type AddRemotePromptPopUpModel struct {
	RemoteNameTextInput     textinput.Model // input index 1
	RemoteUrlTextInput      textinput.Model // input index 2
	AddRemoteOutputViewport viewport.Model  // to log out the output from git operation
	IsProcessing            atomic.Bool     // indicator to prevent multiple thread spawning reacting to the key binding trigger
	HasError                atomic.Bool     // indicate if git commit exitcode is not 0 (meaning have error)
	ProcessSuccess          atomic.Bool     // has the process sucessfuly executed
	NoInitialRemote         bool            // indicate if this repo has no remote yet or user just wanted to add more remote
	Run                     int             // number of the last run, a cancelled one counts as over
	// CancelFunc is used to cancel the git remote add operation
	CancelFunc context.CancelFunc
}

func (popUp *AddRemotePromptPopUpModel) FocusedViewport() *viewport.Model {
	return &popUp.AddRemoteOutputViewport
}

// ------------------------------------
//
//	ChooseRemotePopUpModel holds a list of configured remotes and the action
//	string (e.g. "push") so the user can select which remote to target.
//
// ------------------------------------
type ChooseRemotePopUpModel struct {
	RemoteList list.Model
	Choose     func(m *types.GittiModel, remoteName string) tea.Cmd // what to do with the chosen remote
}

func (popUp *ChooseRemotePopUpModel) FocusedList() *list.Model { return &popUp.RemoteList }

// ------------------------------------
//
//	GitRemoteItem holds the name, URL, and fetch/push flags for one configured
//	git remote.
//
// ------------------------------------
type GitRemoteItem struct {
	Name  string
	Url   string
	Fetch bool
	Push  bool
}

func (i GitRemoteItem) FilterValue() string {
	return i.Name
}

// OptionName and OptionDescription show an item without a name and URL as the local branch.
func (i GitRemoteItem) OptionName() string {
	if i.Name == "" && i.Url == "" {
		return i18n.LANGUAGEMAPPING.GitRebaseUseLocalBranch
	}
	return i.Name
}

func (i GitRemoteItem) OptionDescription() string {
	if i.Name == "" && i.Url == "" {
		return i18n.LANGUAGEMAPPING.GitRebaseUseLocalBranchDesc
	}
	return i.Url
}

// ------------------------------------
//
//	RemoveRemoteConfirmationPopUpModel holds the name, URL, and fetch/push flags
//	of the remote selected for deletion, displayed in the confirmation popup.
//
// ------------------------------------
type RemoveRemoteConfirmationPopUpModel struct {
	RemoteName string
	RemoteUrl  string
	Fetch      bool
	Push       bool
}

// ------------------------------------
//
//	RemoteAsTrackingUpstreamConfirmationPopUpModel holds the remote name and URL
//	that will be set as the tracking upstream for the currently checked-out branch.
//
// ------------------------------------
type RemoteAsTrackingUpstreamConfirmationPopUpModel struct {
	RemoteName string
	RemoteUrl  string
}

// ------------------------------------
//
//	EditRemotePromptPopUpModel holds the original remote name and URL alongside
//	two text inputs pre-filled with those values, allowing the user to rename
//	the remote or update its URL before submitting the edit.
//
// ------------------------------------
type EditRemotePromptPopUpModel struct {
	OldRemoteName          string          // the old remote name
	OldRemoteUrl           string          // the old remote url
	NewRemoteNameTextInput textinput.Model // input index 1
	NewRemoteUrlTextInput  textinput.Model // input index 2
}

// Inputs returns the inputs in the order of the tab key
func (popUp *AddRemotePromptPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.RemoteNameTextInput, &popUp.RemoteUrlTextInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *EditRemotePromptPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.NewRemoteNameTextInput, &popUp.NewRemoteUrlTextInput}
}
