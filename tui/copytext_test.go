package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// dragText drags the mouse from the start of the text from to the last cell of the text to, and
// returns what the release copies.
func (app *testApp) dragText(from string, to string) string {
	app.t.Helper()
	find := func(text string) (x int, y int) {
		for y, line := range strings.Split(app.screen(), "\n") {
			if before, _, ok := strings.Cut(line, text); ok {
				return ansi.StringWidth(before), y
			}
		}
		app.t.Fatalf("%q is not on the screen\n%s", text, app.screen())
		return 0, 0
	}
	fromX, fromY := find(from)
	toX, toY := find(to)
	app.send(tea.MouseClickMsg{X: fromX, Y: fromY, Button: tea.MouseLeft})
	app.screen()
	app.send(tea.MouseMotionMsg{X: toX + ansi.StringWidth(to) - 1, Y: toY, Button: tea.MouseLeft})
	return app.copied(app.send(tea.MouseReleaseMsg{X: toX + ansi.StringWidth(to) - 1, Y: toY, Button: tea.MouseLeft}))
}

// resultOf runs a command without the timer of an animation that may come with it.
func resultOf(cmd tea.Cmd) tea.Msg {
	result := cmd()
	if batch, ok := result.(tea.BatchMsg); ok {
		return batch[0]()
	}
	return result
}

// copied returns the text that a command writes to the clipboard, and ends the copy.
func (app *testApp) copied(cmd tea.Cmd) string {
	app.t.Helper()
	if !app.model.CopyInProgress || cmd == nil {
		return ""
	}
	msg, ok := resultOf(cmd).(types.CopyFinishedMsg)
	if !ok {
		app.t.Fatal("the command does not copy")
	}
	msg.Err = nil // there may be no clipboard here
	app.send(msg)
	return msg.Value
}

func openDiff(t *testing.T) *testApp {
	app := newTestApp(t, func(app *testApp) {
		app.commit("code.go", "func a() {\n}\n", "first")
		app.write("code.go", "func a() {\n\tone()\n\ttwo()\n}\n")
	})
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.settle()
	return app
}

func TestDraggingOverADiffCopiesIt(t *testing.T) {
	app := openDiff(t)
	if got := app.dragText("one()", "one()"); got != "one()" {
		t.Fatalf("one word: copied %q", got)
	}
	if got := app.dragText("two()", "one()"); got != "\tone()\n\ttwo()" {
		t.Fatalf("two lines: copied %q", got)
	}
	app.press("esc")
	if textview.HasSelection(app.model) || app.model.CurrentSelectedComponent != constant.DetailComponentPanel {
		t.Fatal("esc does more or less than end the highlight")
	}
	app.click(60, 10)
	if textview.HasSelection(app.model) || app.model.CopyInProgress {
		t.Fatal("a click marks or copies text")
	}
	if app.press("L"); !app.model.IsLineEditingState.Load() {
		t.Fatal("the lines cannot be edited")
	}
	if got := app.dragText("one()", "two()"); got != "\tone()\n\ttwo()" {
		t.Fatalf("while lines are edited: copied %q", got)
	}
}

func TestTheKeysMarkAndCopyLines(t *testing.T) {
	app := openDiff(t)
	app.press("enter", "v", "end")
	lines := strings.Split(ansi.Strip(strings.Join(app.model.Details[0].Diff, "\n")), "\n")
	for range lines {
		if lines[app.model.Selection.End.Line] != "+\ttwo()" {
			app.press("up")
		}
	}
	if line := hintLine(app); !strings.Contains(line, "[y] copy") {
		t.Fatalf("the hint line is %q", line)
	}
	app.checkScreen("marking with the keys")
	got := app.copied(app.send(keyPress(t, "y")))
	if want := strings.Join(lines[:app.model.Selection.End.Line+1], "\n"); got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}

	app.press("v", "v", "v")
	if app.model.Selection.State != types.SelectionByKeys {
		t.Fatal("v does not start and end the marking")
	}
	app.press("2")
	if textview.HasSelection(app.model) || app.model.CurrentSelectedComponent != constant.ModifiedFilesComponentPanel {
		t.Fatal("another key does not end the marking and do its own work")
	}
}

func TestAMarkEndsWhenItsTextChanges(t *testing.T) {
	app := openDiff(t)
	app.press("enter", "v", "down")
	app.refresh()
	if !textview.HasSelection(app.model) {
		t.Fatal("a refresh without a change ends the marking")
	}
	app.write("code.go", "func b() {\n}\n")
	app.refresh()
	if textview.HasSelection(app.model) {
		t.Fatal("the marked text is gone and the mark stays")
	}
}

