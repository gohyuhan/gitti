package textview

import (
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/types"
)

// What is visible, and only that, is the same for every scroll position as in the whole text.
func TestVisibleRowsOfAWrappedText(t *testing.T) {
	content := "\n" + strings.Repeat("a", 5) + "\n" + strings.Repeat("b", 10) + "\n\x1b[31m" + strings.Repeat("c", 11) + "\x1b[m\n\n日本日本日本\n" + strings.Repeat("d", 47) + "\nend"
	var all []rowStart
	for line, columns := range [][]int{{0}, {0}, {0, 5}, {0, 5, 10}, {0}, {0, 5, 10}, {0, 5, 10, 15, 20, 25, 30, 35, 40, 45}, {0}} {
		for _, column := range columns {
			all = append(all, rowStart{Line: line, Column: column})
		}
	}
	for height := range 8 {
		_, view := newModel(content, nil, 5, height)
		view.SoftWrap = true
		for offset := range len(all) + 2 {
			view.SetYOffset(offset)
			first := view.YOffset()
			if got, want := visibleRows(view), all[min(first, len(all)):min(first+height, len(all))]; !slices.Equal(got, want) {
				t.Fatalf("height %d, offset %d: got %v, want %v", height, first, got, want)
			}
		}
	}
}

// One very long line, e.g. of a minified file, must not make every frame slow.
func TestVisibleRowsOfAHugeLineAreQuick(t *testing.T) {
	_, view := newModel(strings.Repeat("x", 200_000)+strings.Repeat("\nline", 20_000), nil, 100, 40)
	view.SoftWrap = true
	fastest := time.Hour // a busy machine makes some frames slow, a slow way to draw makes all of them slow
	for range 10 {
		start := time.Now()
		visibleRows(view)
		fastest = min(fastest, time.Since(start))
	}
	if fastest > 500*time.Millisecond {
		t.Fatalf("the fastest of 10 frames took %s", fastest)
	}
}

// newModel shows a text in the first detail panel, which is drawn at column 10 and row 5.
func newModel(text string, diff []string, width int, height int) (*types.GittiModel, *viewport.Model) {
	m := &types.GittiModel{}
	m.Details[0].DetailContent = types.DetailContent{Text: text, Diff: diff}
	view := &m.Details[0].Viewport
	*view = viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	view.SetContent(ExpandTabs(text))
	return m, view
}

func drag(m *types.GittiModel, view *viewport.Model, fromX, fromY, toX, toY int) string {
	Press(m, view, 10, 5, 10+fromX, 5+fromY)
	Drag(m, 10+toX, 5+toY)
	if !HasSelection(m) {
		return ""
	}
	return SelectedText(m)
}

func TestTheMarkedTextIsWhatGitPrinted(t *testing.T) {
	red, reset := "\x1b[31m", "\x1b[m"
	diff := []string{"diff --git a/a b/a", "--- a/a", "+++ b/a", "@@ -1,3 +1,4 @@", " same", "+\tone\t1", "+two 語字", "+three\r", "-gone", "-gone too"}
	colored := make([]string, len(diff))
	for i, line := range diff {
		colored[i] = red + line + reset
	}
	text := strings.Join(colored, "\n")
	for _, test := range []struct {
		name                   string
		fromX, fromY, toX, toY int
		want                   string
	}{
		{"no move", 3, 4, 3, 4, ""},
		{"cells of one line", 1, 4, 3, 4, "sam"},
		{"backwards", 3, 4, 1, 4, "sam"},
		{"half of a wide character", 4, 6, 5, 6, " 語"},
		{"a tab", 2, 5, 5, 5, "\to"},
		{"past the end of the line", 1, 4, 39, 4, "same"},
		{"added lines lose their sign", 9, 5, 0, 7, "\tone\t1\ntwo 語字\nthree"},
		{"removed lines lose their sign", 0, 8, 1, 9, "gone\ngone too"},
		{"mixed lines keep their signs", 0, 7, 1, 8, "+three\n-gone"},
		{"the header keeps its signs", 0, 2, 1, 3, "+++ b/a\n@@ -1,3 +1,4 @@"},
		{"below the last line", 0, 8, 0, 14, "gone\ngone too"},
	} {
		for _, lines := range [][]string{diff, nil} { // a file, and a commit
			m, view := newModel(text, lines, 40, 20)
			if got := drag(m, view, test.fromX, test.fromY, test.toX, test.toY); got != test.want {
				t.Errorf("%s: got %q, want %q", test.name, got, test.want)
			}
		}
	}
}

func TestAListOfACommitMessageKeepsItsDashes(t *testing.T) {
	m, view := newModel("- one\n- two", nil, 40, 20)
	if got := drag(m, view, 0, 0, 0, 1); got != "- one\n- two" {
		t.Errorf("got %q", got)
	}
}

