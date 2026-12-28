package remote

import (
	"fmt"
	"strings"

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
//	Render the add-remote prompt popup with remote-name and URL text inputs. When
//	the repo has no existing remote a prompt banner is shown above the inputs.
//	If the output viewport has content (after a submit attempt), appends it below
//	the inputs with the border colored red on error or green on success.
//
// ------------------------------------
func (popUp *AddRemotePromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.RemoteNameTextInput.SetWidth(popUpWidth - 6)
	popUp.RemoteUrlTextInput.SetWidth(popUpWidth - 6)

	noInitialRemote := popUp.NoInitialRemote

	// Rendered content
	addRemotePrompt := style.PromptTitleStyle.Render(i18n.LANGUAGEMAPPING.AddRemotePopUpPrompt)
	remoteNameTitle := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.AddRemotePopUpRemoteNameTitle)
	remoteNameInputView := utils.PopUpPart(m, &popUp.RemoteNameTextInput)
	remoteUrlTitle := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.AddRemotePopUpRemoteUrlTitle)
	remoteUrlTitleInputView := utils.PopUpPart(m, &popUp.RemoteUrlTextInput)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		remoteNameTitle,
		remoteNameInputView,
		remoteUrlTitle,
		remoteUrlTitleInputView,
	)
	if noInitialRemote {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			addRemotePrompt,
			remoteNameTitle,
			remoteNameInputView,
			remoteUrlTitle,
			remoteUrlTitleInputView,
		)
	}
	if popUp.AddRemoteOutputViewport.GetContent() != "" {
		logViewPortStyle := style.PanelBorderStyle.
			Width(popUpWidth - 2)
		if popUp.HasError.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorError)
		} else if popUp.ProcessSuccess.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorGreenSoft)
		}
		popUp.AddRemoteOutputViewport.SetWidth(popUpWidth - 4)
		logViewPort := logViewPortStyle.Render(utils.PopUpPart(m, &popUp.AddRemoteOutputViewport))
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			remoteNameTitle,
			remoteNameInputView,
			remoteUrlTitle,
			remoteUrlTitleInputView,
			logViewPort,
		)
		if noInitialRemote {
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				addRemotePrompt,
				remoteNameTitle,
				remoteNameInputView,
				remoteUrlTitle,
				remoteUrlTitleInputView,
				logViewPort,
			)
		}
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the choose-remote popup, showing a titled list of all configured
//	remotes. Used when multiple remotes exist and the user must pick one for
//	the pending action (e.g. push).
//
// ------------------------------------
func (popUp *ChooseRemotePopUpModel) Render(m *types.GittiModel) string {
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
//	Render the remove-remote confirmation popup, displaying the remote name,
//	URL, and fetch/push flags so the user can confirm before the remote is
//	permanently deleted from the repository config.
//
// ------------------------------------
func (popUp *RemoveRemoteConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.RemoveRemoteTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.RemoteName)))

	var remoteInfo strings.Builder
	urlLabel := "URL:"
	fetchLabel := i18n.LANGUAGEMAPPING.Fetch
	pushLabel := i18n.LANGUAGEMAPPING.Push
	urlLen := len([]rune(urlLabel))
	fetchLen := len([]rune(fetchLabel))
	pushLen := len([]rune(pushLabel))
	maxLen := max(urlLen, max(fetchLen, pushLen)) + 1 // plus 1 for spacing

	// Render URL with padding
	remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(urlLabel))
	for i := 0; i < maxLen-urlLen; i++ {
		remoteInfo.WriteString(" ")
	}
	remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render(popUp.RemoteUrl))
	remoteInfo.WriteRune('\n')

	// Render Fetch with padding
	remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(fetchLabel))
	for i := 0; i < maxLen-fetchLen; i++ {
		remoteInfo.WriteString(" ")
	}
	if popUp.Fetch {
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render("X"))
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
	} else {
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
		remoteInfo.WriteString(" ")
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
	}
	remoteInfo.WriteRune('\n')

	// Render Push with padding
	remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(pushLabel))
	for i := 0; i < maxLen-pushLen; i++ {
		remoteInfo.WriteString(" ")
	}
	if popUp.Push {
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render("X"))
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
	} else {
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
		remoteInfo.WriteString(" ")
		remoteInfo.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		remoteInfo.String(),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the set-tracking-upstream confirmation popup, showing the current
//	branch name alongside the remote name and URL that will be configured as
//	its tracking upstream.
//
// ------------------------------------
func (popUp *RemoteAsTrackingUpstreamConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.SetRemoteUpstreamTrackingTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(m.CheckOutBranch)))
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(popUp.RemoteName),
		style.NewStyle.Foreground(style.ColorPurpleSoft).Render(popUp.RemoteUrl),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the edit-remote prompt popup, showing two text inputs pre-filled with
//	the existing remote name and URL so the user can modify either or both before
//	submitting the update.
//
// ------------------------------------
func (popUp *EditRemotePromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.NewRemoteNameTextInput.SetWidth(popUpWidth - 6)
	popUp.NewRemoteUrlTextInput.SetWidth(popUpWidth - 6)

	// Rendered content
	newRemoteNameTitle := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.EditRemotePopUpRemoteNameTitle)
	newRemoteNameInputView := utils.PopUpPart(m, &popUp.NewRemoteNameTextInput)
	newRemoteUrlTitle := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.EditRemotePopUpRemoteUrlTitle)
	newRemoteUrlTitleInputView := utils.PopUpPart(m, &popUp.NewRemoteUrlTextInput)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		newRemoteNameTitle,
		newRemoteNameInputView,
		newRemoteUrlTitle,
		newRemoteUrlTitleInputView,
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *AddRemotePromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForAddRemotePromptPopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *ChooseRemotePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseRemotePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *RemoveRemoteConfirmationPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForRemoveRemoteConfirmationPopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *RemoteAsTrackingUpstreamConfirmationPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForRemoteAsTrackingUpstreamConfirmationPopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *EditRemotePromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForEditRemotePromptPopUp), keymap.Close.Hint()}
}
