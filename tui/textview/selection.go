// Package textview marks, copies and searches parts of the texts that scroll: the details, the log
// and the texts of popups.
package textview

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/utils"
)

// rowStart is the cell of a text that is drawn at the left of a row
type rowStart = types.TextPosition

// ------------------------------------
//
//	Return where each visible row of a text starts. A long line fills several rows of a text that
//	wraps its lines.
//
// ------------------------------------
func visibleRows(text *viewport.Model) []rowStart {
	var rows []rowStart
	if !text.SoftWrap {
		for line := text.YOffset(); line < min(text.TotalLineCount(), text.YOffset()+text.Height()); line++ {
			rows = append(rows, rowStart{Line: line, Column: text.XOffset()})
		}
		return rows
	}
	width, first, end := max(1, text.Width()), text.YOffset(), text.YOffset()+text.Height()
	line, row := 0, 0
	for content := range strings.SplitSeq(text.GetContent(), "\n") {
		if row >= end {
			break
		}
		lineRows := 1
		if len(content) > width { // no text is wider than its bytes
			lineRows = max(1, (ansi.StringWidth(content)+width-1)/width)
		}
		for i := max(0, first-row); i < min(lineRows, end-row); i++ {
			rows = append(rows, rowStart{Line: line, Column: i * width})
		}
		row += lineRows
		line++
	}
	return rows
}

// ------------------------------------
//
//	Return the cell of a text under column x and row y of its view, or the nearest one
//
// ------------------------------------
func positionAt(text *viewport.Model, x int, y int) types.TextPosition {
	rows := visibleRows(text)
	if len(rows) == 0 {
		return types.TextPosition{}
	}
	row := rows[max(0, min(y, len(rows)-1))]
	row.Column += max(0, min(x, text.Width()-1))
	return row
}

// ------------------------------------
//
//	Report whether a part of a visible text is marked, or is being marked
//
// ------------------------------------
func HasSelection(m *types.GittiModel) bool {
	return m.Selection.State > types.SelectionPressed && m.Selection.PopUp == openPopUp(m)
}

func openPopUp(m *types.GittiModel) any {
	if m.PopUp != nil {
		return m.PopUp
	}
	return nil
}

// ------------------------------------
//
//	Remember where the mouse button went down in a text that is drawn at left and top. The marking
//	starts when the mouse moves.
//
// ------------------------------------
func Press(m *types.GittiModel, text *viewport.Model, left int, top int, x int, y int) {
	position := positionAt(text, x-left, y-top)
	m.Selection = types.Selection{
		Text: text, PopUp: openPopUp(m), State: types.SelectionPressed,
		Anchor: position, End: position, Left: left, Top: top,
	}
}

// ------------------------------------
//
//	Mark the text up to the mouse. The text scrolls while the mouse is above or below it.
//
// ------------------------------------
func Drag(m *types.GittiModel, x int, y int) {
	selection := &m.Selection
	if selection.State != types.SelectionPressed && selection.State != types.SelectionDragged || selection.PopUp != openPopUp(m) {
		return
	}
	switch row := y - selection.Top; {
	case row < 0:
		selection.Text.ScrollUp(1)
	case row >= selection.Text.Height():
		selection.Text.ScrollDown(1)
	}
	selection.End = positionAt(selection.Text, x-selection.Left, y-selection.Top)
	if selection.End != selection.Anchor {
		selection.State = types.SelectionDragged
	}
}

// ------------------------------------
//
//	Start to mark whole lines with the keys, from a line on
//
// ------------------------------------
func StartWithKeys(m *types.GittiModel, text *viewport.Model, line int) {
	position := types.TextPosition{Line: line}
	m.Selection = types.Selection{
		Text: text, PopUp: openPopUp(m), State: types.SelectionByKeys,
		Anchor: position, End: position, WholeLines: true,
	}
}

// ------------------------------------
//
//	Move the last marked line, and scroll it into view. move gets the line, the number of lines and
//	the number of visible rows, and returns the new line.
//
// ------------------------------------
func MoveEnd(m *types.GittiModel, move func(line int, lines int, visibleRows int) int) {
	selection := &m.Selection
	text := selection.Text
	selection.End.Line = move(selection.End.Line, lineCount(text), text.Height())
	showLine(text, selection.End.Line)
}

func lineCount(text *viewport.Model) int {
	if text.SoftWrap {
		return 1 + strings.Count(text.GetContent(), "\n")
	}
	return text.TotalLineCount()
}

// ------------------------------------
//
//	Scroll the start of a line into view
//
// ------------------------------------
func showLine(text *viewport.Model, line int) {
	row := line
	if text.SoftWrap {
		row = 0
		for content := range strings.SplitSeq(text.GetContent(), "\n") {
			if line == 0 {
				break
			}
			row += max(1, (ansi.StringWidth(content)+text.Width()-1)/max(1, text.Width()))
			line--
		}
	}
	text.SetYOffset(max(row-text.Height()+1, min(row, text.YOffset())))
}

