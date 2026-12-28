package discard

import (
	"fmt"

	"github.com/gohyuhan/gitti/api/git"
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
//	Render the discard type selection popup, showing a titled list of discard
//	options (discard whole, unstage, or variant actions for renamed/new files).
//
// ------------------------------------
func (popUp *GitDiscardTypeOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitDiscardTypeOptionTitle)
	option.Fit(&popUp.DiscardTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.DiscardTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the discard confirmation popup, showing a localized message that
//	describes the specific discard action (whole, unstage, untracked, newly-added,
//	or revert-rename) and the target file path.
//
// ------------------------------------
func (popUp *GitDiscardConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	var content string
	switch popUp.DiscardType {
	case git.DISCARDWHOLE:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardWholeConfirmation, popUp.FileDisplayName))
	case git.DISCARDUNSTAGE:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardUnstageConfirmation, popUp.FileDisplayName))
	case git.DISCARDUNTRACKED:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardUntrackedConfirmation, popUp.FileDisplayName))
	case git.DISCARDNEWLYADDEDORCOPIED:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardNewlyAddedorCopyConfirmation, popUp.FileDisplayName))
	case git.DISCARDANDREVERTRENAME:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardAndRevertRenameConfirmation, popUp.FileDisplayName))
	case git.DISCARDCOMMITFILE:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDiscardCommitFileConfirmation, popUp.FileDisplayName))
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitDiscardTypeOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitDiscardTypeOptionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitDiscardConfirmPromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitDiscardConfirmPromptPopUp),
		keymap.Close.Hint(),
	}
}
