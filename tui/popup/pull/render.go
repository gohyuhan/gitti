package pull

import (
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	"charm.land/lipgloss/v2"
)

// ------------------------------------
//
//	Render the pull-type selection popup, showing a list of pull strategy options
//	(merge, rebase, fast-forward only) for the user to choose before pulling.
//
// ------------------------------------
func (popUp *ChooseGitPullTypePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChoosePullOptionPrompt)
	option.Fit(&popUp.PullTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.PullTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *ChooseGitPullTypePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseGitPullTypePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
