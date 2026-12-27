package tui

import (
	"os/exec"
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

func TestAbortAndSkipAskFirst(t *testing.T) {
	setupPausedRebase := func(app *testApp) {
		app.git("checkout", "-q", "-b", "topic")
		app.commit("a.txt", "topic\n", "topic commit")
		app.git("checkout", "-q", "main")
		app.commit("a.txt", "main\n", "main commit")
		app.git("checkout", "-q", "topic")
		cmd := exec.Command("git", "rebase", "main")
		cmd.Dir = app.dir
		if output, err := cmd.CombinedOutput(); err == nil {
			t.Fatalf("the rebase has no conflict: %s", output)
		}
	}
	isPaused := func(app *testApp) bool {
		return app.ops.GitStateUniversalUtils.PausedCommandFor("abort") != ""
	}
	for _, test := range []struct{ key, question, wantSubject string }{
		{"ctrl+a", "Abort the git rebase", "topic commit"},
		{"ctrl+k", "Skip the current commit of the git rebase", "main commit"},
	} {
		t.Run(test.key, func(t *testing.T) {
			app := newTestApp(t, setupPausedRebase)
			app.press(test.key)
			app.wantPopUp(constant.ConfirmPopUp)
			if !strings.Contains(app.screen(), test.question) {
				t.Fatalf("the question is missing:\n%s", app.screen())
			}
			app.press("esc")
			app.wantPopUp(constant.NoPopUp)
			if !isPaused(app) {
				t.Fatal("the rebase ended without a yes")
			}
			app.press(test.key, "enter")
			app.waitFor("end of the rebase", func() bool { return !isPaused(app) })
			if subject := app.git("log", "-1", "--format=%s", "topic"); subject != test.wantSubject {
				t.Fatalf("the last commit is %q, want %q", subject, test.wantSubject)
			}
			app.press(test.key)
			app.wantPopUp(constant.NoPopUp)
		})
	}
}
