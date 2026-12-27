package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
)

func (app *testApp) detail() string {
	return ansi.Strip(app.model.DetailPanelViewport.GetContent())
}

func TestASelectedBranchShowsItsLatestCommits(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.git("checkout", "-q", "-b", "topic")
		for i := range 60 {
			app.git("commit", "-q", "--allow-empty", "-m", fmt.Sprintf("topic %02d", i))
		}
		app.git("commit", "-q", "--allow-empty", "-m", "odd \x1b[2J subject")
		app.git("checkout", "-q", "main")
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.waitFor("history of main", func() bool { return strings.Contains(app.detail(), "[ main ]") })
	if detail := app.detail(); strings.Contains(detail, "topic 5") || !strings.Contains(detail, "first commit") {
		t.Fatalf("main shows:\n%s", detail)
	}
	app.press("down")
	app.waitFor("history of topic", func() bool { return strings.Contains(app.detail(), "[ topic ]") })
	detail := app.detail()
	if got := strings.Count(detail, "topic ") - 1; got < 49 || strings.Contains(detail, "topic 10") {
		t.Fatalf("topic does not show its latest 50 commits:\n%s", detail)
	}
	if strings.Contains(app.model.DetailPanelViewport.GetContent(), "\x1b[2J") {
		t.Fatal("a commit subject can clear the terminal")
	}

	app.git("commit", "-q", "--allow-empty", "-m", "new on main")
	app.press("up")
	app.refresh()
	app.waitFor("the new commit", func() bool { return strings.Contains(app.detail(), "new on main") })
}

func TestADetachedHeadShowsItsCommits(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.git("checkout", "-q", "--detach") })
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.waitFor("history", func() bool { return strings.Contains(app.detail(), "first commit") })
}
