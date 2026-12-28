package push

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
//	Render the push type selection popup. Shows a titled bordered list where the
//	user chooses between a normal push, safe force-push (--force-with-lease), or
//	dangerous force-push (--force), or first the branch to push to.
//
// ------------------------------------
func (popUp *ChoosePushTypePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	titleText := i18n.LANGUAGEMAPPING.GitRemotePushOptionTitle
	switch {
	case popUp.IsConfigured:
		titleText = i18n.LANGUAGEMAPPING.PushTargetConfiguredTitle
	case popUp.Target.Remote == "":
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

func (popUp *ChoosePushTypePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChoosePushTypePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
