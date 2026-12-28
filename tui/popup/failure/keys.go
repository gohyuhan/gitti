package failure

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitOperationFailedPopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm, "esc": popUp.confirm}
}

func (popUp *GitOperationFailedPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	Close(m)
	return nil
}
