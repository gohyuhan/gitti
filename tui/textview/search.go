package textview

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Report whether a visible text is searched, also while the search is typed
//
// ------------------------------------
func HasSearch(m *types.GittiModel) bool {
	return m.Search.Text != nil && m.Search.PopUp == openPopUp(m)
}

func IsTypingSearch(m *types.GittiModel) bool {
	return HasSearch(m) && m.Search.IsTyping
}

// ------------------------------------
//
//	Start to type a search in a text. It goes from the given line on.
//
// ------------------------------------
func StartSearch(m *types.GittiModel, text *viewport.Model, line int) {
	input := textinput.New()
	input.Prompt = "/"
	input.Focus()
	m.Search = types.Search{
		Text: text, PopUp: openPopUp(m), Input: input, IsTyping: true, Lines: plainLines(text),
		StartLine: line, StartX: text.XOffset(), StartY: text.YOffset(),
	}
}

// ------------------------------------
//
//	Give a message to the input of the search, and show the first match when the search changed
//
// ------------------------------------
func UpdateSearch(m *types.GittiModel, msg tea.Msg) tea.Cmd {
	search := &m.Search
	before := search.Input.Value()
	var cmd tea.Cmd
	search.Input, cmd = search.Input.Update(msg)
	if search.Input.Value() != before {
		findMatches(search)
		search.Current, _ = slices.BinarySearch(search.Matches, search.StartLine)
		if search.Current == len(search.Matches) {
			search.Current = 0
		}
		if len(search.Matches) > 0 {
			showMatch(m)
		} else {
			showStart(m)
		}
	}
	return cmd
}

// ------------------------------------
//
//	End the typing. The matches stay highlighted.
//
// ------------------------------------
func KeepSearch(m *types.GittiModel) {
	m.Search.IsTyping = false
	if m.Search.Input.Value() == "" {
		m.Search = types.Search{}
	}
}

// ------------------------------------
//
//	End the search. While it is typed, the text goes back to where it was.
//
// ------------------------------------
func EndSearch(m *types.GittiModel) {
	if m.Search.IsTyping {
		showStart(m)
	}
	m.Search = types.Search{}
}

// ------------------------------------
//
//	Show the next match, or the previous one for a step of -1. After the last one comes the first.
//
// ------------------------------------
func NextMatch(m *types.GittiModel, step int) {
	search := &m.Search
	if len(search.Lines) != lineCount(search.Text) {
		RefreshSearch(m, search.Text)
	}
	if len(search.Matches) == 0 {
		return
	}
	if line := lineCursor(m, search.Text); line != nil {
		// go on from the line cursor, which other keys move too
		index, isOnMatch := slices.BinarySearch(search.Matches, *line)
		if !isOnMatch && step > 0 {
			index--
		}
		search.Current = index
	}
	search.Current = (search.Current + step + len(search.Matches)) % len(search.Matches)
	showMatch(m)
}

// ------------------------------------
//
//	Search again in a text that changed. Nothing scrolls.
//
// ------------------------------------
func RefreshSearch(m *types.GittiModel, text *viewport.Model) {
	search := &m.Search
	if search.Text != text || text == nil {
		return
	}
	line := 0
	if search.Current < len(search.Matches) {
		line = search.Matches[search.Current]
	}
	search.Lines = plainLines(text)
	findMatches(search)
	search.Current, _ = slices.BinarySearch(search.Matches, line)
	search.Current = max(0, min(search.Current, len(search.Matches)-1))
}

