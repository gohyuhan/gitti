package textview

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Show a text in a viewport. Every text that scrolls is set here, so that a search in it
//	follows the change.
//
// ------------------------------------
func SetText(m *types.GittiModel, text *viewport.Model, content string) {
	text.SetContent(ExpandTabs(content))
	refreshSearch(m, text)
}
