package commitlog

import (
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
)

const (
	shortHashLength = 7
	initialsWidth   = 3
)

// ------------------------------------
//
//	GitCommitLogItem is one commit. GitCommitLogItemDelegate draws it as a row: the short hash in
//	yellow, the initials of the author, the commit graph and the message.
//
// ------------------------------------
type (
	GitCommitLogItemDelegate struct{}
	GitCommitLogItem         struct {
		Hash    string
		Parents []string
		Message string
		Author  string
		Graph   []git.Cell
		ColorID int
	}
)

func (i GitCommitLogItem) FilterValue() string {
	return i.Hash + " " + i.Message + " " + i.Author
}

func (d GitCommitLogItemDelegate) Height() int                             { return 1 }
func (d GitCommitLogItemDelegate) Spacing() int                            { return 0 }
func (d GitCommitLogItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d GitCommitLogItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(GitCommitLogItem)
	if !ok {
		return
	}

	var row strings.Builder
	row.Grow(256)
	row.WriteString(hashColor.on + i.Hash[:shortHashLength] + hashColor.off + " ")
	authorColor := graphColorOf(i.ColorID)
	row.WriteString(authorColor.on + initialsOf(i.Author) + authorColor.off + " ")
	writeGraph(&row, i.Graph)
	row.WriteByte(' ')
	row.WriteString(strings.ReplaceAll(i.Message, "\t", " "))

	content := row.String()
	if width := m.Width() - constant.ListItemOrTitleWidthPad; lipgloss.Width(content) > width {
		content = ansi.Truncate(content, max(width-3, 0), "") + "..."
	}
	if index == m.Index() {
		io.WriteString(w, style.SelectedItemStyle.Render("❯ "+content))
	} else {
		io.WriteString(w, "  "+content)
	}
}

// ------------------------------------
//
//	Return the first letters of up to three names, padded or cut to three terminal columns
//
// ------------------------------------
func initialsOf(author string) string {
	var initials strings.Builder
	count := 0
	for name := range strings.FieldsSeq(author) {
		for _, letter := range name {
			initials.WriteRune(letter)
			break
		}
		if count++; count == initialsWidth {
			break
		}
	}
	text := ansi.Truncate(initials.String(), initialsWidth, "")
	return text + strings.Repeat(" ", initialsWidth-lipgloss.Width(text))
}

// textColor holds the escape sequences that switch a colour on and off.
type textColor struct{ on, off string }

var (
	hashColor   = newTextColor(style.NewStyle.Foreground(style.ColorYellowWarm))
	graphColors = func() []textColor {
		colors := make([]textColor, len(style.Palette))
		for colorID := range colors {
			colors[colorID] = newTextColor(style.NewStyle.Foreground(style.GetColor(colorID)))
		}
		return colors
	}()
)

func newTextColor(textStyle lipgloss.Style) textColor {
	on, off, _ := strings.Cut(textStyle.Render("x"), "x")
	return textColor{on, off}
}

// graphColorOf returns no colour for an empty cell, whose colorID is negative.
func graphColorOf(colorID int) textColor {
	if colorID < 0 {
		return textColor{}
	}
	return graphColors[colorID%len(graphColors)]
}

// ------------------------------------
//
//	Write the graph. The colour only changes where the next visible character has another one.
//
// ------------------------------------
func writeGraph(row *strings.Builder, graph []git.Cell) {
	colorID := -1
	for _, cell := range graph {
		if cell.Char != ' ' && cell.ColorID != colorID {
			row.WriteString(graphColorOf(colorID).off)
			colorID = cell.ColorID
			row.WriteString(graphColorOf(colorID).on)
		}
		row.WriteRune(cell.Char)
	}
	row.WriteString(graphColorOf(colorID).off)
}
