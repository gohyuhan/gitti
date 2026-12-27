package tui

import (
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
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
	for _, key := range []string{"?", "s", "S", "t", "L", "c", "A", "b", "p", "P", "q", "+", "1", "F", "ctrl+a", "ctrl+k", "ctrl+f"} {
		app.press(key)
		app.wantPopUp(constant.GitDiscardConfirmPromptPopUp)
		if app.model.PopUpModel != popUp || app.screen() != screen || app.git("status", "--porcelain") != status {
			t.Fatalf("the key %q acted behind the popup:\n%s", key, app.screen())
		}
	}
	app.press("esc")
	app.wantPopUp(constant.NoPopUp)
}

// The panel shortcuts with ctrl must reach the text input as editing keys while the user types.
func TestShortcutsDoNotActWhileTyping(t *testing.T) {
	newApp := func(t *testing.T) *testApp {
		return newTestApp(t, func(app *testApp) {
			app.write("a.txt", "changed\n")
			app.write("new.txt", "new\n")
		})
	}
	wantStatus := func(app *testApp, want string) {
		app.t.Helper()
		if status := app.git("status", "--porcelain"); status != want {
			app.t.Fatalf("the status is %q, want %q", status, want)
		}
	}
	const unstaged = "M a.txt\n?? new.txt"

	t.Run("commit message", func(t *testing.T) {
		app := newApp(t)
		app.press("c", "w", "i", "p", "ctrl+s")
		app.wantPopUp(constant.CommitPopUp)
		wantStatus(app, unstaged)
		popUp := app.model.PopUpModel.(*commitPopUp.GitCommitPopUpModel)
		if got := popUp.MessageTextInput.Value(); got != "wip" {
			t.Fatalf("the message is %q", got)
		}
		app.press("ctrl+u")
		if got := popUp.MessageTextInput.Value(); got != "" {
			t.Fatalf("ctrl+u must delete the text before the cursor, the message is %q", got)
		}
	})
	t.Run("panel filter", func(t *testing.T) {
		app := newApp(t)
		app.selectPanel(constant.ModifiedFilesComponentPanel)
		app.press("F", "n", "ctrl+s")
		wantStatus(app, unstaged)
	})
	t.Run("popup without an input", func(t *testing.T) {
		app := newApp(t)
		app.press("?")
		app.wantPopUp(constant.KeybindingAndFeatureInstructionsPopUp)
		app.press("ctrl+s")
		wantStatus(app, "M  a.txt\nA  new.txt")
		app.refresh()
		app.press("ctrl+u")
		wantStatus(app, unstaged)
	})
}
