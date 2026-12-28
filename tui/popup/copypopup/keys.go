package copypopup

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *Model) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *Model) confirm(m *types.GittiModel) tea.Cmd {
	option, ok := popUp.Options.SelectedItem().(Option)
	if !ok {
		return nil
	}
	if !option.Ready {
		message := i18n.LANGUAGEMAPPING.CopyLoading
		if option.Failed {
			message = i18n.LANGUAGEMAPPING.CopyUnavailable
		}
		services.Warn(m, logging.COPY_VALUE_OPS, message)
		return nil
	}
	cmd, started := services.StartCopy(m, option.Value)
	if started {
		m.PopUp = nil
	}
	return cmd
}
