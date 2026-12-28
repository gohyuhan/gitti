package branch

import (
	"fmt"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
	coreutils "github.com/gohyuhan/gitti/utils"

	"charm.land/lipgloss/v2"
)

// ------------------------------------
//
//	Render the new-branch type selection popup, showing a list of creation
//	options: create only, create-and-switch, create-based-on-remote-input, and
//	create-based-on-remote-selection.
//
// ------------------------------------
func (popUp *ChooseNewBranchTypeOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseNewBranchTypeTitle)
	option.Fit(&popUp.NewBranchTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.NewBranchTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the new-branch name input popup with a focused text input. Appends an
//	inline warning if the current input value is not a valid branch name.
//
// ------------------------------------
func (popUp *CreateNewBranchPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	titleText := i18n.LANGUAGEMAPPING.CreateNewBranchTitle
	if popUp.CreateType == git.RENAMEBRANCH {
		titleText = fmt.Sprintf(i18n.LANGUAGEMAPPING.RenameBranchTitle, popUp.OldBranchName)
	} else if popUp.CreateType == git.NEWBRANCHBASEDONTAG {
		titleText = fmt.Sprintf(i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnTagTitle, popUp.BasedOnTagName)
	}
	title := style.TitleStyle.Render(titleText)
	popUp.NewBranchNameInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.NewBranchNameInput),
	)
	modifiedBranchName, isValid := api.IsBranchNameValid(popUp.NewBranchNameInput.Value())
	if !isValid {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.NewBranchNameInput),
			style.BranchInvalidWarningStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.NewBranchInvalidWarning, modifiedBranchName)),
		)
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the switch-branch type selection popup, showing a titled list of
//	switch options (switch clean, switch-with-changes) for the target branch.
//
// ------------------------------------
func (popUp *ChooseSwitchBranchTypePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.ChooseSwitchBranchTypeTitle, popUp.BranchName))
	option.Fit(&popUp.SwitchTypeOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.SwitchTypeOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the branch-deletion confirmation popup, showing the localized prompt
//	with the target branch name highlighted in yellow.
//
// ------------------------------------
func (popUp *GitDeleteBranchConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	deleteConfirmationPrompt := fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDeleteBranchComfirmPrompt, style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.BranchName))

	result := i18n.LANGUAGEMAPPING.GitDeleteBranchLosesNothing
	resultStyle := style.NewStyle.Foreground(style.ColorError)
	switch {
	case !popUp.IsCounted:
		result, resultStyle = i18n.LANGUAGEMAPPING.GitDeleteBranchCounting, style.NewStyle.Faint(true)
	case popUp.CountError != nil:
		reason := coreutils.EscapeControlCharacters(popUp.CountError.Error())
		result = fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDeleteBranchCountFailed, reason)
	case popUp.CommitsOnlyOnBranch > 0:
		result = fmt.Sprintf(i18n.LANGUAGEMAPPING.GitDeleteBranchLosesCommits, popUp.CommitsOnlyOnBranch)
	default:
		resultStyle = style.NewStyle.Faint(true)
	}
	deleteConfirmationPrompt += "\n\n" + resultStyle.Render(result)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(deleteConfirmationPrompt)
}

// ------------------------------------
//
//	Render the create-branch-from-remote input popup, showing the remote origin
//	and a focused branch-name text input. Appends an inline warning if the
//	current input value is not a valid branch name.
//
// ------------------------------------
func (popUp *CreateBranchBasedOnRemotePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnRemoteUserInputTitle)
	popUp.RemoteBranchNameInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		i18n.LANGUAGEMAPPING.RemoteOriginTitle,
		fmt.Sprintf(" %s", popUp.RemoteOrigin),
		i18n.LANGUAGEMAPPING.EnterRemoteBranchTitle,
		utils.PopUpPart(m, &popUp.RemoteBranchNameInput),
	)
	modifiedBranchName, isValid := api.IsBranchNameValid(popUp.RemoteBranchNameInput.Value())
	if !isValid {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			i18n.LANGUAGEMAPPING.RemoteOriginTitle,
			fmt.Sprintf(" %s", popUp.RemoteOrigin),
			i18n.LANGUAGEMAPPING.EnterRemoteBranchTitle,
			utils.PopUpPart(m, &popUp.RemoteBranchNameInput),
			style.BranchInvalidWarningStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.NewBranchInvalidWarning, modifiedBranchName)),
		)
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the remote-branch selection popup, showing a titled list of all
//	remote branches the user can choose to track locally.
//
// ------------------------------------
func (popUp *ChooseRemoteBranchOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseRemoteBranchOptionTitle)
	popUp.RemoteBranchOptionList.SetWidth(popUpWidth - 4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.RemoteBranchOptionList),
		utils.ListCounterWithFilterInput(&popUp.RemoteBranchOptionList, &popUp.FilteringInput, popUpWidth),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the branch-selection popup for git merge. Shows two bordered panels:
//	the top panel lists available (unselected) branches, the bottom panel lists
//	already-selected branches. The active panel is highlighted with a selected
//	border; the inactive panel uses the default panel border.
//
// ------------------------------------
func (popUp *ChooseBranchOptionForMergePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	branchOptionTitle := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.ChooseBranchOptionForGitMergeTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(m.CheckOutBranch)))
	selectedBranchOptionTitle := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.SelectedBranchOptionForGitMergeTitle)
	popUp.BranchOptionList.SetWidth(popUpWidth - 4)
	popUp.SelectedBranchList.SetWidth(popUpWidth - 4)

	var branchOptionListView, selectedBranchList string
	borderWidth := popUpWidth - 2

	if popUp.BranchOptionSectionSelected.Load() {
		branchOptionListView = style.SelectedBorderStyle.Width(borderWidth).Render(utils.PopUpPart(m, &popUp.BranchOptionList))
		selectedBranchList = style.PanelBorderStyle.Width(borderWidth).Render(utils.PopUpPart(m, &popUp.SelectedBranchList))
	} else if popUp.SelectedBranchSectionSelected.Load() {
		branchOptionListView = style.PanelBorderStyle.Width(borderWidth).Render(utils.PopUpPart(m, &popUp.BranchOptionList))
		selectedBranchList = style.SelectedBorderStyle.Width(borderWidth).Render(utils.PopUpPart(m, &popUp.SelectedBranchList))
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		branchOptionTitle,
		branchOptionListView,
		selectedBranchOptionTitle,
		selectedBranchList,
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *ChooseNewBranchTypeOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseNewBranchTypePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *CreateNewBranchPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForCreateNewBranchPopUp), keymap.Close.Hint()}
}

func (popUp *ChooseSwitchBranchTypePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseSwitchBranchTypePopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitDeleteBranchConfirmPromptPopUpModel) Hints() []keymap.Hint {
	if !popUp.IsCounted {
		return []keymap.Hint{keymap.Close.Hint()}
	}
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitDeleteBranchConfirmPromptPopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *CreateBranchBasedOnRemotePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForCreateBranchBasedOnRemotePopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *ChooseRemoteBranchOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseRemoteBranchOptionPopUp),
		{Label: i18n.LANGUAGEMAPPING.HintTypeBranchFilter},
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *ChooseBranchOptionForMergePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.PickBranch.Hint(),
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForChooseBranchOptionForMergePopUp),
		{Actions: []keymap.Action{keymap.NextBranchList, keymap.PreviousBranchList}},
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
