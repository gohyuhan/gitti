package tui

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	"github.com/gohyuhan/gitti/tui/popup/confirm"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/types"
)

var colorSequence = regexp.MustCompile("\x1b\\[[0-9:;]*m")

// wantOnlyColors fails the test when the screen holds anything that a terminal obeys besides
// colors, or a line of the wrong width.
func (app *testApp) wantOnlyColors(where string) {
	app.t.Helper()
	for i, line := range strings.Split(app.View().Content, "\n") {
		if rest := colorSequence.ReplaceAllString(line, ""); strings.ContainsFunc(rest, func(character rune) bool { return character < ' ' || character >= 0x7f && character < 0xa0 }) {
			app.t.Errorf("%s: line %d has more than colors: %q", where, i, rest)
		}
		if width := ansi.StringWidth(line); width != app.model.Width {
			app.t.Errorf("%s: line %d is %d wide: %q", where, i, width, ansi.Strip(line))
		}
	}
}

// Everything in a repository can be written by a stranger.
func TestNoEscapeSequenceOfARepositoryReachesTheTerminal(t *testing.T) {
	for name, hostile := range map[string]string{
		"device control":     "\x1bPevil\x1b\\",
		"tmux passthrough":   "\x1bPtmux;\x1b\x1b]52;c;evil\x07\x1b\\",
		"application":        "\x1b_Gevil\x1b\\",
		"one character form": "\u0090evil\u009c",
		"not closed":         "\x1bPevil",
		"title and clear":    "\x1b]0;evil\x07\x1b[2J\x1b[1;1H",
		"mark of a popup":    "\x1b[0z\x1b[1z",
	} {
		t.Run(name, func(t *testing.T) {
			app := newTestApp(t, func(app *testApp) {
				app.write("a.txt", "one\nx"+hostile+"END\n")
				commit := exec.Command("git", "-c", "user.name=who"+hostile+"END", "commit", "-qam", "subject"+hostile+"END\n\nbody "+hostile+"END")
				commit.Dir = app.dir
				if output, err := commit.CombinedOutput(); err != nil {
					t.Fatalf("%s: %s", err, output)
				}
				app.git("tag", "-a", "v1", "-m", "tag "+hostile+"END")
				app.write("a.txt", "stash"+hostile+"END\n")
				app.git("stash", "push", "-q", "-m", "stash"+hostile+"END")
				app.write("a.txt", "work"+hostile+"END\n")
			})
			for _, panel := range []string{
				constant.ModifiedFilesComponentPanel, constant.CommitLogOrRefLogComponentPanel,
				constant.StashComponentPanel, constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel,
			} {
				app.selectPanel(panel)
				app.settle()
				app.wantOnlyColors(panel)
				if detail := app.model.Details[0].Viewport.View(); panel != constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel && !strings.Contains(detail, "END") {
					t.Errorf("%s: the text behind the sequence is missing:\n%s", panel, detail)
				}
			}
			app.press(">") // the tags
			app.settle()
			app.wantOnlyColors("tag")

			app.press("b")
			app.press("enter")
			app.wantPopUp((*blamePopUp.BlamePopUpModel)(nil))
			app.wantOnlyColors("blame")
			for _, popUp := range everyPopUp(app) {
				app.open(popUp)
				app.wantOnlyColors(popUp.name)
				app.model.PopUp = nil
			}

			outputPopUp.OpenFailed(app.model, "Git Push", []string{"remote: a" + hostile + "END", "second line"})
			app.wantOnlyColors("output popup")
			if screen := app.screen(); !strings.Contains(screen, "END") || !strings.Contains(screen, "second line") {
				t.Errorf("the output popup hides text:\n%s", screen)
			}
			app.model.PopUp = nil

			failure := &git.OperationError{Command: "git switch" + hostile, Output: []string{"error: " + hostile + "END"}}
			app.send(types.GittiTuiUpdateMsg{Event: constant.GIT_OPERATION_FAILED_EVENT, Data: types.GitOperationFailure{Err: failure}})
			app.wantOnlyColors("failure popup")
			if !strings.Contains(app.screen(), "END") {
				t.Errorf("the failure popup hides text:\n%s", app.screen())
			}
		})
	}
}

// Hooks and linters print in color.
func TestTheOutputOfGitKeepsItsColors(t *testing.T) {
	app := newTestApp(t)
	const red = "\x1b[31mlint failed\x1b[0m"
	outputPopUp.OpenFailed(app.model, "Git Push", []string{red})
	if !strings.Contains(app.View().Content, "\x1b[31mlint failed") {
		t.Errorf("the output popup shows:\n%q", app.screen())
	}
	app.model.PopUp = nil
	failure := &git.OperationError{Command: "git merge", Output: []string{red}}
	app.send(types.GittiTuiUpdateMsg{Event: constant.GIT_OPERATION_FAILED_EVENT, Data: types.GitOperationFailure{Err: failure}})
	if !strings.Contains(app.View().Content, "\x1b[31mlint failed") {
		t.Errorf("the failure popup shows:\n%s", app.screen())
	}
}

// The whole screen is cleaned, so a text that a popup shows as it is does no harm either.
func TestNoEscapeSequenceOfAPopUpReachesTheTerminal(t *testing.T) {
	app := newTestApp(t)
	confirm.Open(app.model, "delete \x1bPevil\x1b\\this?", nil, nil)
	app.wantOnlyColors("question")
	if !strings.Contains(app.screen(), "delete this?") {
		t.Errorf("the question is missing:\n%s", app.screen())
	}
}
