package tui

import (
	"errors"
	"strings"
	"testing"

	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

func TestDeletingABranchWarnsAboutCommitsThatAreOnlyThere(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.git("branch", "merged")
		app.git("checkout", "-q", "-b", "topic")
		app.commit("b.txt", "b\n", "second commit")
		app.git("checkout", "-q", "main")
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	const warning = "1 commit(s) exist only on this branch"
	warned := map[string]bool{}
	for range 2 {
		app.press("down", "d")
		app.wantPopUp((*branchPopUp.GitDeleteBranchConfirmPromptPopUpModel)(nil))
		screen := app.screen()
		for _, branchName := range []string{"merged", "topic"} {
			if strings.Contains(screen, "["+branchName+"]") {
				warned[branchName] = strings.Contains(screen, warning)
			}
		}
		app.press("esc")
	}
	if len(warned) != 2 || warned["merged"] || !warned["topic"] {
		t.Fatalf("warned for %v, want only topic", warned)
	}
}

// Enter must not delete the branch before the user could see what is lost with it.
func TestABranchIsNotDeletedBeforeItsCommitsAreCounted(t *testing.T) {
	for name, test := range map[string]struct {
		branch string
		shown  string
		err    error
	}{
		"commits only there":   {"topic", "Warning: 1 commit(s) exist only on this branch", nil},
		"nothing to lose":      {"merged", "Every commit of this branch is also on another branch", nil},
		"the count has failed": {"topic", "Warning: could not check if commits exist only on this branch: no space", errors.New("no space")},
	} {
		t.Run(name, func(t *testing.T) {
			app := newTestApp(t, func(app *testApp) {
				app.git("branch", "merged")
				app.git("checkout", "-q", "-b", "topic")
				app.commit("b.txt", "b\n", "second commit")
				app.git("checkout", "-q", "main")
			})
			hasBranch := func() bool { return app.git("branch", "--list", test.branch) != "" }

			branchPopUp.InitGitDeleteBranchConfirmPromptPopUpModel(app.model, test.branch)
			popUp := app.model.PopUp
			if screen := app.screen(); !strings.Contains(screen, "Looking for commits") || strings.Contains(screen, "[enter]") {
				t.Fatalf("the popup does not say that it still counts:\n%s", screen)
			}
			app.send(keyPress(t, "enter"))
			if app.model.PopUp != popUp || !hasBranch() {
				t.Fatal("the branch was deleted before the count")
			}

			app.settle()
			if test.err != nil {
				app.send(types.GittiTuiUpdateMsg{
					Event: constant.COMMITS_ONLY_ON_BRANCH_COUNTED_EVENT,
					Data:  types.CommitsOnlyOnBranchEventDataStructure{PopUp: popUp, Err: test.err},
				})
			}
			if screen := app.screen(); !strings.Contains(screen, test.shown) || !strings.Contains(screen, "[enter]") {
				t.Fatalf("%q is not on the screen:\n%s", test.shown, screen)
			}
			app.press("enter")
			app.waitFor("deleted branch", func() bool { return !hasBranch() })
		})
	}
}

func TestTheCountOfAClosedPopUpIsIgnored(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("branch", "topic") })
	branchPopUp.InitGitDeleteBranchConfirmPromptPopUpModel(app.model, "topic")
	closed := app.model.PopUp
	app.settle()
	branchPopUp.InitGitDeleteBranchConfirmPromptPopUpModel(app.model, "topic")
	app.send(types.GittiTuiUpdateMsg{
		Event: constant.COMMITS_ONLY_ON_BRANCH_COUNTED_EVENT,
		Data:  types.CommitsOnlyOnBranchEventDataStructure{PopUp: closed, Count: 7},
	})
	if screen := app.screen(); !strings.Contains(screen, "Looking for commits") {
		t.Fatalf("the popup shows the count of another one:\n%s", screen)
	}
}
