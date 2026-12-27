package interaction

import (
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle a key while a search is typed: enter ends the typing and esc the search. Every other key
//	is for the input.
//
// ------------------------------------
func handleSearchInput(m *types.GittiModel, msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		textview.KeepSearch(m)
	case "esc":
		textview.EndSearch(m)
	default:
		return textview.UpdateSearch(m, msg)
	}
	return nil
}

// ------------------------------------
//
//	Handle the keys of the search in the focused text: "/" starts one, "n" and "N" show the next and
//	the previous match, and esc ends it. Returns false for a key that is not used.
//
// ------------------------------------
func handleSearchKey(m *types.GittiModel, key string) (isUsed bool) {
	text, line := textview.Focused(m)
	if text == nil {
		return false
	}
	if key == "/" {
		textview.StartSearch(m, text, line)
		return true
	}
	if !textview.HasSearch(m) || m.Search.Text != text {
		return false
	}
	switch key {
	case "n":
		textview.NextMatch(m, 1)
	case "N":
		textview.NextMatch(m, -1)
	case "esc":
		textview.EndSearch(m)
	default:
		return false
	}
	return true
}
