package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// mark is an escape sequence without a meaning, which has no width. Every part of a popup starts
// with an even number and ends with the odd one after it.
var mark = regexp.MustCompile("\x1b\\[(\\d+)z")

// ------------------------------------
//
//	Render a part of the open popup that the user can act on: an input, a list, or a text that
//	scrolls. Its place on the screen is known after the popup is drawn.
//
// ------------------------------------
func PopUpPart(m *types.GittiModel, part types.PopUpPartView) string {
	if fit := m.PopUpFit; fit.Part == part {
		part.(types.SizedPart).SetHeight(fit.Height)
	}
	if input, ok := part.(*textinput.Model); ok {
		input.SetCursor(input.Position()) // cuts the text to the width that was set
	}
	start := 2 * len(m.PopUpParts)
	m.PopUpParts = append(m.PopUpParts, types.PopUpPart{View: part})

	var view string
	if text, ok := part.(*viewport.Model); ok {
		view = textview.View(m, text)
	} else {
		view = part.View()
	}
	width := 0
	for line := range strings.Lines(view) {
		width = max(width, ansi.StringWidth(strings.TrimSuffix(line, "\n")))
	}
	lastLine := view[strings.LastIndexByte(view, '\n')+1:]
	return fmt.Sprintf("\x1b[%dz%s%s\x1b[%dz", start, view, strings.Repeat(" ", width-ansi.StringWidth(lastLine)), start+1)
}

// ------------------------------------
//
//	Return the lines of a drawn popup without the marks, and set the places of its parts inside it
//
// ------------------------------------
func PlacePopUpParts(m *types.GittiModel, popUp string) []string {
	lines := strings.Split(popUp, "\n")
	for y, line := range lines {
		if !strings.Contains(line, "z") {
			continue
		}
		for _, found := range mark.FindAllStringSubmatchIndex(line, -1) {
			number, _ := strconv.Atoi(line[found[2]:found[3]])
			if number/2 >= len(m.PopUpParts) {
				continue
			}
			place := &m.PopUpParts[number/2].Place
			x := ansi.StringWidth(line[:found[0]])
			if number%2 == 0 {
				place.X, place.Y = x, y
			} else {
				place.Width, place.Height = x-place.X, y-place.Y+1
			}
		}
		lines[y] = mark.ReplaceAllString(line, "")
	}
	return lines
}