func isWholeLines(selection types.Selection) bool {
	return selection.WholeLines || selection.Anchor.Line != selection.End.Line
}

// ------------------------------------
//
//	Draw a text with its marked part and the matches of the search highlighted
//
// ------------------------------------
func View(m *types.GittiModel, text *viewport.Model) string {
	view := text.View()
	if m.Search.Text != text && m.Selection.Text != text {
		return view
	}
	lines := strings.Split(view, "\n")
	highlightMatches(m, text, lines)
	highlightSelection(m, text, lines)
	return strings.Join(lines, "\n")
}

func highlightSelection(m *types.GittiModel, text *viewport.Model, lines []string) {
	selection := m.Selection
	if selection.Text != text || !HasSelection(m) {
		return
	}
	first, last := min(selection.Anchor.Line, selection.End.Line), max(selection.Anchor.Line, selection.End.Line)
	left, right := min(selection.Anchor.Column, selection.End.Column), max(selection.Anchor.Column, selection.End.Column)+1
	for i, row := range visibleRows(text) {
		if i >= len(lines) || row.Line < first || row.Line > last {
			continue
		}
		start, end := 0, text.Width()
		if !isWholeLines(selection) {
			start, end = max(0, left-row.Column), min(end, right-row.Column)
		}
		if selection.State == types.SelectionCopied && !m.Motion.CopiedTime.IsZero() {
			lines[i] = motion.GlowCopied(m, lines[i], start, end)
			continue
		}
		lines[i] = Highlight(lines[i], start, end, style.SelectedTextStyle)
	}
}

// ------------------------------------
//
//	Highlight the columns from start to before end. A wide character is highlighted when one of
//	its two cells is among them.
//
// ------------------------------------
func Highlight(line string, start int, end int, highlightStyle lipgloss.Style) string {
	if start >= end {
		return line
	}
	start = ansi.StringWidth(ansi.Cut(line, 0, start))
	if ansi.StringWidth(ansi.Cut(line, 0, end)) < end {
		end++
	}
	marked := highlightStyle.Render(ansi.Strip(ansi.Cut(line, start, end)))
	return ansi.Cut(line, 0, start) + marked + ansi.Cut(line, end, ansi.StringWidth(line))
}

// ------------------------------------
//
//	Return the marked text without colors, and with the tabs that git printed. The "+" or "-" in front of the lines
//	of a diff is left out when all of them have the same.
//
// ------------------------------------
func SelectedText(m *types.GittiModel) string {
	selection := m.Selection
	lines := originalLines(m, selection.Text)
	first, last := min(selection.Anchor.Line, selection.End.Line), max(selection.Anchor.Line, selection.End.Line)
	if first >= len(lines) {
		return ""
	}
	marked := slices.Clone(lines[first:min(len(lines), last+1)])
	for i, line := range marked {
		marked[i] = ansi.Strip(utils.KeepColorsOnly(line))
	}
	if !isWholeLines(selection) {
		return cutColumns(marked[0], min(selection.Anchor.Column, selection.End.Column), max(selection.Anchor.Column, selection.End.Column)+1)
	}
	if isInHunk(lines, first) {
		marked = withoutSameSign(marked)
	}
	return strings.Join(marked, "\n")
}

func originalLines(m *types.GittiModel, text *viewport.Model) []string {
	content := text.GetContent()
	for i := range m.Details {
		if detail := &m.Details[i]; text == &detail.Viewport {
			if detail.Diff != nil {
				return detail.Diff
			}
			content = detail.Text
		}
	}
	return strings.Split(content, "\n")
}

// ------------------------------------
//
//	Report whether a line belongs to the changes of a diff, below a line that starts with "@@"
//
// ------------------------------------
func isInHunk(lines []string, line int) bool {
	for ; line >= 0; line-- {
		text := ansi.Strip(lines[line])
		if strings.HasPrefix(text, "@@") {
			return true
		}
		if text == "" || !strings.ContainsRune(" +-\\", rune(text[0])) {
			return false
		}
	}
	return false
}

func withoutSameSign(lines []string) []string {
	sign := lines[0][:min(1, len(lines[0]))]
	if sign != "+" && sign != "-" {
		return lines
	}
	cut := make([]string, len(lines))
	for i, line := range lines {
		var isSame bool
		if cut[i], isSame = strings.CutPrefix(line, sign); !isSame {
			return lines
		}
	}
	return cut
}

// ------------------------------------
//
//	Return the columns from start to before end of a line. A tab is as wide as ExpandTabs draws it,
//	and a character belongs to the result when one of its cells does.
//
// ------------------------------------
func cutColumns(line string, start int, end int) string {
	tabWidth := len(ExpandTabs("\t"))
	var result strings.Builder
	column := 0
	for line != "" {
		character, width := ansi.FirstGraphemeCluster(line, ansi.GraphemeWidth)
		if character == "\t" {
			width = tabWidth
		}
		if column < end && column+width > start {
			result.WriteString(character)
		}
		line = line[len(character):]
		column += width
	}
	return result.String()
}
