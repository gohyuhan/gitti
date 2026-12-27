package resolve

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *GitResolveConflictOptionPopUpModel) Keys() types.Keys {
	return types.Keys{"enter": popUp.confirm}
}

func (popUp *GitResolveConflictOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedResolveItem := popUp.ResolveConflictOptionList.SelectedItem()
	if selectedResolveItem == nil {
		return nil
	}
	selectedResolveType := selectedResolveItem.(GitResolveConflictOptionItem)
	services.GitResolveConflictService(m, popUp.FilePathName, selectedResolveType.ResolveType)
	m.PopUp = nil
	return nil
}
