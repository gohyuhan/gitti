package rebase

import (
	"fmt"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the rebase branch-name input popup. Uses a remote-specific title when
//	a remote name is set, a local-branch title otherwise. Appends an inline
//	warning if the current input value is not a valid branch name.
//
// ------------------------------------
func (popUp *GitRebaseBranchInputPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.BranchNameInput.SetWidth(popUpWidth - 6)
	var title string
	if utf8.RuneCountInString(popUp.Remote) > 0 {
		title = style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitRebaseBranchInputPopUpTitleForRemoteBranch, popUp.Remote))
	} else {
		title = style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitRebaseBranchInputPopUpTitleForLocalBranch)
	}
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.BranchNameInput),
	)
	modifiedBranchName, isValid := api.IsBranchNameValid(popUp.BranchNameInput.Value())
	if !isValid {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.BranchNameInput),
			style.BranchInvalidWarningStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.NewBranchInvalidWarning, modifiedBranchName)),
		)
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitRebaseBranchInputPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitRebaseBranchInputPopUp),
		keymap.Close.Hint(),
	}
}
