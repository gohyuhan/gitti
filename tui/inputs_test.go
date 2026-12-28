package tui

import (
	"testing"

	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"

	"github.com/gohyuhan/gitti/tui/types"
)

func TestTabMovesThroughTheInputsOfEveryPopUp(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, popUp := range everyPopUp(app) {
		app.open(popUp)
		model, hasInputs := app.model.PopUp.(types.InputPopUp)
		if !hasInputs {
			continue
		}
		wantFocus := func(action string, index int) {
			t.Helper()
			for i, input := range model.Inputs() {
				before := input.Value()
				if input.Focused() != (i == index) {
					t.Fatalf("%s: after %s input %d has the focus: %t", popUp.name, action, i, input.Focused())
				}
				app.send(keyPress(t, "z"))
				if isChanged := input.Value() != before; isChanged != (i == index) {
					t.Fatalf("%s: after %s a letter changes input %d: %t", popUp.name, action, i, isChanged)
				}
			}
		}
		last := len(model.Inputs()) - 1
		wantFocus("opening", 0)
		app.send(keyPress(t, "shift+tab"))
		wantFocus("shift+tab at the first input", 0)
		for i := range model.Inputs() {
			app.send(keyPress(t, "tab"))
			wantFocus("tab", min(i+1, last))
		}
		for i := last - 1; i >= 0; i-- {
			app.send(keyPress(t, "shift+tab"))
			wantFocus("shift+tab", i)
		}
	}
}

func TestAmendShowsTheLatestCommit(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("b.txt", "b\n", "the title\n\nthe description")
	})
	app.press("A")
	app.wantPopUp((*commitPopUp.GitAmendCommitPopUpModel)(nil))
	inputs := app.model.PopUp.(types.InputPopUp).Inputs()
	if inputs[0].Value() != "the title" || inputs[1].Value() != "the description" {
		t.Fatalf("the inputs are %q and %q", inputs[0].Value(), inputs[1].Value())
	}
	app.press("esc")

	// a popup that was opened before git answered stays
	app.send(keyPress(t, "A"))
	app.send(keyPress(t, "c"))
	app.settle()
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
}

func TestAClosedCommitPopUpKeepsItsText(t *testing.T) {
	app := newTestApp(t)
	app.press("c")
	app.typeText("half a title")
	app.press("esc", "?", "esc", "c")
	if got := app.model.PopUp.(types.InputPopUp).Inputs()[0].Value(); got != "half a title" {
		t.Fatalf("the title is %q", got)
	}
}
