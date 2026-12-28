package files

import (
	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the discard-line-change confirmation popup, showing the localized
//	title and a viewport with the specific diff hunk the user is about to discard.
//
// ------------------------------------
func (popUp *GitDiscardFileLineChangeConfirmPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitDiscardFileLineChangeConfirmTitle)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.DiscardFileLineChangeViewport),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitDiscardFileLineChangeConfirmPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitDiscardFileLineChangeConfirmPopUp),
		keymap.Close.Hint(),
	}
}
