package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/remote"
	"github.com/gohyuhan/gitti/tui/keymap"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/types"
)

var remoteActions = types.Actions{
	keymap.TrackRemote:  trackRemote,
	keymap.AddRemote:    addRemote,
	keymap.EditRemote:   editRemote,
	keymap.RemoveRemote: removeRemote,
}

func trackRemote(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[remote.GitRemoteItem](&m.CurrentRepoRemoteInfoList); ok {
		remotePopUp.InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m, item.Name, item.Url)
	}
	return nil
}

func addRemote(m *types.GittiModel) tea.Cmd {
	isFirst := !m.GitOperations.GitRemote.CheckRemoteExist(false)
	remotePopUp.InitAddRemotePromptPopUpModel(m, isFirst)
	return nil
}

func editRemote(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[remote.GitRemoteItem](&m.CurrentRepoRemoteInfoList); ok {
		remotePopUp.InitEditRemotePromptPopUpModel(m, item.Name, item.Url)
	}
	return nil
}

func removeRemote(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[remote.GitRemoteItem](&m.CurrentRepoRemoteInfoList); ok {
		remotePopUp.InitRemoveRemoteConfirmationPopUpModel(m, item.Name, item.Url, item.Fetch, item.Push)
	}
	return nil
}
