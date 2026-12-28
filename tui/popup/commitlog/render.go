package commitlog

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the cherry-pick operation type selection popup, showing a titled list
//	of action options (pick, edit-and-pick, apply) for the user to choose.
//
// ------------------------------------
func (popUp *GitCherryPickOptionSelectionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.CherryPickOpsSelectionTitle)
	option.Fit(&popUp.CherryPickedOpsOption, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.CherryPickedOpsOption),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the cherry-pick commit selection popup, showing a titled scrollable
//	list of commits from the current branch. Already-selected commits are
//	rendered with a checked box by the delegate.
//
// ------------------------------------
func (popUp *GitCherryPickPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	// we are dividing by 2 because the list is a single string that have 1 \n that break into 2 line
	popUpHeight := max(constant.PopUpGitCherryPickPopUpHeight, int(float64(m.Height)*0.8))
	title := style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.CherryPickTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.CurrentBranchName)))
	popUp.CurrentBranchCherryPickCommitLog.SetWidth(popUpWidth - 4)
	popUp.CurrentBranchCherryPickCommitLog.SetHeight(popUpHeight - 2)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.CurrentBranchCherryPickCommitLog),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Height(popUpHeight).Render(content)
}

// ------------------------------------
//
//	Render the edit-cherry-pick popup, showing a titled list of already-selected
//	commits ordered by the user's selection sequence. The user can remove or
//	reorder commits here before applying the cherry-pick.
//
// ------------------------------------
func (popUp *GitEditCherryPickPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	// we are dividing by 3 because the list is a single string that have 2 \n that break into 3 line
	popUpHeight := max(constant.PopUpGitEditCherryPickPopUpHeight, int(float64(m.Height)*0.8))
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.EditCherryPickTitle)
	popUp.CherryPickedCommitLog.SetWidth(popUpWidth - 4)
	popUp.CherryPickedCommitLog.SetHeight(popUpHeight - 2)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.CherryPickedCommitLog),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Height(popUpHeight).Render(content)
}

// ------------------------------------
//
//	Render the cherry-pick apply confirmation popup, showing a localized
//	confirmation message with the current checkout branch name highlighted.
//
// ------------------------------------
func (popUp *GitCherryPickApplyConfirmPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	confirmMessage := fmt.Sprintf(i18n.LANGUAGEMAPPING.CherryPickApplyConfirmTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(m.CheckOutBranch))
	title := style.TitleStyle.Render(confirmMessage)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the revert-parent selection popup, showing a titled list of parent
//	commits for the target merge commit. Used when the commit has multiple
//	parents and the user must pick which one to revert to.
//
// ------------------------------------
func (popUp *GitRevertParentOptionSelectionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.GitRevertParentOptionSelectionTitle)
	option.Fit(&popUp.GitRevertParentOption, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.GitRevertParentOption),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the git revert confirmation popup, showing a localized message with
//	the target commit hash highlighted, asking the user to confirm the revert.
//
// ------------------------------------
func (popUp *GitRevertConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitRevertConfirmationTitle, style.NewStyle.Foreground(style.ColorYellowWarm).Render(popUp.CommitHash)))
}

func (popUp *GitCherryPickOptionSelectionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitCherryPickOptionSelectionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitCherryPickPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.PickCherryCommit.Hint(),
		keymap.ApplyCherryPicks.Hint(),
		keymap.EditCherryPicks.Hint(),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitEditCherryPickPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.ApplyCherryPicks.Hint(),
		keymap.RemoveCherryPick.Hint(),
		keymap.ClearCherryPicks.Hint(),
		keymap.ChooseCherryPicks.Hint(),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitCherryPickApplyConfirmPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitCherryPickApplyConfirmPopUp),
		keymap.EditCherryPicks.Hint(),
		keymap.ChooseCherryPicks.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *GitRevertParentOptionSelectionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitRevertParentOptionSelectionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *GitRevertConfirmationPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForGitRevertConfirmationPopUp),
		keymap.Close.Hint(),
	}
}
