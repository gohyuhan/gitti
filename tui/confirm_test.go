package tui

import (
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
)

func TestInteractiveRebaseDropAsksFirst(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("b.txt", "b\n", "second commit")
		app.commit("c.txt", "c\n", "third commit")
	})
	history := app.git("log", "--format=%s")
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("i")
	app.wantPopUp(constant.InteractiveRebaseOptionPopUp)
	app.press("down", "down")
	if !strings.Contains(app.screen(), "❯    Drop") {
		t.Fatalf("drop is not selected:\n%s", app.screen())
	}
	app.press("enter")
	app.waitFor("list of commits", func() bool { return strings.Contains(app.screen(), "second commit") })
	app.wantPopUp(constant.InteractiveRebaseDropSelectionPopUp)
	app.press("space", "down", "space")
	selection := app.screen()

	app.press("enter")
	app.wantPopUp(constant.ConfirmPopUp)
	screen := app.screen()
	for _, want := range []string{"Drop 2 commit(s)", "third commit", "second commit", "[esc] no, go back"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("the question does not contain %q:\n%s", want, screen)
		}
	}

	app.press("esc")
	app.wantPopUp(constant.InteractiveRebaseDropSelectionPopUp)
	if app.screen() != selection {
		t.Fatalf("the selection changed:\n%s", app.screen())
	}
	if got := app.git("log", "--format=%s"); got != history {
		t.Fatalf("the history changed without a yes:\n%s", got)
	}

	app.press("enter", "enter")
	app.wantPopUp(constant.InteractiveRebaseDropOutputPopUp)
	app.waitFor("dropped commits", func() bool { return app.git("log", "--format=%s") == "first commit" })
}
