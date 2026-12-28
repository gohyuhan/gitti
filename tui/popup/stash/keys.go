package stash

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitStashConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitStashConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	return services.StartGitStashOperation(m, popUp.StashOperationType, "", popUp.StashId, popUp.StashMessage)
}

func (popUp *GitStashMessagePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitStashMessagePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	return services.StartGitStashOperation(m, popUp.StashType, popUp.FilePathName, "", popUp.StashMessageInput.Value())
}
