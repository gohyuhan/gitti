package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func (app *testApp) finish(result outputPopUp.Result) {
	app.send(types.GittiTuiUpdateMsg{Event: constant.GIT_OPERATION_RESULT_EVENT, Data: result})
}

func TestTheOutputPopUpShowsTheResultOfItsOperation(t *testing.T) {
	app := newTestApp(t)
	running := &outputPopUp.PopUp{Title: "the title", Waiting: "please wait"}
	ctx, startSpinner := outputPopUp.Open(app.model, running)
	if screen := app.screen(); !strings.Contains(screen, "the title") || !strings.Contains(screen, "please wait") {
		t.Fatalf("a running operation is shown as:\n%s", screen)
	}
	if startSpinner == nil || app.send(startSpinner()) == nil {
		t.Error("the spinner does not turn")
	}
	app.press("esc")
	app.wantPopUp((*outputPopUp.PopUp)(nil))
	if ctx.Err() != nil {
		t.Error("esc stopped an operation that has to finish")
	}

	app.finish(outputPopUp.Result{PopUp: &outputPopUp.PopUp{}, Lines: []string{"another one"}, Success: true})
	if running.State != outputPopUp.Running {
		t.Error("the end of another operation ended this one")
	}
	app.finish(outputPopUp.Result{PopUp: running, Lines: []string{"it broke"}})
	if screen := app.screen(); running.State != outputPopUp.Failed || !strings.Contains(screen, "it broke") || strings.Contains(screen, "please wait") {
		t.Errorf("state %d is shown as:\n%s", running.State, screen)
	}
	app.press("esc")
	app.wantNoPopUp()
}

func TestEscCancelsAnOperationThatCanBeCancelled(t *testing.T) {
	app := newTestApp(t)
	popUp := &outputPopUp.PopUp{CanCancel: true, ReadOutput: func() []string { return []string{"half done"} }}
	ctx, _ := outputPopUp.Open(app.model, popUp)
	outputPopUp.UpdateOutput(app.model)
	if !strings.Contains(app.screen(), "half done") {
		t.Errorf("the output so far is missing:\n%s", app.screen())
	}
	app.press("esc")
	app.wantNoPopUp()
	if ctx.Err() != context.Canceled {
		t.Error("the operation still runs")
	}
	app.finish(outputPopUp.Result{PopUp: popUp, Success: true})
	app.wantNoPopUp()
}

func TestAMergeEndsWithAGreenOrRedPopUp(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.git("checkout", "-q", "-b", "good")
		app.commit("good.txt", "good\n", "good")
		app.git("checkout", "-q", "-b", "bad", "main")
		app.commit("a.txt", "bad\n", "bad")
		app.git("checkout", "-q", "main")
		app.commit("a.txt", "main\n", "main commit")
	})
	// the bad merge comes last: it leaves a conflict behind
	for _, merge := range []struct {
		branch string
		want   outputPopUp.State
	}{{"good", outputPopUp.Succeeded}, {"bad", outputPopUp.Failed}} {
		branch, want := merge.branch, merge.want
		if services.GitMergeService(app.model, []string{branch}) == nil {
			t.Error("the spinner does not start")
		}
		app.waitFor("the merge", func() bool { return app.model.PopUp.(*outputPopUp.PopUp).State != outputPopUp.Running })
		if got := app.model.PopUp.(*outputPopUp.PopUp).State; got != want {
			t.Errorf("merging %s ends in state %d, want %d", branch, got, want)
		}
		if width := lipgloss.Width(app.View().Content); width > app.model.Width {
			t.Errorf("the screen is %d wide", width)
		}
	}
}

func TestTheSearchFollowsTheOutputOfARunningOperation(t *testing.T) {
	app := newTestApp(t)
	lines := []string{"counting", "progress 10%"}
	popUp := &outputPopUp.PopUp{ReadOutput: func() []string { return lines }}
	outputPopUp.Open(app.model, popUp)
	outputPopUp.UpdateOutput(app.model)
	app.screen()
	app.press("/")
	app.press(strings.Split("10%", "")...)
	if !strings.Contains(app.screen(), "1/1") {
		t.Fatalf("10%% is not found:\n%s", app.screen())
	}

	lines = []string{"counting", "progress 20%"} // as many lines as before
	app.send(GitUpdateMsg(git.GIT_REMOTE_PUSH_OUTPUT_UPDATE))
	if matches := app.model.Search.Matches; len(matches) != 0 || app.model.Search.Lines[1] != "progress 20%" {
		t.Fatalf("the search still finds lines %v in %q", matches, app.model.Search.Lines)
	}
	lines = []string{"counting", "progress 100%", "progress 10%"}
	app.finish(outputPopUp.Result{PopUp: popUp, Success: true})
	if matches := app.model.Search.Matches; !slices.Equal(matches, []int{2}) {
		t.Fatalf("the search finds the lines %v", matches)
	}
}
