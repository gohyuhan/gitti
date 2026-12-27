package pull

import (
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"

	"charm.land/lipgloss/v2"
)

// ------------------------------------
//
//	Render the pull-type selection popup, showing a list of pull strategy options
//	(merge, rebase, fast-forward only) for the user to choose before pulling.
//
// ------------------------------------
func RenderChooseGitPullTypePopUp(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*ChooseGitPullTypePopUpModel)
	if ok {
		popUpWidth := min(constant.MaxChooseGitPullTypePopUpWidth, int(float64(m.Width)*0.8))
		title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChoosePullOptionPrompt)
		option.Fit(&popUp.PullTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
		content := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			popUp.PullTypeOptionList.View(),
		)
		return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
	}
	return ""
}
