package tui

import (
	"testing"

	commitlogComponent "github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/constant"
)

func TestAFilteredCommitLogDrawsNoLinesBetweenCommits(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("a.txt", "1", "wanted: first")
		app.git("checkout", "-q", "-b", "side")
		app.commit("b.txt", "1", "wanted: side")
		app.git("checkout", "-q", "main")
		app.commit("a.txt", "2", "other")
		app.git("merge", "-q", "--no-ff", "-m", "wanted: merge", "side")
	})
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	graphs := func() string {
		text := ""
		for _, item := range app.model.CurrentRepoCommitLogInfoList.Items() {
			for _, cell := range item.(commitlogComponent.GitCommitLogItem).Graph {
				text += string(cell.Char)
			}
			text += "\n"
		}
		return text
	}
	all := app.model.CurrentRepoCommitLogInfoList.Items()
	complete := graphs()

	app.press("F", "w", "a", "n", "t", "e", "d", "enter")
	if count := len(app.model.CurrentRepoCommitLogInfoList.Items()); count != 3 || len(all) <= count {
		t.Fatalf("the filter shows %d of %d commits, want 3", count, len(all))
	}
	if got, want := graphs(), "◎\n●\n●\n"; got != want {
		t.Errorf("the filtered graph is\n%s\nwant\n%s", got, want)
	}
	app.press("F", "esc")
	if got := graphs(); got != complete {
		t.Errorf("without the filter the graph is\n%s\nwant\n%s", got, complete)
	}
}
