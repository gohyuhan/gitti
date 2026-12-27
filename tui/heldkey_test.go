package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gohyuhan/gitti/tui/constant"
)

func TestAHeldKeyReadsOnlyTheCommitWhereItStops(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.manyCommits("main", 30) })
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	trace := filepath.Join(t.TempDir(), "trace")
	t.Setenv("GIT_TRACE", trace)
	for range 20 {
		app.send(keyPress(t, "down"))
		time.Sleep(30 * time.Millisecond)
	}
	app.settle()
	selected := app.model.CurrentRepoCommitLogInfoList.SelectedItem().FilterValue()
	if hash := strings.Fields(selected)[0]; !strings.Contains(app.model.Details[0].Viewport.GetContent(), hash) {
		t.Errorf("the details do not show commit %s", hash)
	}
	output, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	// the first press reads at once, and so may a press after a pause of a slow machine
	if count := strings.Count(string(output), "'show'") + strings.Count(string(output), " show "); count == 0 || count > 10 {
		t.Errorf("20 presses start git show %d times", count)
	}
}
