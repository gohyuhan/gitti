package tui

import (
	"os/exec"
	"strings"
	"testing"

	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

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
	app.wantPopUp((*interactiverebasePopUp.InteractiveRebaseOptionPopUpModel)(nil))
	app.press("down", "down")
	if !strings.Contains(app.screen(), "❯    Drop") {
		t.Fatalf("drop is not selected:\n%s", app.screen())
	}
	app.press("enter")
	app.waitFor("list of commits", func() bool { return strings.Contains(app.screen(), "second commit") })
	app.wantPopUp((*interactiverebasePopUp.InteractiveRebaseDropSelectionPopUpModel)(nil))
	app.press("space", "down", "space")
	selection := app.screen()

	app.press("enter")
	app.wantPopUp((*confirmPopUp.ConfirmPopUpModel)(nil))
	screen := app.screen()
	for _, want := range []string{"Drop 2 commit(s)", "third commit", "second commit", "[esc] no, go back"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("the question does not contain %q:\n%s", want, screen)
		}
	}

	app.press("esc")
	app.wantPopUp((*interactiverebasePopUp.InteractiveRebaseDropSelectionPopUpModel)(nil))
	if app.screen() != selection {
		t.Fatalf("the selection changed:\n%s", app.screen())
	}
	if got := app.git("log", "--format=%s"); got != history {
		t.Fatalf("the history changed without a yes:\n%s", got)
	}

	app.press("enter", "enter")
	app.wantPopUp((*outputPopUp.PopUp)(nil))
	app.waitFor("dropped commits", func() bool { return app.git("log", "--format=%s") == "first commit" })
}

// setupPaused stops the git command, run on "topic", in a conflict between "topic" and "main".
func setupPaused(command ...string) func(app *testApp) {
	return func(app *testApp) {
		app.git("checkout", "-q", "-b", "topic")
		app.commit("a.txt", "topic\n", "topic commit")
		app.git("checkout", "-q", "main")
		app.commit("a.txt", "main\n", "main commit")
		app.git("checkout", "-q", "topic")
		cmd := exec.Command("git", command...)
		cmd.Dir = app.dir
		if output, err := cmd.CombinedOutput(); err == nil {
			app.t.Fatalf("git %v has no conflict: %s", command, output)
		}
	}
}

func TestAbortAndSkipAskFirst(t *testing.T) {
	isPaused := func(app *testApp) bool {
		return app.ops.GitStateUniversalUtils.PausedCommandFor("abort") != ""
	}
	for _, test := range []struct{ key, question, wantSubject string }{
		{"ctrl+a", "Abort the git rebase", "topic commit"},
		{"ctrl+k", "Skip the current commit of the git rebase", "main commit"},
	} {
		t.Run(test.key, func(t *testing.T) {
			app := newTestApp(t, setupPaused("rebase", "main"))
			app.press(test.key)
			app.wantPopUp((*confirmPopUp.ConfirmPopUpModel)(nil))
			if !strings.Contains(app.screen(), test.question) {
				t.Fatalf("the question is missing:\n%s", app.screen())
			}
			app.press("esc")
			app.wantNoPopUp()
			if !isPaused(app) {
				t.Fatal("the rebase ended without a yes")
			}
			app.press(test.key, "enter")
			app.waitFor("end of the rebase", func() bool { return !isPaused(app) })
			if subject := app.git("log", "-1", "--format=%s", "topic"); subject != test.wantSubject {
				t.Fatalf("the last commit is %q, want %q", subject, test.wantSubject)
			}
			app.press(test.key)
			app.wantNoPopUp()
		})
	}
}
