package commitfiles

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitCheckoutCommitFileConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitCheckoutCommitFileConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	services.CheckoutCommitFileService(m, popUp.CommitHash, popUp.FilePathName)
	m.PopUp = nil
	return nil
}
