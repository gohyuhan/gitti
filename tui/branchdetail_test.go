package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
)

func (app *testApp) detail() string {
	return ansi.Strip(app.model.Details[0].Viewport.GetContent())
}

func TestASelectedBranchShowsItsLatestCommits(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.git("checkout", "-q", "-b", "topic")
		app.manyCommits("topic", 60)
		app.git("commit", "-q", "--allow-empty", "-m", "odd \x1b[2J subject")
		app.git("checkout", "-q", "main")
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.waitFor("history of main", func() bool { return app.model.Details[0].Title == "main" })
	if detail := app.detail(); strings.Contains(detail, "topic 5") || !strings.Contains(detail, "first commit") {
		t.Fatalf("main shows:\n%s", detail)
	}
	app.press("down")
	app.waitFor("history of topic", func() bool { return app.model.Details[0].Title == "topic" })
	detail := app.detail()
	if got := strings.Count(detail, "topic "); got != 49 || strings.Contains(detail, "topic 10") {
		t.Fatalf("topic does not show its latest 50 commits:\n%s", detail)
	}
	if strings.Contains(app.model.Details[0].Viewport.GetContent(), "\x1b[2J") {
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
