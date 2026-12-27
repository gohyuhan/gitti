package tui

import (
	"strings"
	"testing"

	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"

	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/tui/constant"
)

func TestStashRunsAfterTheMessage(t *testing.T) {
	for _, test := range []struct{ key, title, wantStatus string }{
		{"s", "Stash File a.txt", "?? new.txt"},
		{"S", "Stash All File(s)", ""},
	} {
		t.Run(test.key, func(t *testing.T) {
			app := newTestApp(t, func(app *testApp) {
				app.write("a.txt", "changed\n")
				app.write("new.txt", "new\n")
			})
			app.selectPanel(constant.ModifiedFilesComponentPanel)
			app.press(test.key)
			if !strings.Contains(app.screen(), test.title) {
				t.Fatalf("the popup does not say what is stashed:\n%s", app.screen())
			}
			app.press("w", "i", "p", "enter")
			app.wantPopUp((*outputPopUp.PopUp)(nil))
			app.waitFor("result of the stash", func() bool { return app.model.PopUp.(*outputPopUp.PopUp).State == outputPopUp.Succeeded })

			if status := app.git("status", "--porcelain"); status != test.wantStatus {
				t.Errorf("the status is %q, want %q", status, test.wantStatus)
			}
			if stashes := app.git("stash", "list"); !strings.HasSuffix(stashes, ": wip") {
				t.Errorf("the stash list is %q", stashes)
			}
		})
	}
}

func TestPopApplyAndDropOfAStashAskFirst(t *testing.T) {
	for _, key := range []string{"backspace", "space", "d"} {
		app := newTestApp(t, func(app *testApp) {
			app.write("a.txt", "changed\n")
			app.git("stash", "push", "-q", "-m", "wip")
		})
		app.selectPanel(constant.StashComponentPanel)
		app.press(key)
		app.wantPopUp((*stashPopUp.GitStashConfirmPromptPopUpModel)(nil))
		app.press("esc")
		if stashes := app.git("stash", "list"); !strings.HasSuffix(stashes, ": wip") {
			t.Errorf("%s changed the stash list to %q", key, stashes)
		}
	}
}
