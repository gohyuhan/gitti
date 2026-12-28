package tui

import (
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/types"
)

// Parts of the page that did not change are not drawn again. That must never show.
func TestReusedPartsLookLikeANewDrawing(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.manyCommits("main", 60)
		app.write("語 wide 文字.txt", strings.Repeat("寬い line 語 of text\n", 200))
		app.write("a.txt", strings.Repeat("some line\n", 50))
		app.git("add", "a.txt")
		app.write("a.txt", strings.Repeat("other line\n", 60))
		app.git("branch", "other")
		app.git("tag", "v1")
	})
	random := rand.New(rand.NewPCG(1, 2))
	compare := func(action string) {
		t.Helper()
		app.model.Motion = types.Motion{} // a message that fades differs between two drawings
		reused := layout.GittiMainPageView(app.model)
		app.model.Drawing = types.Drawing{}
		if layout.GittiMainPageView(app.model) != reused {
			t.Fatalf("after %s the page is\n%s\nand drawn anew\n%s", action, reused, layout.GittiMainPageView(app.model))
		}
	}
	// the parts are kept for some actions, so that they can become outdated
	walk := func(keys string, steps int) {
		t.Helper()
		for range steps {
			for range random.IntN(3) {
				app.press(strings.Fields(keys)[random.IntN(len(strings.Fields(keys)))])
				layout.GittiMainPageView(app.model)
			}
			if random.IntN(6) == 0 {
				app.send(tea.WindowSizeMsg{Width: 90 + random.IntN(100), Height: 24 + random.IntN(40)})
				compare("a resize")
				continue
			}
			key := strings.Fields(keys)[random.IntN(len(strings.Fields(keys)))]
			app.press(key)
			compare(key)
		}
	}

	walk("1 2 3 4 5 down up down up [ ] enter esc esc ? pgdown pgup end home left right c B y + - tab", 50)

	for app.model.PopUp != nil || app.model.CurrentSelectedComponent != constant.ModifiedFilesComponentPanel {
		app.press("esc")
		app.press("2")
	}
	app.press("end", "home", "enter", "L")
	if !app.model.IsLineEditingState.Load() {
		t.Fatal("the lines cannot be edited")
	}
	walk("down up pgdown pgup end home left right", 25)
	if !app.model.IsLineEditingState.Load() || !app.model.ShowDetailPanelTwo.Load() {
		t.Fatal("the walk left the two panels of the line editing")
	}
}
