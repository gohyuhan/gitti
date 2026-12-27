package tui

import (
	"testing"

	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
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
	app.wantPopUp((*discardPopUp.GitDiscardConfirmPromptPopUpModel)(nil))

	popUp, screen, status := app.model.PopUp, app.screen(), app.git("status", "--porcelain")
	for _, key := range []string{"?", "s", "S", "t", "L", "c", "A", "b", "p", "P", "q", "+", "z", "1", "F", "ctrl+a", "ctrl+k", "ctrl+f"} {
		app.press(key)
		app.wantPopUp((*discardPopUp.GitDiscardConfirmPromptPopUpModel)(nil))
		if app.model.PopUp != popUp || app.screen() != screen || app.git("status", "--porcelain") != status {
			t.Fatalf("the key %q acted behind the popup:\n%s", key, app.screen())
		}
	}
	app.press("esc")
	app.wantNoPopUp()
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
		app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
		wantStatus(app, unstaged)
		popUp := app.model.PopUp.(*commitPopUp.GitCommitPopUpModel)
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
		app.wantPopUp((*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel)(nil))
		app.press("ctrl+s")
		wantStatus(app, "M  a.txt\nA  new.txt")
		app.refresh()
		app.press("ctrl+u")
		wantStatus(app, unstaged)
	})
}

func TestPasteGoesToTheActiveInput(t *testing.T) {
	paste := func(app *testApp, content string) {
		app.send(tea.PasteMsg{Content: content})
		app.settle()
	}
	app := newTestApp(t, func(app *testApp) {
		app.write("other.txt", "other\n")
		app.write("new.txt", "new\n")
	})

	app.press("c")
	paste(app, "pasted title\n")
	app.press("tab")
	paste(app, "line 1\r\nline 2")
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
	commit := app.model.PopUp.(*commitPopUp.GitCommitPopUpModel)
	if got := commit.MessageTextInput.Value(); got != "pasted title" {
		t.Errorf("the title is %q", got)
	}
	if got := commit.DescriptionTextAreaInput.Value(); got != "line 1\nline 2" {
		t.Errorf("the description is %q", got)
	}
	app.press("esc")

	app.press("b")
	paste(app, "a.t")
	blame := app.model.PopUp.(*blamePopUp.BlamePopUpModel)
	if got := blame.CurrentGitTrackedFilesPathList.FilterValue(); got != "a.t" {
		t.Errorf("the filter of the blame file list is %q", got)
	}
	app.press("esc")

	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("F")
	paste(app, "other")
	if got := len(app.model.CurrentRepoModifiedFilesInfoList.Items()); got != 1 {
		t.Errorf("the filtered list has %d files", got)
	}
	app.press("esc")

	status := app.git("status", "--porcelain")
	paste(app, "dq")
	app.wantNoPopUp()
	if got := app.git("status", "--porcelain"); got != status {
		t.Errorf("the paste ran as keys, the status is %q", got)
	}
}
