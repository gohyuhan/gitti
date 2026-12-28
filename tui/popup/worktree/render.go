package worktree

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the add-new-worktree input popup: a titled worktree-name input followed
//	by a titled optional branch-name input, both resized to the current popup width.
//
// ------------------------------------
func (popUp *WorktreeAddNewWorktreePopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.WorktreeNameTextInput.SetWidth(popUpWidth - 6)
	popUp.WorktreeBranchNameTextInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.AddNewWorktreeTitle),
		utils.PopUpPart(m, &popUp.WorktreeNameTextInput),
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.NewWorktreeBranchTitle),
		utils.PopUpPart(m, &popUp.WorktreeBranchNameTextInput),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the lock-reason input popup: a title showing the target worktree path
//	followed by the optional lock-reason input, resized to the current popup width.
//
// ------------------------------------
func (popUp *WorktreeLockReasonInputPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.WorktreeLockReasonTextInput.SetWidth(popUpWidth - 6)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		style.TitleStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.WorktreeLockReasonTitle, popUp.WorktreePath)),
		utils.PopUpPart(m, &popUp.WorktreeLockReasonTextInput),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

// ------------------------------------
//
//	Render the remove-worktree confirmation popup: a confirmation prompt followed
//	by the target worktree path, resized to the current popup width.
//
// ------------------------------------
func (popUp *WorktreeRemoveWorktreeConfirmationPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		style.TitleStyle.Render(i18n.LANGUAGEMAPPING.WorktreeRemoveConfirmation),
		style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(fmt.Sprintf("[%s]", popUp.WorktreePath)),
	)
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *WorktreeAddNewWorktreePopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForWorktreeAddNewWorktreePopUp),
		keymap.NextInput.Hint(),
		keymap.PreviousInput.Hint(),
		keymap.Close.Hint(),
	}
}

func (popUp *WorktreeLockReasonInputPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForWorktreeLockReasonInputPopUp),
		keymap.Close.Hint(),
	}
}

func (popUp *WorktreeRemoveWorktreeConfirmationPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForWorktreeRemoveConfirmationPopUp),
		keymap.Close.Hint(),
	}
}
