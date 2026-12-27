package push

import (
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	"charm.land/lipgloss/v2"
)

// ------------------------------------
//
//	Render the push type selection popup. Shows a titled bordered list where the
//	user chooses between a normal push, safe force-push (--force-with-lease), or
//	dangerous force-push (--force), or first the branch to push to.
//
// ------------------------------------
func RenderChoosePushTypePopUp(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*ChoosePushTypePopUpModel)
	if ok {
		popUpWidth := utils.PopUpWidth(m)
		titleText := i18n.LANGUAGEMAPPING.GitRemotePushOptionTitle
		if popUp.Target.Remote == "" {
			titleText = i18n.LANGUAGEMAPPING.PushTargetTitle
		}
		title := style.TitleStyle.Width(popUpWidth - 4).Render(titleText)
		option.Fit(&popUp.PushOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
		content := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.PushOptionList),
		)
		return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
	}
	return ""
}
