package tui

import (
	"strings"
	"testing"

	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/textview"
)

func (app *testApp) typeText(text string) {
	for _, letter := range text {
		app.send(tea.KeyPressMsg{Code: letter, Text: string(letter)})
	}
}

func TestSearchingInTheDetails(t *testing.T) {
	app := openDiff(t)
	app.press("/")
	if app.model.CurrentSelectedComponent != constant.LogComponentPanel {
		t.Fatal("/ in a list does not open the log")
	}
	app.press("esc")
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.settle()
	app.press("enter", "/")
	app.typeText("q1?two")
	if line := hintLine(app); !strings.Contains(line, "/q1?two") || !strings.Contains(line, "not found") {
		t.Fatalf("the hint line is %q", line)
	}
	app.checkScreen("typing a search")
	app.press("esc", "/")
	app.typeText("()")
	app.press("enter", "n")
	if line := hintLine(app); !strings.Contains(line, "/() ") || !strings.Contains(line, "[n/N] next") {
		t.Fatalf("the hint line is %q", line)
	}

	app.press("L", "n")
	detail := &app.model.Details[0]
	if !strings.Contains(detail.Diff[detail.Line], "()") {
		t.Fatalf("the line cursor is on %q", detail.Diff[detail.Line])
	}
	before := detail.Line
	app.press("n", "N")
	if detail.Line != before {
		t.Fatalf("back is not where it was: %d and %d", before, detail.Line)
	}
	app.press("esc")
	if textview.HasSearch(app.model) || !app.model.IsLineEditingState.Load() {
		t.Fatal("esc does more or less than end the search")
	}
}

func TestASearchStaysWhenTheDetailsChange(t *testing.T) {
	app := openDiff(t)
	app.press("enter", "/")
	app.typeText("return")
	app.press("enter")
	if len(app.model.Search.Matches) != 0 {
		t.Fatal("there is a match too much")
	}
	app.write("code.go", "func a() {\n\treturn\n}\n")
	app.refresh()
	if len(app.model.Search.Matches) != 1 {
		t.Fatalf("the matches are %v\n%s", app.model.Search.Matches, app.screen())
	}
}

func TestSearchingInAPopUp(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.press("?", "/")
	app.typeText("stash")
	app.press("enter")
	if screen := strings.ToLower(app.screen()); !strings.Contains(screen, "stash") || len(app.model.Search.Matches) < 2 {
		t.Fatalf("nothing is found\n%s", screen)
	}
	app.checkScreen("searching in a popup")
	app.press("esc")
	app.wantPopUp((*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel)(nil))
	app.press("/", "a", "esc", "esc")
	if app.model.PopUp != nil || textview.HasSearch(app.model) {
		t.Fatal("the popup or the search stays")
	}
	app.press("c", "/")
	if textview.HasSearch(app.model) {
		t.Fatal("a slash in an input starts a search")
	}
}
