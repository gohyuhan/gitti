package interaction

import (
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	End the typing of a search or a panel filter, and keep the text or drop it
//
// ------------------------------------
func endQuery(m *types.GittiModel, action keymap.Action) {
	isKept := action == keymap.KeepQuery
	switch {
	case m.IsPanelFiltering.Load():
		filterKey := utils.CurrentPanelFilterKey(m)
		if !isKept && m.PanelFilterQuery[filterKey] != "" {
			delete(m.PanelFilterQuery, filterKey)
			reinitFilteredList(m, filterKey)
		}
		m.IsPanelFiltering.Store(false)
	case isKept:
		textview.KeepSearch(m)
	default:
		textview.EndSearch(m)
	}
}

// ------------------------------------
//
//	Run an action of the focused text: start a search or the marking of lines, show the next or the
//	previous match, or end the search
//
// ------------------------------------
func runInText(m *types.GittiModel, action keymap.Action) {
	text, line := textview.Focused(m)
	switch action {
	case keymap.StartSearch:
		textview.StartSearch(m, text, line)
	case keymap.StartMarking:
		textview.StartWithKeys(m, text, line)
	case keymap.NextMatch:
		textview.NextMatch(m, 1)
	case keymap.PreviousMatch:
		textview.NextMatch(m, -1)
	case keymap.EndSearch:
		textview.EndSearch(m)
	}
}
