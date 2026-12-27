package popup

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

const selectionMark = "❯"

// ------------------------------------
//
//	Draw the open popup for a room of width x height cells. A popup that is too high first shows
//	fewer rows of its longest list or text. If that is not enough, only the rows around the part
//	with the focus are shown.
//
// ------------------------------------
func Fit(m *types.GittiModel, width int, height int) (lines []string) {
	fit := &m.PopUpFit
	textRow := -1
	if part, ok := fit.Part.(types.SizedPart); ok {
		if text, ok := part.(*viewport.Model); ok {
			textRow = text.YOffset()
		}
		if part.Height() == fit.Height {
			part.SetHeight(fit.FullHeight)
		}
	}
	shrunk := fit.Part
	fit.Part = nil

	draw := func() {
		m.PopUpParts = m.PopUpParts[:0]
		lines = utils.PlacePopUpParts(m, RenderPopUpComponent(m))
	}
	draw()
	if excess := len(lines) - height; excess > 0 {
		if part := longestPart(m.PopUpParts); part != nil {
			full := part.Height()
			fit.Part, fit.FullHeight, fit.Height = part, full, max(1, full-excess)
			if text, ok := part.(*viewport.Model); ok && shrunk == fit.Part {
				text.SetYOffset(textRow)
			}
			draw()
		}
	}
	if endScrollsPastText(m.PopUpParts) {
		draw()
	}

	lines = cropRows(m, lines, height)
	for i, line := range lines {
		if ansi.StringWidth(line) > width {
			lines[i] = ansi.Truncate(line, width, "")
		}
	}
	return lines
}

func longestPart(parts []types.PopUpPart) types.SizedPart {
	var longest types.SizedPart
	for _, part := range parts {
		switch part.View.(type) {
		case *list.Model, *viewport.Model:
			if sized := part.View.(types.SizedPart); longest == nil || sized.Height() > longest.Height() {
				longest = sized
			}
		}
	}
	return longest
}

// ------------------------------------
//
//	Scroll the texts back that are scrolled past their end since they got more rows or columns.
//	Returns whether there was one.
//
// ------------------------------------
func endScrollsPastText(parts []types.PopUpPart) bool {
	isScrolled := false
	for _, part := range parts {
		if text, ok := part.View.(*viewport.Model); ok {
			row := text.YOffset()
			text.SetYOffset(row)
			isScrolled = isScrolled || text.YOffset() != row
		}
	}
	return isScrolled
}

// ------------------------------------
//
//	Keep the borders of a popup and as many rows between them as fit, around the part with the
//	focus. A popup that is only a text shows the rows that the user scrolled to.
//
// ------------------------------------
func cropRows(m *types.GittiModel, lines []string, height int) []string {
	fit := &m.PopUpFit
	if fit.TextOf != m.PopUpModel {
		fit.TextOf, fit.TextRow = m.PopUpModel, 0
	}
	if len(lines) <= height || height < 3 {
		fit.TextRow = 0
		return lines[:min(len(lines), max(0, height))]
	}
	rows, visible := lines[1:len(lines)-1], height-2
	first := min(fit.TextRow, len(rows)-visible)
	if top, bottom, ok := focusedRows(m, lines); ok {
		first = max(0, min(bottom-visible, top-1))
	}
	fit.TextRow = first
	for i := range m.PopUpParts {
		hideRows(&m.PopUpParts[i], first, visible)
	}
	return slices.Concat(lines[:1], rows[first:first+visible], lines[len(lines)-1:])
}

// ------------------------------------
//
//	Move a part up by the first rows that are gone above it, and cut it to the visible rows
//
// ------------------------------------
func hideRows(part *types.PopUpPart, first int, visible int) {
	top, bottom := part.Place.Y-first, part.Place.Y-first+part.Place.Height
	part.Place.Y = max(1, top)
	part.Place.Height = max(0, min(bottom, visible+1)-part.Place.Y)
	part.HiddenRows = part.Place.Y - top
}

// ------------------------------------
//
//	Return the first row of the part with the focus and the row below it. For a list, it is the
//	selected item.
//
// ------------------------------------
func focusedRows(m *types.GittiModel, lines []string) (top int, bottom int, ok bool) {
	for _, part := range m.PopUpParts {
		if part.Place.Height == 0 {
			continue
		}
		top, bottom = part.Place.Y, part.Place.Y+part.Place.Height
		switch view := part.View.(type) {
		case *textinput.Model:
			if view.Focused() {
				return top, bottom, true
			}
		case *textarea.Model:
			if view.Focused() {
				row := top + min(view.Line(), part.Place.Height-1)
				return row, row + 1, true
			}
		case *list.Model:
			if popUp, isList := m.PopUpModel.(types.ListPopUp); isList && popUp.FocusedList() == view {
				for row := top; row < bottom; row++ {
					if strings.Contains(ansi.Cut(lines[row], part.Place.X, part.Place.X+3), selectionMark) {
						return row, min(bottom, row+2), true
					}
				}
				return top, bottom, true
			}
		case *viewport.Model:
			if popUp, isText := m.PopUpModel.(types.ViewportPopUp); isText && popUp.FocusedViewport() == view {
				return top, bottom, true
			}
		}
	}
	return 0, 0, false
}
