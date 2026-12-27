package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/utils"
)

// Staging lines one after the other must not turn into unstaging them once the staged changes get
// their own panel, nor stop when they lose it again.
func TestTheLineCursorStaysOnTheSameKindOfChanges(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.write("file.txt", "1\n2\n3\n4\n5\n")
		app.git("add", ".")
		app.git("commit", "-qm", "file")
		app.write("file.txt", "1\nnew a\n2\n3\nnew b\n4\n5\nnew c\n")
	})
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("the diff", func() bool { return strings.Contains(app.detail(), "new c") })
	app.press("enter", "L")
	staged := func() string {
		return strings.Join(strings.Fields(app.git("diff", "--cached", "-U0", "file.txt")), " ")
	}

	for _, line := range []string{"+new a", "+new b", "+new c"} {
		app.moveLineCursorTo(line)
		app.press("space")
		app.waitFor(line+" to be staged", func() bool { return strings.Contains(staged(), line) })
		app.settle()
	}
	if app.git("diff", "file.txt") != "" {
		t.Fatal("not every line is staged")
	}
	for _, line := range []string{"+new c", "+new b", "+new a"} {
		app.moveLineCursorTo(line)
		app.press("space")
		app.waitFor(line+" to be unstaged", func() bool { return !strings.Contains(staged(), line) })
		app.settle()
	}
	if !app.model.IsLineEditingState.Load() {
		t.Fatal("the line editing mode ended")
	}
}

// moveLineCursorTo moves the line cursor of the focused panel to a line of the diff.
func (app *testApp) moveLineCursorTo(line string) {
	app.t.Helper()
	detail := utils.DetailPanel(app.model, app.model.CurrentSelectedComponent)
	for i, diffLine := range detail.Diff {
		if strings.TrimSpace(ansi.Strip(diffLine)) == line {
			app.press("g")
			for range i {
				app.press("down")
			}
			return
		}
	}
	app.t.Fatalf("the focused panel has no line %q:\n%s", line, strings.Join(detail.Diff, "\n"))
}
