package files

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitDiscardFileLineChangeConfirmPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitDiscardFileLineChangeConfirmPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if m.IsLineEditingState.Load() {
		currentSelectedModifiedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
		var filePathName string
		if currentSelectedModifiedFile != nil {
			filePathName = currentSelectedModifiedFile.(files.GitModifiedFilesItem).NewFilePathname
			services.GitDiscardLineFileChangeService(m, filePathName)
			m.PopUp = nil
		}
	}
	return nil
}