func TestTheTextOfAPopUpCanBeCopied(t *testing.T) {
	app := newTestApp(t, manyCommits)
	output.OpenFailed(app.model, "a title", []string{"first line", strings.Repeat("wrapped ", 40) + "end", "last line"})
	if got := app.dragText("first line", "wrapped"); got != "first line\n"+strings.Repeat("wrapped ", 40)+"end" {
		t.Fatalf("copied %q", got)
	}
	app.press("v")
	app.checkScreen("marking in a popup")
	if got := app.copied(app.send(keyPress(t, "y"))); got != "first line" {
		t.Fatalf("copied %q", got)
	}
	app.press("esc")
	app.wantPopUp((*output.PopUp)(nil))
	app.press("v")
	app.model.PopUp = nil
	if textview.HasSelection(app.model) {
		t.Fatal("the mark outlives the popup")
	}
}

func TestTheLogCanBeCopied(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.model.GittiLogger.RegisterNewLog("SOMETHING", "", "WARN", "a warning to copy", false)
	app.settle()
	if got := app.dragText("a warning", "a warning"); got != "a warning" {
		t.Fatalf("copied %q", got)
	}
}

func TestTheTerminalGetsTheTextWithoutAClipboard(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_TTY", "")
	app := newTestApp(t, manyCommits)
	app.model.Motion.NextTick = time.Now().Add(time.Second)
	isSent := func(cmd tea.Cmd) bool { return cmd != nil && fmt.Sprint(resultOf(cmd)) == "the text" }
	if isSent(app.send(types.CopyFinishedMsg{Value: "the text"})) {
		t.Fatal("the text is sent to the terminal though it is in the clipboard")
	}
	if !isSent(app.send(types.CopyFinishedMsg{Value: "the text", Err: errors.New("no clipboard here")})) {
		t.Fatal("the text is lost")
	}
	app.settle()
	if screen := app.screen(); !strings.Contains(screen, "no clipboard here") || !strings.Contains(screen, "sent to the terminal") {
		t.Fatalf("the log does not tell what happened\n%s", screen)
	}
	t.Setenv("SSH_CONNECTION", "1.2.3.4 5 6.7.8.9 22")
	if !isSent(app.send(types.CopyFinishedMsg{Value: "the text"})) {
		t.Fatal("over SSH the text only gets to the other computer")
	}
}

func TestPastedTextGoesToTheInputThatAskedForIt(t *testing.T) {
	app := openDiff(t)
	app.press("c")
	popUp := app.model.PopUp
	inputs := popUp.(types.InputPopUp).Inputs()
	title, description := inputs[0], inputs[1]
	wantValues := func(when string, wantTitle string, wantDescription string) {
		t.Helper()
		if title.Value() != wantTitle || description.Value() != wantDescription {
			t.Fatalf("%s: the title is %q and the description %q", when, title.Value(), description.Value())
		}
	}
	app.send(types.ClipboardReadMsg{PopUp: popUp, Input: title, Content: "text\n"})
	wantValues("pasted", "text", "")

	app.press("tab")
	app.send(types.ClipboardReadMsg{PopUp: popUp, Input: title, Content: " and more\n"})
	wantValues("the focus has moved to the description", "text and more", "")
	if title.Focused() || !description.Focused() {
		t.Fatal("the paste moved the focus")
	}
	app.press("x")
	app.send(types.ClipboardReadMsg{PopUp: popUp, Input: description, Content: "1\r\n2"})
	wantValues("pasted into the description", "text and more", "x1\n2")

	app.send(types.ClipboardReadMsg{PopUp: popUp, Input: title, Err: errors.New("no clipboard")})
	app.press("esc")
	app.send(types.ClipboardReadMsg{PopUp: popUp, Input: title, Content: "late"})
	wantValues("the popup is closed", "text and more", "x1\n2")
}

// ctrl+p remembers the input at the moment of the key.
func TestCtrlPAsksForTheFocusedInput(t *testing.T) {
	app := newTestApp(t)
	app.press("c")
	inputs := app.model.PopUp.(types.InputPopUp).Inputs()
	for i, input := range inputs {
		readClipboard := app.send(keyPress(t, "ctrl+p"))
		app.press("tab") // before the clipboard is read
		read, ok := resultOf(readClipboard).(types.ClipboardReadMsg)
		if !ok || read.Input != input || read.PopUp != app.model.PopUp {
			t.Fatalf("input %d: got %+v", i, read)
		}
	}
}
