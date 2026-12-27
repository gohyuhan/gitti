package tui

import (
	"strings"
	"testing"

	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"

	"github.com/gohyuhan/gitti/tui/constant"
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
