package tui

import (
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
)

// A key of the panels must not act while a popup is open.
func TestPanelKeysAreIgnoredInAPopUp(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.write("a.txt", "changed\n")
		app.write("new.txt", "new\n")
	})
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("d")
	app.wantPopUp(constant.GitDiscardConfirmPromptPopUp)

	popUp, screen, status := app.model.PopUpModel, app.screen(), app.git("status", "--porcelain")
	for _, key := range []string{"?", "s", "S", "t", "L", "c", "A", "b", "p", "P", "q", "+", "1", "F", "ctrl+a", "ctrl+k"} {
		app.press(key)
		app.wantPopUp(constant.GitDiscardConfirmPromptPopUp)
		if app.model.PopUpModel != popUp || app.screen() != screen || app.git("status", "--porcelain") != status {
			t.Fatalf("the key %q acted behind the popup:\n%s", key, app.screen())
		}
	}
	app.press("esc")
	app.wantPopUp(constant.NoPopUp)
}
