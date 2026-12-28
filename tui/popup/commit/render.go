package commit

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
//	Render the git commit popup with message and description text inputs. Once a
//	commit has started, appends a scrollable output viewport below the inputs;
//	adds a spinner line while processing, and colors the viewport border red on
//	error or green on success.
//
// ------------------------------------
func (popUp *GitCommitPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.MessageTextInput.SetWidth(popUpWidth - 6)
	popUp.DescriptionTextAreaInput.SetWidth(popUpWidth - 6)

	// Rendered content
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CommitPopUpMessageTitle)
	inputView := utils.PopUpPart(m, &popUp.MessageTextInput)
	descLabel := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CommitPopUpDescriptionTitle)
	descView := utils.PopUpPart(m, &popUp.DescriptionTextAreaInput)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		inputView,
		descLabel,
		descView,
	)
	if popUp.InitialCommitStarted.Load() {
		logViewPortStyle := style.PanelBorderStyle.
			Width(popUpWidth - 2)
		if popUp.HasError.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorError)
		} else if popUp.ProcessSuccess.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorGreenSoft)
		}
		popUp.GitCommitOutputViewport.SetWidth(popUpWidth - 4)
		logViewPort := logViewPortStyle.Render(utils.PopUpPart(m, &popUp.GitCommitOutputViewport))

		// Show spinner above viewport when processing
		if popUp.IsProcessing.Load() {
			processingText := style.SpinnerStyle.Render(popUp.Spinner.View() + " " + i18n.LANGUAGEMAPPING.CommitPopUpProcessing)
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				inputView,
				descLabel,
				descView,
				"",
				processingText,
				logViewPort,
			)
		} else {
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				inputView,
				descLabel,
				descView,
				logViewPort,
			)
		}
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the git amend-commit popup with pre-filled message and description
//	inputs. Once an amend has started, appends a scrollable output viewport;
//	adds a spinner line while processing, and colors the viewport border red on
//	error or green on success.
//
// ------------------------------------
func (popUp *GitAmendCommitPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.MessageTextInput.SetWidth(popUpWidth - 6)
	popUp.DescriptionTextAreaInput.SetWidth(popUpWidth - 6)

	// Rendered content
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CommitPopUpMessageTitleAmendVersion)
	inputView := utils.PopUpPart(m, &popUp.MessageTextInput)
	descLabel := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CommitPopUpDescriptionTitleAmendVersion)
	descView := utils.PopUpPart(m, &popUp.DescriptionTextAreaInput)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		inputView,
		descLabel,
		descView,
	)
	if popUp.InitialCommitStarted.Load() {
		logViewPortStyle := style.PanelBorderStyle.
			Width(popUpWidth - 2)
		if popUp.HasError.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorError)
		} else if popUp.ProcessSuccess.Load() {
			logViewPortStyle = style.PanelBorderStyle.
				BorderForeground(style.ColorGreenSoft)
		}
		popUp.GitAmendCommitOutputViewport.SetWidth(popUpWidth - 4)
		logViewPort := logViewPortStyle.Render(utils.PopUpPart(m, &popUp.GitAmendCommitOutputViewport))

		// Show spinner above viewport when processing
		if popUp.IsProcessing.Load() {
			processingText := style.SpinnerStyle.Render(popUp.Spinner.View() + " " + i18n.LANGUAGEMAPPING.CommitPopUpProcessing)
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				inputView,
				descLabel,
				descView,
				"",
				processingText,
				logViewPort,
			)
		} else {
			content = lipgloss.JoinVertical(
				lipgloss.Left,
				title,
				inputView,
				descLabel,
				descView,
				logViewPort,
			)
		}
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the reset-latest-commit type selection popup, showing a titled list
//	of soft/hard/mixed reset options for the user to choose from.
//
// ------------------------------------
func (popUp *GitResetLatestCommitTypeOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitResetLatestCommitTypeOptionTitle)
	option.Fit(&popUp.ResetLatestCommitTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.ResetLatestCommitTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the reset-latest-commit confirmation popup, displaying a localized
//	confirmation message that matches the chosen reset type (soft/hard/mixed).
//
// ------------------------------------
func (popUp *GitResetLatestCommitConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	var content string
	switch popUp.GitResetLatestCommitType {
	case git.RESETSOFT:
		content = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetLatestCommitSoftConfirmation)
	case git.RESETHARD:
		content = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetLatestCommitHardConfirmation)
	case git.RESETMIXED:
		content = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetLatestCommitMixedConfirmation)
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the reset-to-selected-commit type selection popup, showing the target
//	commit hash in the title alongside a soft/hard/mixed option list.
//
// ------------------------------------
func (popUp *GitResetToSelectedCommitTypeOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitResetToSelectedCommitTypeOptionTitle, popUp.SelectedCommitHash))
	option.Fit(&popUp.ResetToSelectedCommitTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.ResetToSelectedCommitTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the reset-to-selected-commit confirmation popup, showing the
//	localized message for the chosen reset type with the target commit hash,
//	author, and message displayed below when available.
//
// ------------------------------------
func (popUp *GitResetToSelectedCommitConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	var content string
	var title string
	switch popUp.GitResetToSelectedCommitType {
	case git.RESETSOFT:
		title = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetToSelectedCommitSoftConfirmation)
	case git.RESETHARD:
		title = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetToSelectedCommitHardConfirmation)
	case git.RESETMIXED:
		title = style.NewStyle.Render(i18n.LANGUAGEMAPPING.GitResetToSelectedCommitMixedConfirmation)
	}

	if popUp.CommitInfoAuthor == "" || popUp.CommitInfoMessage == "" {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(popUp.SelectedCommitHash),
		)
	} else {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(popUp.SelectedCommitHash),
			style.NewStyle.Foreground(style.ColorYellowSoft).Render(popUp.CommitInfoAuthor),
			style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.CommitInfoMessage),
		)
	}

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitCommitPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Submit.As(i18n.LANGUAGEMAPPING.HintForCommitPopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *GitAmendCommitPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Submit.As(i18n.LANGUAGEMAPPING.HintForAmendCommitPopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *GitResetLatestCommitTypeOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitResetLatestCommitTypeOptionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitResetLatestCommitConfirmPromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitResetLatestCommitConfirmPromptPopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *GitResetToSelectedCommitTypeOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitResetToSelectedCommitTypeOptionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitResetToSelectedCommitConfirmPromptPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitResetToSelectedCommitConfirmPromptPopUp),
		keymap.Close.Hint(),
	}
}
