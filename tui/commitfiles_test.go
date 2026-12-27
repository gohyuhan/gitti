package tui

import (
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

func TestTheFilesOfACommitAreReadInTheBackground(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.commit("one.txt", "1", "first")
		app.commit("two.txt", "2", "second")
	})
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.send(keyPress(t, "enter"))
	if app.model.CurrentSelectedComponent != constant.CommitFilesComponentPanel || len(app.model.CurrentRepoCommitFilesList.Items()) != 0 {
		t.Error("the panel does not open before its files are read")
	}
	app.settle()
	files := app.model.CurrentRepoCommitFilesList.Items()
	if len(files) != 1 || files[0].FilterValue() != "two.txt" {
		t.Fatalf("the panel shows %v", files)
	}

	// files that arrive after the panel was closed are not shown
	app.press("esc")
	late := types.CommitFilesReadEventDataStructure{CommitHash: "gone", Files: files}
	app.send(types.GittiTuiUpdateMsg{Event: constant.COMMIT_FILES_READ_EVENT, Data: late})
	if len(app.model.CommitFilesCache) != 0 || app.model.CurrentSelectedComponent != constant.CommitLogOrRefLogComponentPanel {
		t.Error("late files open the panel again")
	}
}
