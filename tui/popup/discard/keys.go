package discard

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitDiscardTypeOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitDiscardTypeOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedDiscardItem := popUp.DiscardTypeOptionList.SelectedItem()
	if selectedDiscardItem == nil {
		return nil
	}
	selectedOption := selectedDiscardItem.(GitDiscardTypeOptionItem)
	InitGitDiscardConfirmPromptPopUpModel(m, popUp.FileDisplayName, popUp.FilePathName, selectedOption.DiscardType)
	return nil
}

func (popUp *GitDiscardConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitDiscardConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if popUp.DiscardType == git.DISCARDCOMMITFILE {
		services.DiscardCommitFileService(m, popUp.CommitHash, popUp.FilePathName, popUp.OldFilePathName)
	} else {
		services.GitDiscardFileChangesService(m, popUp.FilePathName, popUp.DiscardType)
	}
	m.PopUp = nil
	return nil
}
