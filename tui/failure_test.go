package tui

import (
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
)

func (app *testApp) wantFailure(texts ...string) {
	app.t.Helper()
	app.waitFor("failure popup", func() bool { return app.model.PopUpType == constant.GitOperationFailedPopUp })
	screen := app.screen()
	for _, text := range texts {
		if !strings.Contains(screen, text) {
			app.t.Fatalf("the failure popup does not contain %q:\n%s", text, screen)
		}
	}
}

func TestAFailedBranchCreationShowsTheReasonAndKeepsTheName(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("branch", "topic") })
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.press("n", "enter")
	app.wantPopUp(constant.CreateNewBranchPopUp)
	app.press("t", "o", "p", "i", "c", "enter")
	app.wantFailure("git branch topic failed", "already exists", "[esc] close")

	app.press("esc")
	app.wantPopUp(constant.CreateNewBranchPopUp)
	if !app.model.IsTyping.Load() || !strings.Contains(app.screen(), "topic") {
		t.Fatalf("the typed name is gone:\n%s", app.screen())
	}
	app.press("2", "enter")
	app.waitFor("new branch", func() bool { return app.git("branch", "--list", "topic2") != "" })
	app.wantPopUp(constant.NoPopUp)
}

func TestAFailedTagKeepsTheTypedText(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("tag", "v1") })
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("t")
	app.wantPopUp(constant.CreateTagPopUp)
	app.press("v", "1", "tab", "n", "o", "t", "e", "s", "ctrl+e")
	app.wantPopUp(constant.CreateTagConfirmationPopUp)
	app.press("enter")
	app.wantFailure("already exists")
	app.press("esc")
	app.wantPopUp(constant.CreateTagPopUp)
	if screen := app.screen(); !strings.Contains(screen, "v1") || !strings.Contains(screen, "notes") {
		t.Fatalf("the typed text is gone:\n%s", screen)
	}
}

func TestAConflictingRevertShowsTheReason(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("a.txt", "b\n", "second commit")
		app.commit("a.txt", "c\n", "third commit")
	})
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("down", "ctrl+r")
	if app.model.ShowPopUp.Load() && app.model.PopUpType != constant.GitOperationFailedPopUp {
		app.press("enter")
	}
	app.wantFailure("git revert", "could not revert")
	app.press("esc")
	app.wantPopUp(constant.NoPopUp)
}

func TestAFailureWaitsUntilTheOpenPopUpIsClosed(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("branch", "topic") })
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.press("n", "enter", "t", "o", "p", "i", "c")
	app.send(keyPress(t, "enter")) // the failure comes later
	app.send(keyPress(t, "c"))     // the user goes on to a commit message
	app.wantPopUp(constant.CommitPopUp)
	app.waitFor("failure", func() bool { return len(app.model.UnseenGitOperationFailures) == 1 })
	app.press("h", "i")
	app.wantPopUp(constant.CommitPopUp)
	app.press("esc")
	app.wantFailure("already exists")
}
