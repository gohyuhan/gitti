package confirm

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *ConfirmPopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm, "esc": popUp.close}
}

func (popUp *ConfirmPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	Close(m)
	return popUp.Confirm(m)
}

func (popUp *ConfirmPopUpModel) close(m *types.GittiModel) tea.Cmd {
	Close(m)
	return nil
}
