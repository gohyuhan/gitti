package failure

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitOperationFailedPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.Close: popUp.confirm}
}

func (popUp *GitOperationFailedPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	Close(m)
	return nil
}
