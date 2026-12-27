package textview

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/utils"
)

// ------------------------------------
//
//	Show a text in a viewport. Every text that scrolls is set here: what git, a file or a hook
//	printed can hold escape sequences, which the terminal must not get and which have no width.
//
// ------------------------------------
func SetText(m *types.GittiModel, text *viewport.Model, content string) {
	text.SetContent(ExpandTabs(utils.KeepColorsOnly(content)))
	refreshSearch(m, text)
}
