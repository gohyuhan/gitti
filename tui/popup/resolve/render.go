package resolve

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
//	Render the resolve conflict option popup. Shows a titled bordered list where
//	the user chooses how to resolve the conflict: reset, accept ours, or accept
//	theirs.
//
// ------------------------------------
func (popUp *GitResolveConflictOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitResolveConflictOptionTitle)

	option.Fit(&popUp.ResolveConflictOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.ResolveConflictOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitResolveConflictOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitResolveConflictOptionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
