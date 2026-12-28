package panel

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle a key while no popup is open: the keys of the focused panel first, then the keys that
//	work in every panel
//
// ------------------------------------
func HandleKey(m *types.GittiModel, key string) tea.Cmd {
	if move, ok := movement.OfKey(key); ok {
		Move(m, m.CurrentSelectedComponent, move)
		return nil
	}
	for _, keys := range KeysOf(m) {
		if action := keys[key]; action != nil {
			return action(m)
		}
	}
	return nil
}

// ------------------------------------
//
//	Return the keys that work now, those of the focused panel before the ones of every panel
//
// ------------------------------------
func KeysOf(m *types.GittiModel) []types.Keys {
	component := m.CurrentSelectedComponent
	if component == constant.DetailComponentPanel || component == constant.DetailComponentPanelTwo {
		return []types.Keys{detailKeys, detailKeysOf(m), everywhereKeys}
	}
	return []types.Keys{listKeys(m, component), everywhereKeys}
}

func listKeys(m *types.GittiModel, component string) types.Keys {
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return branchKeys
		case constant.SHOW_TAG:
			return tagKeys
		case constant.SHOW_REMOTE:
			return remoteKeys
		case constant.SHOW_WORKTREE:
			return worktreeKeys
		}
	case constant.ModifiedFilesComponentPanel:
		return fileKeys
	case constant.CommitLogOrRefLogComponentPanel:
		if m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_REFLOG {
			return reflogKeys
		}
		return commitKeys
	case constant.CommitFilesComponentPanel:
		return commitFileKeys
	case constant.StashComponentPanel:
		return stashKeys
	case constant.LogComponentPanel:
		return logKeys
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
