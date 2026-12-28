// Package mode tells which modes of the keymap are active, and so what a key does now. Key presses,
// the hint line and the help all ask here.
package mode

import (
	"slices"
	"strings"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the active modes. When several of them use a key, the first one wins.
//
// ------------------------------------
func Active(m *types.GittiModel) []keymap.Mode {
	if isTypingQuery(m) {
		return []keymap.Mode{keymap.QueryMode}
	}
	if m.IsTyping() {
		return append(popUpModes(m), keymap.InputMode, keymap.NavigationMode)
	}

	var modes []keymap.Mode
	if IsMarking(m) {
		modes = append(modes, keymap.MarkingMode, keymap.NavigationMode)
	}
	if text, _ := textview.Focused(m); text != nil {
		if textview.HasSearch(m) && m.Search.Text == text {
			modes = append(modes, keymap.SearchResultsMode)
		}
		modes = append(modes, keymap.TextMode)
	}
	if m.PopUp != nil {
		modes = append(modes, popUpModes(m)...)
	} else {
		modes = append(modes, panelModes(m)...)
	}
	return append(modes, keymap.EverywhereMode, keymap.NavigationMode)
}

// ------------------------------------
//
//	Report whether the user marks lines of a text with the keys
//
// ------------------------------------
func IsMarking(m *types.GittiModel) bool {
	return m.Selection.State == types.SelectionByKeys && textview.HasSelection(m)
}

func isTypingQuery(m *types.GittiModel) bool {
	return m.IsPanelFiltering.Load() || textview.IsTypingSearch(m)
}

func popUpModes(m *types.GittiModel) []keymap.Mode {
	actions := m.PopUp.Actions()
	var modes []keymap.Mode
	for _, mode := range keymap.PopUpModes {
		if slices.ContainsFunc(keymap.ActionsOf(mode), func(action keymap.Action) bool { return actions[action] != nil }) {
			modes = append(modes, mode)
		}
	}
	return append(modes, keymap.PopupMode)
}

func panelModes(m *types.GittiModel) []keymap.Mode {
	if !isInDetails(m) {
		if mode := listMode(m, m.CurrentSelectedComponent); mode != "" {
			return []keymap.Mode{mode}
		}
		return nil
	}
	modes := []keymap.Mode{keymap.DetailsMode}
	if m.IsLineEditingState.Load() {
		modes = []keymap.Mode{keymap.LineEditingMode, keymap.DetailsMode}
	}
	if parent := listMode(m, m.DetailPanelParentComponent); parent != "" {
		modes = append(modes, parent)
	}
	return modes
}

func isInDetails(m *types.GittiModel) bool {
	return m.CurrentSelectedComponent == constant.DetailComponentPanel || m.CurrentSelectedComponent == constant.DetailComponentPanelTwo
}

// ------------------------------------
//
//	Return the mode of a panel, or "" when the panel has no keys of its own
//
// ------------------------------------
func listMode(m *types.GittiModel, component string) keymap.Mode {
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return keymap.BranchesMode
		case constant.SHOW_TAG:
			return keymap.TagsMode
		case constant.SHOW_REMOTE:
			return keymap.RemotesMode
		case constant.SHOW_WORKTREE:
			return keymap.WorktreesMode
		}
	case constant.ModifiedFilesComponentPanel:
		return keymap.FilesMode
	case constant.CommitLogOrRefLogComponentPanel:
		if m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_REFLOG {
			return keymap.ReflogMode
		}
		return keymap.CommitsMode
	case constant.CommitFilesComponentPanel:
		return keymap.CommitFilesMode
	case constant.StashComponentPanel:
		return keymap.StashesMode
	case constant.LogComponentPanel:
		return keymap.LogMode
	}
	return ""
}

// ------------------------------------
//
//	Return what a key does now and the mode it belongs to, or "" when it does nothing. A key that
//	types a character does nothing while the user types.
//
// ------------------------------------
func Resolve(keys *keymap.Keymap, m *types.GittiModel, key string) (keymap.Mode, keymap.Action) {
	return resolveIn(Active(m), keys, m, key)
}

func resolveIn(modes []keymap.Mode, keys *keymap.Keymap, m *types.GittiModel, key string) (keymap.Mode, keymap.Action) {
	if keymap.IsPrintable(key) && (isTypingQuery(m) || m.IsTyping()) {
		return "", ""
	}
	for _, mode := range modes {
		if action := keys.Action(mode, key); action != "" && IsAvailable(m, modes, mode, action) {
			return mode, action
		}
	}
	return "", ""
}

// ------------------------------------
//
//	Report whether an action of one of the active modes can run now. The key of an action that cannot
//	run is free for the modes after it.
//
// ------------------------------------
func IsAvailable(m *types.GittiModel, active []keymap.Mode, mode keymap.Mode, action keymap.Action) bool {
	switch {
	case mode == keymap.PopupMode || slices.Contains(keymap.PopUpModes, mode):
		return action == keymap.Close || m.PopUp.Actions()[action] != nil
	case mode == keymap.NavigationMode && m.IsTyping():
		if _, isFilter := m.PopUp.(types.FilterPopUp); !isFilter {
			return false
		}
	}
	return keymap.WorksIn(active, mode, action)
}

// ------------------------------------
//
//	Return the keys that run an action now, the user's own first
//
// ------------------------------------
func Keys(m *types.GittiModel, action keymap.Action) []string {
	return keysIn(Active(m), m, action)
}

func keysIn(modes []keymap.Mode, m *types.GittiModel, action keymap.Action) []string {
	var keys []string
	for _, mode := range modes {
		for _, key := range keymap.Current.Keys(mode, action) {
			if _, runs := resolveIn(modes, keymap.Current, m, key); runs == action && !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
	}
	return keys
}

// ------------------------------------
//
//	Return hints as text, each with the first key of its actions and its label: "[p] push". A hint
//	whose actions have no key now is left out.
//
// ------------------------------------
func HintTexts(m *types.GittiModel, hints []keymap.Hint) []string {
	modes := Active(m)
	texts := make([]string, 0, len(hints))
	for _, hint := range hints {
		if len(hint.Actions) == 0 {
			texts = append(texts, hint.Label)
			continue
		}
		var shown []string
		for _, action := range hint.Actions {
			if keys := keysIn(modes, m, action); len(keys) > 0 {
				shown = append(shown, keymap.Show(keys[0]))
			}
		}
		if len(shown) == 0 {
			continue
		}
		label := hint.Label
		if label == "" {
			label = i18n.LANGUAGEMAPPING.Actions[string(hint.Actions[0])].Hint
		}
		texts = append(texts, "["+strings.Join(shown, "/")+"] "+label)
	}
	return texts
}
