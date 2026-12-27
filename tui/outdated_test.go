package tui

import (
	"testing"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/types"
)

// The result of a cancelled run can arrive after the user has started the next one in the same
// popup. It must not end the new run.
func TestTheResultOfACancelledRunIsIgnored(t *testing.T) {
	result := func(app *testApp, event string, data any) {
		app.send(types.GittiTuiUpdateMsg{Event: event, Data: data})
	}
	t.Run("commit", func(t *testing.T) {
		app := newTestApp(t)
		app.press("c")
		popUp := app.model.PopUp.(*commitPopUp.GitCommitPopUpModel)
		start := func() {
			popUp.MessageTextInput.SetValue("message")
			popUp.Run++
			popUp.IsProcessing.Store(true)
		}
		start()
		data := types.GitCommitResultEventDataStructure{PopUpRun: types.PopUpRun{PopUp: popUp, Run: popUp.Run}, Success: true}
		app.press("esc", "c")
		result(app, constant.GIT_COMMIT_RESULT_EVENT, data)
		if popUp.ProcessSuccess.Load() || popUp.MessageTextInput.Value() != "message" {
			t.Fatal("the cancelled run counts as finished")
		}
		start()
		result(app, constant.GIT_COMMIT_RESULT_EVENT, data)
		if !popUp.IsProcessing.Load() || popUp.MessageTextInput.Value() != "message" {
			t.Fatal("the cancelled run ended the new one")
		}
		data.Run = popUp.Run
		result(app, constant.GIT_COMMIT_RESULT_EVENT, data)
		if popUp.IsProcessing.Load() || !popUp.ProcessSuccess.Load() {
			t.Fatal("the result of the new run is not shown")
		}
	})
	t.Run("add remote", func(t *testing.T) {
		app := newTestApp(t)
		remotePopUp.OpenAddRemote(app.model)
		popUp := app.model.PopUp.(*remotePopUp.AddRemotePromptPopUpModel)
		popUp.Run = 3
		popUp.IsProcessing.Store(true)
		data := types.GitAddRemoteResultEventDataStructure{PopUpRun: types.PopUpRun{PopUp: popUp, Run: 1}}
		result(app, constant.GIT_ADD_REMOTE_RESULT_EVENT, data)
		if !popUp.IsProcessing.Load() || popUp.HasError.Load() {
			t.Fatal("the cancelled run ended the new one")
		}
	})
}

func TestCommitsForAClosedRebasePopUpAreIgnored(t *testing.T) {
	app := newTestApp(t)
	rebasePopUp.InitInteractiveRebaseRewordSelectionPopUpModel(app.model)
	closed := app.model.PopUp
	app.settle()
	rebasePopUp.InitInteractiveRebaseRewordSelectionPopUpModel(app.model)
	popUp := app.model.PopUp.(*rebasePopUp.InteractiveRebaseRewordSelectionPopUpModel)
	app.settle()
	app.send(types.GittiTuiUpdateMsg{
		Event: constant.INTERACTIVE_REBASE_REWORD_FETCH_COMMITS_INFO_EVENT,
		Data:  types.InteractiveRebaseFetchCommitInfoListEventDataStructure{PopUp: closed},
	})
	if len(popUp.OriginalRetrievedCommitList) != 1 {
		t.Fatalf("the popup shows %d commits, want its own one", len(popUp.OriginalRetrievedCommitList))
	}
}

func TestTheAmendPopUpIsNotOpenedForAnotherWorktree(t *testing.T) {
	app := newTestApp(t)
	latest := types.LatestCommitReadEventDataStructure{GitCommit: &git.GitCommit{}}
	app.send(types.GittiTuiUpdateMsg{Event: constant.LATEST_COMMIT_MESSAGE_READ_EVENT, Data: latest})
	if app.model.PopUp != nil {
		t.Fatal("the popup shows a commit of another worktree")
	}
	app.press("A")
	app.wantPopUp((*commitPopUp.GitAmendCommitPopUpModel)(nil))
}
