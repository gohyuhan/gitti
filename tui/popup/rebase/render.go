package rebase

import (
	"fmt"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Render the rebase branch-name input popup. Uses a remote-specific title when
//	a remote name is set, a local-branch title otherwise. Appends an inline
//	warning if the current input value is not a valid branch name.
//
// ------------------------------------
func RenderGitRebaseBranchInputPopUp(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*GitRebaseBranchInputPopUpModel)
	if ok {
		popUpWidth := min(constant.MaxGitRebaseBranchInputPopUpWidth, int(float64(m.Width)*0.8))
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
			popUp.BranchNameInput.View(),
		)
		modifiedBranchName, isValid := api.IsBranchNameValid(popUp.BranchNameInput.Value())
		if !isValid {
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				popUp.BranchNameInput.View(),
				style.BranchInvalidWarningStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.NewBranchInvalidWarning, modifiedBranchName)),
			)
		}
		return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
	}
	return ""
}
