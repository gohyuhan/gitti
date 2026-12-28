package output

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *PopUp) Actions() types.Actions {
	return types.Actions{keymap.Close: func(m *types.GittiModel) tea.Cmd {
		Close(m)
		return nil
	}}
}
