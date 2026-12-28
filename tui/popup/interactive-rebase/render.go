package interactiverebase

import (
	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the interactive rebase operation type selection popup, showing a
//	titled list of options (fixup/squash, reword, drop) for the user to choose.
//
// ------------------------------------
func (popUp *InteractiveRebaseOptionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.ChooseInteractiveRebaseOption)
	option.Fit(&popUp.InteractiveRebaseOptionList, popUpWidth-4, m.Height-lipgloss.Height(title)-4)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		utils.PopUpPart(m, &popUp.InteractiveRebaseOptionList),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// *************************************************************************************
//                        INTERACTIVE REBASE - FIXUP / SQUASH
// *************************************************************************************

// ------------------------------------
//
//	Render the split-pane fixup/squash commit selection popup. The left pane
//	shows the commit list and the right pane shows a preview of the selected
//	commits. The active pane is highlighted with the selected border style.
//
// ------------------------------------
func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := int(float64(m.Width) * 0.9)
	innerWidth := popUpWidth - 2
	listWidth := int(float64(innerWidth) * 0.65)
	vpWidth := innerWidth - listWidth
	height := int(float64(m.Height)*0.8) - 2

	popUp.CommitList.SetWidth(listWidth - 2)
	popUp.CommitFixupSquashViewport.SetWidth(vpWidth - 2)
	popUp.CommitList.SetHeight(height)
	popUp.CommitFixupSquashViewport.SetHeight(height)

	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquash)

	var commitSelectionView string
	var commitViewportView string

	if popUp.IsCommitListSelected && !popUp.IsCommitFixupSquashViewportSelected {
		commitSelectionView = style.SelectedBorderStyle.Width(listWidth).Render(utils.PopUpPart(m, &popUp.CommitList))
		commitViewportView = style.PanelBorderStyle.Width(vpWidth).Render(utils.PopUpPart(m, &popUp.CommitFixupSquashViewport))
	} else if !popUp.IsCommitListSelected && popUp.IsCommitFixupSquashViewportSelected {
		commitSelectionView = style.PanelBorderStyle.Width(listWidth).Render(utils.PopUpPart(m, &popUp.CommitList))
		commitViewportView = style.SelectedBorderStyle.Width(vpWidth).Render(utils.PopUpPart(m, &popUp.CommitFixupSquashViewport))
	}

	innerContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		commitSelectionView,
		commitViewportView,
	)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		innerContent,
		style.NewStyle.Faint(true).Render(i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashWarning),
	)

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the fixup/squash commit message editing popup, showing a message text
//	input and a description textarea pre-filled with the combined commit message
//	from all selected commits.
//
// ------------------------------------
func (popUp *InteractiveRebaseFixupSquashCommitPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.MessageTextInput.SetWidth(popUpWidth - 6)
	popUp.DescriptionTextAreaInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashCommitMessageTitle),
		utils.PopUpPart(m, &popUp.MessageTextInput),
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashCommitDescriptionTitle),
		utils.PopUpPart(m, &popUp.DescriptionTextAreaInput),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// *************************************************************************************
//
//	INTERACTIVE REBASE - REWORD
//
// *************************************************************************************

// ------------------------------------
//
//	Render the reword commit selection popup, showing a titled list of commits.
//	If a selection validation error is present, it is rendered below the list;
//	otherwise the reword warning hint is shown.
//
// ------------------------------------
func (popUp *InteractiveRebaseRewordSelectionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := int(float64(m.Width) * 0.9)
	listWidth := popUpWidth - 2
	height := int(float64(m.Height)*0.8) - 2

	popUp.CommitList.SetWidth(listWidth)
	popUp.CommitList.SetHeight(height)

	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseReword)

	var content string
	if popUp.SelectionError != nil {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.CommitList),
			style.NewStyle.Foreground(style.ColorError).Render(popUp.SelectionError.Error()),
		)
	} else {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.CommitList),
			style.NewStyle.Faint(true).Render(i18n.LANGUAGEMAPPING.InteractiveRebaseRewordWarning),
		)
	}

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the reword commit message editing popup, showing a message text input
//	and a description textarea pre-filled with the selected commit's existing message.
//
// ------------------------------------
func (popUp *InteractiveRebaseRewordCommitPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.MessageTextInput.SetWidth(popUpWidth - 6)
	popUp.DescriptionTextAreaInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseRewordCommitMessageTitle),
		utils.PopUpPart(m, &popUp.MessageTextInput),
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseRewordCommitDescriptionTitle),
		utils.PopUpPart(m, &popUp.DescriptionTextAreaInput),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// *************************************************************************************
//
//	INTERACTIVE REBASE - DROP
//
// *************************************************************************************

// ------------------------------------
//
//	Render the drop commit selection popup with a scrollable commit list,
//	selection state, and inline validation error or warning message
//
// ------------------------------------
func (popUp *InteractiveRebaseDropSelectionPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := int(float64(m.Width) * 0.9)
	listWidth := popUpWidth - 2
	height := int(float64(m.Height)*0.8) - 2

	popUp.CommitList.SetWidth(listWidth)
	popUp.CommitList.SetHeight(height)

	title := style.TitleStyle.Render(i18n.LANGUAGEMAPPING.InteractiveRebaseDrop)

	var content string
	if popUp.SelectionError != nil {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.CommitList),
			style.NewStyle.Foreground(style.ColorError).Render(popUp.SelectionError.Error()),
		)
	} else {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			utils.PopUpPart(m, &popUp.CommitList),
			style.NewStyle.Faint(true).Render(i18n.LANGUAGEMAPPING.InteractiveRebaseDropWarning),
		)
	}

	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *InteractiveRebaseOptionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseOptionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.PickCommit.Hint(),
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseFixupSquashSelectionPopUp),
		{Actions: []keymap.Action{keymap.ShowCommitList, keymap.ShowCommitDetails}},
		keymap.UpDown,
		keymap.LeftRight,
		keymap.Close.Hint(),
	}
}

func (popUp *InteractiveRebaseFixupSquashCommitPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Submit.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseFixupSquashCommitPopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *InteractiveRebaseRewordSelectionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseRewordSelectionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}

func (popUp *InteractiveRebaseRewordCommitPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Submit.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseRewordCommitPopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.PickCommit.Hint(),
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForInteractiveRebaseDropSelectionPopUp),
		keymap.UpDown,
		keymap.Close.Hint(),
	}
}
