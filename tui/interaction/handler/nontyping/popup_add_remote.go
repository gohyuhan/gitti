package nontyping

import (
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Open the popup to add a remote, with what was typed in when it was closed before
//
// ------------------------------------
func showAddRemotePromptPopUp(m *types.GittiModel) {
	if draft, ok := m.AddRemoteDraft.(*remotePopUp.AddRemotePromptPopUpModel); ok {
		m.PopUp, m.AddRemoteDraft = draft, nil
		draft.AddRemoteOutputViewport.SetContent("")
		return
	}
	remotePopUp.InitAddRemotePromptPopUpModel(m, true)
}
