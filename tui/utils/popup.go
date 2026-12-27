package utils

import (
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the width of a popup, borders included. A narrow window gives it all its columns.
//
// ------------------------------------
func PopUpWidth(m *types.GittiModel) int {
	const widest, readable = 150, 60
	return min(widest, max(m.Width*4/5, min(m.Width, readable)))
}
