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
	if got, want := ansi.Strip(drawRow(item, 24)), "  0123456 Avd ◎─┐  fix:..."; got != want {
		t.Errorf("a narrow row is %q, want %q", got, want)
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
