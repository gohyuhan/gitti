package tag

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	CreateTagPopUpModel holds two inputs for the tag creation form: a single-line
//	text input for the tag name and a dynamic-height textarea for the optional
//	tag message. CommitHash and CommitMessage identify the target commit.
//
// ------------------------------------
type CreateTagPopUpModel struct {
	TagNameInput            textinput.Model
	TagMessageTextAreaInput textarea.Model
	CommitHash              string
	CommitMessage           string
}

// ------------------------------------
//
//	CreateTagConfirmationPopUpModel holds the collected tag creation parameters
//	shown in the confirmation prompt before the tag is created: tag name, optional
//	message, target commit hash, and commit message.
//
// ------------------------------------
type CreateTagConfirmationPopUpModel struct {
	Input         types.PopUpState // the popup the tag was typed in
	TagName       string
	TagMessage    string
	CommitHash    string
	CommitMessage string
}

// ------------------------------------
//
//	ChooseDeleteTagOptionPopUpModel holds the tag name and the option list for
//	the delete-tag scope selection popup, which offers local-only or remote
//	deletion.
//
// ------------------------------------
type ChooseDeleteTagOptionPopUpModel struct {
	TagName          string
	DeleteOptionList list.Model
}

func (p *ChooseDeleteTagOptionPopUpModel) FocusedList() *list.Model { return &p.DeleteOptionList }

// ------------------------------------
//
//	ChooseRemoteForDeleteRemoteTagPopUpModel holds the remote list and the
//	selected tag name and deletion option type for the remote-selection popup
//	shown when there is more than one configured remote.
//
// ------------------------------------
type ChooseRemoteForDeleteRemoteTagPopUpModel struct {
	RemoteList       list.Model
	TagName          string
	DeleteOptionType string
}

func (p *ChooseRemoteForDeleteRemoteTagPopUpModel) FocusedList() *list.Model { return &p.RemoteList }

// ------------------------------------
//
//	DeleteTagOptionItem carries the display name, info string, and the deletion
//	type constant (local or remote) for a single tag deletion choice.
//
// ------------------------------------
type DeleteTagOptionItem struct {
	Name          string
	Info          string
	DeleteTagType string
}

func (i DeleteTagOptionItem) FilterValue() string {
	return i.Name
}

func (i DeleteTagOptionItem) OptionName() string        { return i.Name }
func (i DeleteTagOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	GitRemoteForDeleteRemoteTagItem carries the remote name, URL, and fetch/push
//	flags for a single remote entry.
//
// ------------------------------------
type GitRemoteForDeleteRemoteTagItem struct {
	Name  string
	Url   string
	Fetch bool
	Push  bool
}

func (i GitRemoteForDeleteRemoteTagItem) FilterValue() string {
	return i.Name
}

func (i GitRemoteForDeleteRemoteTagItem) OptionName() string        { return i.Name }
func (i GitRemoteForDeleteRemoteTagItem) OptionDescription() string { return i.Url }

// ------------------------------------
//
//	ChoosePushTagOptionPopUpModel holds the tag name, target remote name, and the
//	option list for the push tag scope selection popup (push tag, push all,
//	force-push tag, force-push all).
//
// ------------------------------------
type ChoosePushTagOptionPopUpModel struct {
	TagName        string
	RemoteName     string
	PushOptionList list.Model
}

func (p *ChoosePushTagOptionPopUpModel) FocusedList() *list.Model { return &p.PushOptionList }

// ------------------------------------
//
//	PushTagOptionItem carries the display name, info string, and the push type
//	constant for a single push action choice.
//
// ------------------------------------
type PushTagOptionItem struct {
	Name        string
	Info        string
	PushTagType string
}

func (i PushTagOptionItem) FilterValue() string {
	return i.Name
}

func (i PushTagOptionItem) OptionName() string        { return i.Name }
func (i PushTagOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	ChooseFetchTagOptionPopUpModel holds the target remote name and the option
//	list for the fetch tag popup (fetch, fetch-overwrite, fetch-prune, mirror).
//
// ------------------------------------
type ChooseFetchTagOptionPopUpModel struct {
	RemoteName      string
	FetchOptionList list.Model
}

func (p *ChooseFetchTagOptionPopUpModel) FocusedList() *list.Model { return &p.FetchOptionList }

// ------------------------------------
//
//	FetchTagOptionItem carries the display name, info string, and the fetch type
//	constant for a single fetch action choice.
//
// ------------------------------------
type FetchTagOptionItem struct {
	Name         string
	Info         string
	FetchTagType string
}

func (i FetchTagOptionItem) FilterValue() string {
	return i.Name
}

func (i FetchTagOptionItem) OptionName() string        { return i.Name }
func (i FetchTagOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	ChooseTagActionPopUpModel holds the tag name and action list (checkout detached HEAD vs create branch)
//
// ------------------------------------
type ChooseTagActionPopUpModel struct {
	TagName       string
	TagActionList list.Model
}

func (p *ChooseTagActionPopUpModel) FocusedList() *list.Model { return &p.TagActionList }

// ------------------------------------
//
//	TagActionOptionItem carries the display name, info string, and the action of a tag action choice.
//
// ------------------------------------
type TagActionOptionItem struct {
	Name          string
	Info          string
	TagActionType string
}

func (i TagActionOptionItem) FilterValue() string {
	return i.Name
}

func (i TagActionOptionItem) OptionName() string        { return i.Name }
func (i TagActionOptionItem) OptionDescription() string { return i.Info }

// Inputs returns the inputs in the order of the tab key
func (popUp *CreateTagPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.TagNameInput, &popUp.TagMessageTextAreaInput}
}
