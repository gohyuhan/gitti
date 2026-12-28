package confirm

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *ConfirmPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.Close: popUp.close}
}

func (popUp *ConfirmPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	Close(m)
	return popUp.Confirm(m)
}

func (popUp *ConfirmPopUpModel) close(m *types.GittiModel) tea.Cmd {
	Close(m)
	return nil
}
