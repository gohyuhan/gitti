package remote

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/types"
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
	vp.SetWidth(min(constant.MaxAddRemotePromptPopUpWidth, int(float64(m.Width)*0.8)) - 4)

	popUpModel := &AddRemotePromptPopUpModel{
		RemoteNameTextInput:     RemoteNameTextInput,
		RemoteUrlTextInput:      RemoteUrlTextInput,
		TotalInputCount:         2,
		CurrentActiveInputIndex: 1,
		AddRemoteOutputViewport: vp,
		NoInitialRemote:         noInitialRemote,
	}
	popUpModel.IsProcessing.Store(false)
	popUpModel.HasError.Store(false)
	popUpModel.ProcessSuccess.Store(false)
	popUpModel.IsCancelled.Store(false)
	m.PopUpModel = popUpModel
}

// ------------------------------------
//
//	Initialize the choose-remote popup model, populating a list with all
//	configured remotes so the user can pick one for the given action (e.g. push).
//
// ------------------------------------
func InitChooseRemotePopUpModel(m *types.GittiModel, remoteList []git.GitRemoteInfo, action string) {
	items := make([]list.Item, 0, len(remoteList))
	for _, remote := range remoteList {
		items = append(items, GitRemoteItem(remote))
	}
	width := (min(constant.MaxChooseRemotePopUpWidth, int(float64(m.Width)*0.8)) - 4)
	rL := list.New(items, option.Delegate{}, width, 0)
	rL.SetShowPagination(false)
	rL.SetShowStatusBar(false)
	rL.SetFilteringEnabled(false)
	rL.SetShowHelp(false)
	rL.SetShowTitle(false)

	m.PopUpModel = &ChooseRemotePopUpModel{
		RemoteList: rL,
		Action:     action,
	}
}

// ------------------------------------
//
//	Initialize the remove-remote confirmation popup model with the name, URL,
//	and fetch/push flags of the remote the user selected for deletion.
//
// ------------------------------------
func InitRemoveRemoteConfirmationPopUpModel(m *types.GittiModel, name string, url string, fetch bool, push bool) {
	m.PopUpModel = &RemoveRemoteConfirmationPopUpModel{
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
	m.PopUpModel = &RemoteAsTrackingUpstreamConfirmationPopUpModel{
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
		OldRemoteName:           oldRemoteName,
		OldRemoteUrl:            oldRemoteUrl,
		NewRemoteNameTextInput:  RemoteNameTextInput,
		NewRemoteUrlTextInput:   RemoteUrlTextInput,
		TotalInputCount:         2,
		CurrentActiveInputIndex: 1,
	}
	m.PopUpModel = popUpModel
}
