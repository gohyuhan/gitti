package copypopup

import (
	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func Render(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*Model)
	if !ok {
		return ""
	}
	width := utils.PopUpWidth(m)
	popUp.Options.SetWidth(width - 4)
	title := style.TitleStyle.Width(width).Render(i18n.LANGUAGEMAPPING.CopyPopupTitle)
	content := lipgloss.JoinVertical(lipgloss.Left, title, utils.PopUpPart(m, &popUp.Options))
	return style.PopUpBorderStyle.Width(width).Render(content)
}
