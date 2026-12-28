package copypopup

import (
	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *Model) Render(m *types.GittiModel) string {
	width := utils.PopUpWidth(m)
	popUp.Options.SetWidth(width - 4)
	title := style.TitleStyle.Width(width).Render(i18n.LANGUAGEMAPPING.CopyPopupTitle)
	content := lipgloss.JoinVertical(lipgloss.Left, title, utils.PopUpPart(m, &popUp.Options))
	return style.PopUpBorderStyle.Width(width).Render(content)
}

func (popUp *Model) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseCopyValuePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
