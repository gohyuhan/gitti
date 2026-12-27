package tui

import (
	"strings"
	"testing"

	failurePopUp "github.com/gohyuhan/gitti/tui/popup/failure"

	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/types"

	"github.com/gohyuhan/gitti/tui/constant"
)

func (app *testApp) wantFailure(texts ...string) {
	app.t.Helper()
	app.waitFor("failure popup", func() bool { return isFailure(app.model.PopUp) })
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
	app.wantPopUp((*branchPopUp.CreateNewBranchPopUpModel)(nil))
	app.press("t", "o", "p", "i", "c", "enter")
	app.wantFailure("git branch topic failed", "already exists", "[esc] close")

	app.press("esc")
	app.wantPopUp((*branchPopUp.CreateNewBranchPopUpModel)(nil))
	if !app.model.IsTyping() || !strings.Contains(app.screen(), "topic") {
		t.Fatalf("the typed name is gone:\n%s", app.screen())
	}
	app.press("2", "enter")
	app.waitFor("new branch", func() bool { return app.git("branch", "--list", "topic2") != "" })
	app.wantNoPopUp()
}

func TestAFailedTagKeepsTheTypedText(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("tag", "v1") })
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("t")
	app.wantPopUp((*tagPopUp.CreateTagPopUpModel)(nil))
	app.press("v", "1", "tab", "n", "o", "t", "e", "s", "ctrl+e")
	app.wantPopUp((*tagPopUp.CreateTagConfirmationPopUpModel)(nil))
	app.press("enter")
	app.wantFailure("already exists")
	app.press("esc")
	app.wantPopUp((*tagPopUp.CreateTagPopUpModel)(nil))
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
	if app.model.PopUp != nil && !isFailure(app.model.PopUp) {
		app.press("enter")
	}
	app.wantFailure("git revert", "could not revert")
	app.press("esc")
	app.wantNoPopUp()
}

func TestAFailureWaitsUntilTheOpenPopUpIsClosed(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("branch", "topic") })
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.press("n", "enter", "t", "o", "p", "i", "c")
	app.send(keyPress(t, "enter")) // the failure comes later
	app.send(keyPress(t, "c"))     // the user goes on to a commit message
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
	app.waitFor("failure", func() bool { return len(app.model.UnseenGitOperationFailures) == 1 })
	app.press("h", "i")
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
	app.press("esc")
	app.wantFailure("already exists")
}

func isFailure(popUp types.PopUp) bool {
	_, ok := popUp.(*failurePopUp.GitOperationFailedPopUpModel)
	return ok
}