func TestTheMarkIsDrawnWhereTheMouseIs(t *testing.T) {
	text := "\x1b[32mfirst line\x1b[m\n0123456789abcdefghij\nthird"
	for _, isWrapped := range []bool{false, true} {
		m, view := newModel(text, nil, 8, 6)
		view.SoftWrap = isWrapped
		plain := ansi.Strip(view.View())
		row, want, wantView := 1, "234", "01\x1b[7m234\x1b[m567"
		if isWrapped { // "0123456789" is on the rows 2 and 3
			row, want, wantView = 3, "abc", "89\x1b[7mabc\x1b[mdef"
		}
		if got := drag(m, view, 2, row, 4, row); got != want {
			t.Errorf("wrapped %t: got %q, want %q", isWrapped, got, want)
		}
		drawn := View(m, view)
		if ansi.Strip(drawn) != plain {
			t.Errorf("wrapped %t: the mark changes the text\n%s\n%s", isWrapped, plain, ansi.Strip(drawn))
		}
		if line := strings.Split(drawn, "\n")[row]; line != wantView {
			t.Errorf("wrapped %t: the row is %q, want %q", isWrapped, line, wantView)
		}
	}
}

func TestWideCharactersAreMarkedAsAWhole(t *testing.T) {
	text := "a語字b語"
	for from := range 8 {
		for to := range 8 {
			m, view := newModel(text, nil, 12, 2)
			got := drag(m, view, from, 0, to, 0)
			_, marked, _ := strings.Cut(strings.Split(View(m, view), "\n")[0], "\x1b[7m")
			marked, _, _ = strings.Cut(marked, "\x1b[m")
			if marked != got {
				t.Errorf("from %d to %d: %q is highlighted, %q is copied", from, to, marked, got)
			}
			if ansi.Strip(View(m, view)) != ansi.Strip(view.View()) {
				t.Errorf("from %d to %d the text changes: %q", from, to, View(m, view))
			}
		}
	}
}

func TestTheMarkFollowsTheTextWhenItScrolls(t *testing.T) {
	m, view := newModel(strings.Repeat("a long line of text\n", 30), nil, 10, 5)
	view.SetXOffset(3)
	view.SetYOffset(4)
	drag(m, view, 0, 1, 3, 1)
	view.ScrollDown(1)
	if row := strings.Split(View(m, view), "\n")[0]; !strings.HasPrefix(row, "\x1b[7m") {
		t.Errorf("the mark is not in the first row: %q", row)
	}
	if got := SelectedText(m); got != "ong " {
		t.Errorf("got %q", got)
	}
	view.ScrollDown(1)
	if drawn := View(m, view); strings.Contains(drawn, "\x1b[7m") {
		t.Errorf("the mark is still visible: %q", drawn)
	}
}

func TestDraggingPastTheEdgeScrolls(t *testing.T) {
	m, view := newModel(strings.Repeat("line\n", 30), nil, 10, 5)
	Press(m, view, 10, 5, 10, 7)
	for range 6 {
		Drag(m, 10, 40)
	}
	if view.YOffset() != 6 || m.Selection.End.Line != 10 {
		t.Errorf("the first row is %d and the mark ends at %d", view.YOffset(), m.Selection.End.Line)
	}
	for range 20 {
		Drag(m, 0, 0)
	}
	if view.YOffset() != 0 || m.Selection.End.Line != 0 {
		t.Errorf("the first row is %d and the mark ends at %d", view.YOffset(), m.Selection.End.Line)
	}
}

func TestMarkingWithKeysKeepsTheEndVisible(t *testing.T) {
	for _, isWrapped := range []bool{false, true} {
		m, view := newModel(strings.Repeat("0123456789abcdef\n", 29)+"last", nil, 10, 5)
		view.SoftWrap = isWrapped
		StartWithKeys(m, view, 3)
		MoveEnd(m, func(line, lines, rows int) int { return line })
		if got := SelectedText(m); got != "0123456789abcdef" {
			t.Errorf("got %q", got)
		}
		MoveEnd(m, func(line, lines, rows int) int { return lines - 1 })
		if got := strings.Count(SelectedText(m), "\n"); got != 26 {
			t.Errorf("wrapped %t: %d line breaks", isWrapped, got)
		}
		if drawn := View(m, view); !strings.Contains(drawn, "last") {
			t.Errorf("wrapped %t: the end is not visible\n%s", isWrapped, drawn)
		}
		MoveEnd(m, func(line, lines, rows int) int { return 0 })
		if view.YOffset() != 0 {
			t.Errorf("wrapped %t: the first row is %d", isWrapped, view.YOffset())
		}
	}
}

func TestEmptyAndShortTexts(t *testing.T) {
	for _, text := range []string{"", "\n\n", "x"} {
		for _, size := range [][2]int{{0, 0}, {1, 1}, {10, 5}} {
			m, view := newModel(text, nil, size[0], size[1])
			for x := -1; x < 4; x++ {
				for y := -1; y < 4; y++ {
					drag(m, view, 0, 0, x, y)
					View(m, view)
					StartWithKeys(m, view, max(0, y))
					SelectedText(m)
				}
			}
		}
	}
}
