package remote

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Initialize the add-remote prompt popup model with two focused/blurred text
//	inputs (name and URL), an output viewport, and all atomic state flags reset
//	to false. When noInitialRemote is true the name input is pre-filled with
//	"origin" to guide first-time remote setup.
//
// ------------------------------------
func InitAddRemotePromptPopUpModel(m *types.GittiModel, noInitialRemote bool) {
	RemoteNameTextInput := textinput.New()
	if noInitialRemote {
		RemoteNameTextInput.SetValue("origin")
	}
	RemoteNameTextInput.Placeholder = i18n.LANGUAGEMAPPING.AddRemotePopUpRemoteNamePlaceHolder
	RemoteNameTextInput.Focus()
	RemoteNameTextInput.SetVirtualCursor(true)

	RemoteUrlTextInput := textinput.New()
	RemoteUrlTextInput.Placeholder = i18n.LANGUAGEMAPPING.AddRemotePopUpRemoteUrlPlaceHolder
	RemoteUrlTextInput.Blur()
	RemoteUrlTextInput.SetVirtualCursor(true)

	// for git add remote output viewport, we will not have any interaction for it as usually it will be a one line for error log or also for our custom success message
	vp := viewport.New()
	vp.SoftWrap = true
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 1
	vp.SetHeight(constant.PopUpAddRemoteOutputViewPortHeight)
	vp.SetWidth(utils.PopUpWidth(m) - 4)

	popUpModel := &AddRemotePromptPopUpModel{
		RemoteNameTextInput:     RemoteNameTextInput,
		RemoteUrlTextInput:      RemoteUrlTextInput,
		AddRemoteOutputViewport: vp,
		NoInitialRemote:         noInitialRemote,
	}
	popUpModel.IsProcessing.Store(false)
	popUpModel.HasError.Store(false)
	popUpModel.ProcessSuccess.Store(false)
	m.PopUp = popUpModel
}

// ------------------------------------
//
//	Initialize the choose-remote popup model, populating a list with all
//	configured remotes so the user can pick one for the given action (e.g. push).
//
// ------------------------------------
func InitChooseRemotePopUpModel(m *types.GittiModel, remoteList []git.GitRemoteInfo, choose func(m *types.GittiModel, remoteName string) tea.Cmd) {
	items := make([]list.Item, 0, len(remoteList))
	for _, remote := range remoteList {
		items = append(items, GitRemoteItem(remote))
	}
	width := utils.PopUpWidth(m) - 4
	rL := list.New(items, option.Delegate{}, width, 0)
	rL.SetShowPagination(false)
	rL.SetShowStatusBar(false)
	rL.SetFilteringEnabled(false)
	rL.SetShowHelp(false)
	rL.SetShowTitle(false)

	m.PopUp = &ChooseRemotePopUpModel{
		RemoteList: rL,
		Choose:     choose,
	}
}

// ------------------------------------
//
//	Initialize the remove-remote confirmation popup model with the name, URL,
//	and fetch/push flags of the remote the user selected for deletion.
//
// ------------------------------------
func InitRemoveRemoteConfirmationPopUpModel(m *types.GittiModel, name string, url string, fetch bool, push bool) {
	m.PopUp = &RemoveRemoteConfirmationPopUpModel{
		RemoteName: name,
		RemoteUrl:  url,
		Fetch:      fetch,
		Push:       push,
	}
}

// ------------------------------------
//
//	Initialize the set-tracking-upstream confirmation popup model with the
//	remote name and URL that will be configured as the tracking upstream for
//	the currently checked-out branch.
//
// ------------------------------------
func InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m *types.GittiModel, name string, url string) {
	m.PopUp = &RemoteAsTrackingUpstreamConfirmationPopUpModel{
		RemoteName: name,
		RemoteUrl:  url,
	}
}

// ------------------------------------
//
//	init the popup model for prompting user to edit remote name or url
//
// ------------------------------------
func InitEditRemotePromptPopUpModel(m *types.GittiModel, oldRemoteName string, oldRemoteUrl string) {
	RemoteNameTextInput := textinput.New()
	RemoteNameTextInput.Placeholder = i18n.LANGUAGEMAPPING.EditRemotePopUpRemoteNamePlaceHolder
	RemoteNameTextInput.SetValue(oldRemoteName)
	RemoteNameTextInput.Focus()
	RemoteNameTextInput.SetVirtualCursor(true)

	RemoteUrlTextInput := textinput.New()
	RemoteUrlTextInput.Placeholder = i18n.LANGUAGEMAPPING.EditRemotePopUpRemoteUrlPlaceHolder
	RemoteUrlTextInput.SetValue(oldRemoteUrl)
	RemoteUrlTextInput.Blur()
	RemoteUrlTextInput.SetVirtualCursor(true)

	popUpModel := &EditRemotePromptPopUpModel{
		OldRemoteName:          oldRemoteName,
		OldRemoteUrl:           oldRemoteUrl,
		NewRemoteNameTextInput: RemoteNameTextInput,
		NewRemoteUrlTextInput:  RemoteUrlTextInput,
	}
	m.PopUp = popUpModel
}

// ------------------------------------
//
//	Open the popup to add a remote, with what was typed in when it was closed before
//
// ------------------------------------
func OpenAddRemote(m *types.GittiModel) {
	if draft, ok := m.AddRemoteDraft.(*AddRemotePromptPopUpModel); ok {
		m.PopUp, m.AddRemoteDraft = draft, nil
		textview.SetText(m, &draft.AddRemoteOutputViewport, "")
		return
	}
	InitAddRemotePromptPopUpModel(m, true)
}

// ------------------------------------
//
//	Do something with a remote: with the only one, or with the one that the user chooses. Without
//	any remote the popup to add one opens instead.
//
// ------------------------------------
func WithRemote(m *types.GittiModel, remotesOf func() []git.GitRemoteInfo, choose func(m *types.GittiModel, remoteName string) tea.Cmd) tea.Cmd {
	if !m.GitOperations.GitRemote.CheckRemoteExist(false) {
		OpenAddRemote(m)
		return nil
	}
	remotes := remotesOf()
	if len(remotes) == 1 {
		return choose(m, remotes[0].Name)
	}
	if len(remotes) > 1 {
		InitChooseRemotePopUpModel(m, remotes, choose)
	}
	return nil
}