// ------------------------------------
//
//	Return what the hint line says about the search: its text, and the number of the match
//
// ------------------------------------
func SearchStatus(m *types.GittiModel, width int) string {
	search := &m.Search
	count := ""
	switch {
	case search.Input.Value() == "":
	case len(search.Matches) == 0:
		count = style.ErrorStyle.Render(i18n.LANGUAGEMAPPING.SearchNotFound)
	default:
		count = fmt.Sprintf("%d/%d", search.Current+1, len(search.Matches))
	}
	room := width - len(search.Input.Prompt) - ansi.StringWidth(count) - 2
	text := search.Input.Prompt + ansi.Truncate(search.Input.Value(), max(1, room), "…")
	if search.IsTyping {
		search.Input.SetWidth(max(1, min(room, ansi.StringWidth(search.Input.Value())+1)))
		// the input fits its text into the width when its cursor moves
		position := search.Input.Position()
		search.Input.CursorEnd()
		search.Input.SetCursor(position)
		text = search.Input.View()
	}
	return strings.TrimRight(text, " ") + " " + count
}

// ------------------------------------
//
//	Find the lines with the text of the search. Upper and lower case are the same, unless the
//	search has an upper case letter.
//
// ------------------------------------
func findMatches(search *types.Search) {
	search.Matches = nil
	query := search.Input.Value()
	if query == "" {
		return
	}
	for i, line := range search.Lines {
		if start, _ := findInLine(line, query); start >= 0 {
			search.Matches = append(search.Matches, i)
		}
	}
}

func findInLine(line string, query string) (start int, end int) {
	if !strings.ContainsFunc(query, unicode.IsUpper) {
		line = strings.ToLower(line)
	}
	start = strings.Index(line, query)
	return start, start + len(query)
}

// ------------------------------------
//
//	Return the columns of every match in a line
//
// ------------------------------------
func matchColumns(line string, query string) (columns []span) {
	if !strings.ContainsFunc(query, unicode.IsUpper) {
		line = strings.ToLower(line) // as wide as before
	}
	column := 0
	for {
		before, after, ok := strings.Cut(line, query)
		if !ok {
			return columns
		}
		start := column + ansi.StringWidth(before)
		column = start + ansi.StringWidth(query)
		columns = append(columns, span{start, column})
		line = after
	}
}

func highlightMatches(m *types.GittiModel, text *viewport.Model, lines []string) {
	search := &m.Search
	query := search.Input.Value()
	if search.Text != text || !HasSearch(m) || query == "" {
		return
	}
	for i, row := range visibleRows(text) {
		if i >= len(lines) || row.Line >= len(search.Lines) {
			return
		}
		matchStyle := style.SearchMatchStyle
		if search.Current < len(search.Matches) && row.Line == search.Matches[search.Current] {
			matchStyle = style.CurrentSearchMatchStyle
		}
		for _, match := range matchColumns(search.Lines[row.Line], query) {
			start, end := max(0, match.start-row.Column), min(text.Width(), match.end-row.Column)
			lines[i] = highlight(lines[i], start, end, matchStyle)
		}
	}
}

func showMatch(m *types.GittiModel) {
	search := &m.Search
	line := search.Matches[search.Current]
	if cursor := lineCursor(m, search.Text); cursor != nil {
		*cursor = line
	}
	showLine(search.Text, line)

	match := matchColumns(search.Lines[line], search.Input.Value())
	if len(match) == 0 {
		return
	}
	isLeft, isRight := match[0].start < search.Text.XOffset(), match[0].end > search.Text.XOffset()+search.Text.Width()
	if isLeft || isRight {
		search.Text.SetXOffset(max(0, match[0].end-search.Text.Width()))
	}
}

func showStart(m *types.GittiModel) {
	search := &m.Search
	if cursor := lineCursor(m, search.Text); cursor != nil {
		*cursor = search.StartLine
	}
	search.Text.SetYOffset(search.StartY)
	search.Text.SetXOffset(search.StartX)
}

// ------------------------------------
//
//	Return the line cursor of a text whose lines are staged or discarded one by one, or nil
//
// ------------------------------------
func lineCursor(m *types.GittiModel, text *viewport.Model) *int {
	if !m.IsLineEditingState.Load() {
		return nil
	}
	for i := range m.Details {
		if detail := &m.Details[i]; text == &detail.Viewport && detail.Diff != nil {
			return &detail.Line
		}
	}
	return nil
}

func plainLines(text *viewport.Model) []string {
	return strings.Split(withoutColors(text.GetContent()), "\n")
}
