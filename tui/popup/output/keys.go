package output

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *PopUp) Keys() types.Keys {
	return types.Keys{"esc": func(m *types.GittiModel) tea.Cmd {
		Close(m)
		return nil
	}}
}
