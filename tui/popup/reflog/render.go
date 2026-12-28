package reflog

import (
	"fmt"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the cherry-pick confirmation popup, displaying the commit hash and
//	HEAD reference in color alongside the reflog action and action detail, so
//	the user can confirm before applying the cherry-pick.
//
// ------------------------------------
func (popUp *GitCherryPickFromRefLogApplyConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	HashString := style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.Hash)
	HeadString := style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(popUp.Head)
	content := fmt.Sprintf(i18n.LANGUAGEMAPPING.GitCherryPickFromRefLogApplyConfirmationTitle, HashString, HeadString, popUp.Action, popUp.ActionInfo)

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitCherryPickFromRefLogApplyConfirmationPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitCherryPickFromRefLogApplyConfirmationPopUp),
		keymap.Close.Hint(),
	}
}
