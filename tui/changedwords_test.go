package tui

import (
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
)

func TestTheDetailsHighlightChangedWords(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("code.go", "func a() {\n\treturn first\n}\n", "first")
		app.commit("code.go", "func a() {\n\treturn second\n}\n", "second")
		app.write("code.go", "func a() {\n\treturn third\n}\n")
	})
	for component, word := range map[string]string{
		constant.ModifiedFilesComponentPanel:     "third",
		constant.CommitLogOrRefLogComponentPanel: "second",
	} {
		app.selectPanel(component)
		app.settle()
		if view := app.View().Content; !strings.Contains(view, "\x1b[7m"+word+"\x1b[") || strings.Contains(view, "\x1b[7mreturn") {
			t.Errorf("%s: %q is not highlighted, or more is\n%q", component, word, view)
		}
	}

	// the lines are still the ones of git
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.settle()
	app.press("enter", "L", "end")
	for _, line := range app.model.Details[0].Diff {
		if strings.Contains(line, "\x1b[7m") {
			t.Errorf("the diff that is staged is changed: %q", line)
		}
	}
	for app.model.Details[0].Line > 0 && !strings.Contains(app.model.Details[0].Diff[app.model.Details[0].Line], "third") {
		app.press("up")
	}
	app.press("space")
	if got := app.git("diff", "--cached"); !strings.Contains(got, "+\treturn third") || strings.Contains(got, "-\treturn second") {
		t.Errorf("staged:\n%s", got)
	}
}
