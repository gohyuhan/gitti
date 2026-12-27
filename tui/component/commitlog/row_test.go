package commitlog

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
)

const testHash = "0123456789abcdef0123456789abcdef01234567"

// drawRow returns an unselected row for a content that is width columns wide.
func drawRow(item GitCommitLogItem, width int) string {
	var row strings.Builder
	items := []list.Item{item, item}
	model := list.New(items, GitCommitLogItemDelegate{}, width+constant.ListItemOrTitleWidthPad, 10)
	GitCommitLogItemDelegate{}.Render(&row, model, 1, item)
	return row.String()
}

// graphOf gives each column of the text a colour of its own.
func graphOf(text string) []git.Cell {
	var graph []git.Cell
	for i, char := range []rune(text) {
		graph = append(graph, git.Cell{Char: char, ColorID: i / 2 % git.GraphColorCount})
	}
	return graph
}

func TestARowShowsTheCommit(t *testing.T) {
	item := GitCommitLogItem{Hash: testHash, Author: "Ann van der Berg", Message: "fix: a\tthing", Graph: graphOf("◎─┐ ")}
	if got, want := ansi.Strip(drawRow(item, 80)), "  0123456 Avd ◎─┐  fix: a thing"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for width, want := range map[int]string{
		34: "  0123456 Avd ◎─┐  fix: a thing",
		33: "  0123456 ◎─┐  fix: a thing",
		26: "  0123456 ◎─┐  fix: a thing",
		25: "  ◎─┐  fix: a thing",
		18: "  ◎─┐  fix: a thing",
		17: "  fix: a thing",
		8:  "  fix: ...",
	} {
		if got := ansi.Strip(drawRow(item, width)); got != want {
			t.Errorf("a row of %d columns is %q, want %q", width, got, want)
		}
	}
}

func TestInitialsAreAlwaysThreeColumnsWide(t *testing.T) {
	for author, want := range map[string]string{"": "   ", "Ann": "A  ", "Ann Bee": "AB ", "a b c d": "abc", "李 雷": "李 ", "李 b c": "李b"} {
		if got := initialsOf(author); got != want || lipgloss.Width(got) != initialsWidth {
			t.Errorf("the initials of %q are %q, want %q", author, got, want)
		}
	}
}

func TestTheGraphHasAColourForEveryLine(t *testing.T) {
	if len(style.Palette) != git.GraphColorCount {
		t.Errorf("the palette has %d colours, the graph uses %d", len(style.Palette), git.GraphColorCount)
	}
	var row strings.Builder
	writeGraph(&row, []git.Cell{{Char: '│', ColorID: 1}, {Char: ' ', ColorID: -1}, {Char: '│', ColorID: 1}, {Char: ' ', ColorID: -1}, {Char: '●', ColorID: 2}})
	first, second := graphColors[1], graphColors[2]
	if want := first.on + "│ │ " + first.off + second.on + "●" + second.off; row.String() != want {
		t.Errorf("got %q, want %q", row.String(), want)
	}
}

func TestAWideGraphLeavesRoomForTheMessage(t *testing.T) {
	for _, test := range []struct{ graph, want string }{
		{"● │ │ │ ", "● │ │ │ "},              // fits exactly
		{"● │ │ │ │ ", "● │ │ │⋯"},            // one line too many
		{"│ │ ◎─│─│─┐", "│ │ ◎─│⋯"},           // the commit is in the part that stays
		{"│ │ │ │ │ ●─┘", "│ │ │ ⋯●"},         // the commit is in the part that goes
		{"│ │ │ ● │ ", "│ │ │ ●⋯"},            // the last column that fits
		{"● │                 ", "● │      "}, // blanks at the end need no ⋯
	} {
		var got strings.Builder
		for _, cell := range fitGraph(graphOf(test.graph), 8) {
			got.WriteRune(cell.Char)
		}
		if got.String() != test.want {
			t.Errorf("%q becomes %q, want %q", test.graph, got.String(), test.want)
		}
	}

	item := GitCommitLogItem{Hash: testHash, Author: "Ann Bee", Message: "a message to read", Graph: graphOf(strings.Repeat("│ ", 170) + "●─┘")}
	if got, want := ansi.Strip(drawRow(item, 48)), "  0123456 AB  │ │ │ │ │ │ │ │ ⋯● a message to read"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Invisible characters in a name or a message must not move or recolour the rest of the row.
func TestInvisibleCharactersDoNotReachTheRow(t *testing.T) {
	for author, want := range map[string]string{"\x1b[31mred x": "[x ", "\u200bzero w": "zw ", "\u202eabc d": "ad ", "\u0301x y": "xy ", "\u200b b": "b  "} {
		if got := initialsOf(author); got != want {
			t.Errorf("the initials of %q are %q, want %q", author, got, want)
		}
	}
	item := GitCommitLogItem{Hash: testHash, Author: "Ann Bee", Message: "a\x1b[31m\tred \x07bell", Graph: graphOf("● ")}
	if got, want := ansi.Strip(drawRow(item, 80)), `  0123456 AB  ●  a\033[31m red \abell`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
