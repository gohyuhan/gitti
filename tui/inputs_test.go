package tui

import (
	"testing"

	"github.com/gohyuhan/gitti/tui/types"
)

func TestTabMovesThroughTheInputsOfEveryPopUp(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, popUp := range everyPopUp(app) {
		app.open(popUp)
		model, hasInputs := app.model.PopUpModel.(types.InputPopUp)
		if hasInputs != popUp.isTyping {
			t.Fatalf("%s: typing is %t, has inputs is %t", popUp.name, popUp.isTyping, hasInputs)
		}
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
