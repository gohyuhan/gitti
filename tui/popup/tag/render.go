package tag

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the create tag popup. Shows a bordered box containing the localized
//	name title, the tag name text input, the localized message title, and the
//	message textarea, stacked vertically.
//
// ------------------------------------
func (popUp *CreateTagPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.TagNameInput.SetWidth(popUpWidth - 6)
	popUp.TagMessageTextAreaInput.SetWidth(popUpWidth - 6)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		i18n.LANGUAGEMAPPING.CreateTagPopUpNameTitle,
		utils.PopUpPart(m, &popUp.TagNameInput),
		i18n.LANGUAGEMAPPING.CreateTagPopUpMessageTitle,
		utils.PopUpPart(m, &popUp.TagMessageTextAreaInput),
	)

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the tag creation confirmation popup. Interpolates the styled commit
//	hash, commit message, tag name, and tag message into the localized
//	confirmation template and wraps it in a bordered box.
//
// ------------------------------------
func (popUp *CreateTagConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	content := fmt.Sprintf(
		i18n.LANGUAGEMAPPING.CreateTagConfirmation,
		style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.CommitHash),
		style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.CommitMessage),
		style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(popUp.TagName),
		style.NewStyle.Foreground(style.ColorBlueMuted).Render(popUp.TagMessage),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the delete tag scope selection popup. Shows a titled bordered list
//	where the user chooses between deleting the tag locally or remotely.
//
// ------------------------------------
func (popUp *ChooseDeleteTagOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseDeleteTagOptionTitle)
	option.Fit(&popUp.DeleteOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.DeleteOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the remote selection popup for remote tag deletion. Shows a titled
//	bordered list of available remotes (name + URL) when there is more than one
//	configured remote.
//
// ------------------------------------
func (popUp *ChooseRemoteForDeleteRemoteTagPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseRemoteTitle)
	option.Fit(&popUp.RemoteList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.RemoteList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the push tag option popup. Shows a titled bordered list where the user
//	chooses how to push the tag: push tag, push all tags, force-push tag, or
//	force-push all tags.
//
// ------------------------------------
func (popUp *ChoosePushTagOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChoosePushTagOptionTitle)
	option.Fit(&popUp.PushOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.PushOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the fetch tag option popup. Shows a titled bordered list where the
//	user chooses how to fetch tags: fetch, fetch-overwrite, fetch-prune, or
//	mirror.
//
// ------------------------------------
func (popUp *ChooseFetchTagOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseFetchTagOptionTitle)
	option.Fit(&popUp.FetchOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.FetchOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the choose tag action popup
//
// ------------------------------------
func (popUp *ChooseTagActionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseTagActionTitle)
	option.Fit(&popUp.TagActionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.TagActionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *CreateTagPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForCreateTagPopUp
}

func (popUp *CreateTagConfirmationPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForCreateTagConfirmationPopUp
}

func (popUp *ChooseDeleteTagOptionPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForChooseDeleteTagOptionPopUp
}

func (popUp *ChooseRemoteForDeleteRemoteTagPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForChooseRemoteForDeleteRemoteTagPopUp
}

func (popUp *ChoosePushTagOptionPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForChoosePushTagOptionPopUp
}

func (popUp *ChooseFetchTagOptionPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForChooseFetchTagOptionPopUp
}

func (popUp *ChooseTagActionPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForChooseTagActionPopUp
}
