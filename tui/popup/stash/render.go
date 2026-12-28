package stash

import (
	"fmt"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	"charm.land/lipgloss/v2"
)

// ------------------------------------
//
//	Render the stash message prompt popup. Shows a border box titled with what
//	will be stashed, and the text input for an optional stash message. Submitting
//	it runs the stash operation.
//
// ------------------------------------
func (popUp *GitStashMessagePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitStashAllTitle)
	if popUp.StashType == git.STASHFILE {
		title = style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitStashFileTitle) + " " + style.StashFilePathStyle.Render(git.QuoteFilePathName(popUp.FilePathName))
	}
	popUp.StashMessageInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.NewStyle().Width(popUpWidth-4).Render(title),
		"",
		i18n.LANGUAGEMAPPING.GitStashMessageTitle,
		utils.PopUpPart(m, &popUp.StashMessageInput),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the stash confirmation prompt popup. Selects the localized confirmation
//	message by StashOperationType (apply, drop, or pop), interpolating the styled
//	stash message and stash ID.
//
// ------------------------------------
func (popUp *GitStashConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	var content string
	msg := style.StashMessageStyle.Render(popUp.StashMessage)
	id := style.StashIdStyle.Render(popUp.StashId)
	switch popUp.StashOperationType {
	case git.APPLYSTASH:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitApplyStashConfirmation, msg, id))
	case git.DROPSTASH:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDropStashConfirmation, msg, id))
	case git.POPSTASH:
		content = style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitPopStashConfirmation, msg, id))
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitStashMessagePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitStashMessagePopUp), keymap.Close.Hint()}
}

func (popUp *GitStashConfirmPromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitStashConfirmPromptPopUp),
		keymap.Close.Hint(),
	}
}
