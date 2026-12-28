package panel

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/types"
)

// panelActions are the actions of the panels.
var panelActions = []types.Actions{
	branchActions, tagActions, remoteActions, worktreeActions, fileActions, commitActions, reflogActions,
	commitFileActions, stashActions, logActions, detailActions, everywhereActions,
}

// ------------------------------------
//
//	Run an action of the panels
//
// ------------------------------------
func Run(m *types.GittiModel, action keymap.Action) tea.Cmd {
	for _, actions := range panelActions {
		if run := actions[action]; run != nil {
			return run(m)
		}
	}
	return nil
}

func selected[T list.Item](l *list.Model) (T, bool) {
	item, ok := l.SelectedItem().(T)
	return item, ok
}

// ------------------------------------
//
//	Return an action that shows the details of the selected row on the whole right side
//
// ------------------------------------
func openDetail(component string, items func(m *types.GittiModel) *list.Model) func(m *types.GittiModel) tea.Cmd {
	return func(m *types.GittiModel) tea.Cmd {
		if len(items(m).Items()) > 0 {
			m.CurrentSelectedComponent = constant.DetailComponentPanel
			m.DetailPanelParentComponent = component
		}
		return nil
	}
}
