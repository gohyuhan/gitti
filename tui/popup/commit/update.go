package commit

import (
	"strings"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Sync the commit output viewport content and scroll position from the latest
//	git commit output lines. Called whenever the underlying output buffer changes
//	during an in-progress or completed commit operation.
//
// ------------------------------------
func UpdatePopUpCommitOutputViewPort(m *types.GittiModel) {
	popUp, ok := m.PopUp.(*GitCommitPopUpModel)
	if ok {
		popUp.GitCommitOutputViewport.SetWidth(utils.PopUpWidth(m) - 4)
		popUp.GitCommitOutputViewport.SetYOffset(popUp.GitCommitOutputViewport.YOffset())
		var gitCommitOutputLogString strings.Builder
		logs := m.GitOperations.GitCommit.GitCommitOutput()
		for _, line := range logs {
			logLine := style.NewStyle.Render(line)
			gitCommitOutputLogString.WriteString(logLine)
			gitCommitOutputLogString.WriteRune('\n')
		}
		textview.SetText(m, &popUp.GitCommitOutputViewport, gitCommitOutputLogString.String())
		popUp.GitCommitOutputViewport.PageDown()
	}
}

// ------------------------------------
//
//	Sync the amend-commit output viewport content and scroll position from the
//	latest git commit output lines, including output from pre-commit and
//	post-commit hooks. Called whenever the output buffer changes during an
//	in-progress or completed amend operation.
//
// ------------------------------------
func UpdatePopUpAmendCommitOutputViewPort(m *types.GittiModel) {
	popUp, ok := m.PopUp.(*GitAmendCommitPopUpModel)
	if ok {
		popUp.GitAmendCommitOutputViewport.SetWidth(utils.PopUpWidth(m) - 4)
		popUp.GitAmendCommitOutputViewport.SetYOffset(popUp.GitAmendCommitOutputViewport.YOffset())
		var gitCommitOutputLogString strings.Builder
		logs := m.GitOperations.GitCommit.GitCommitOutput()
		for _, line := range logs {
			logLine := style.NewStyle.Render(line)
			gitCommitOutputLogString.WriteString(logLine)
			gitCommitOutputLogString.WriteRune('\n')
		}
		textview.SetText(m, &popUp.GitAmendCommitOutputViewport, gitCommitOutputLogString.String())
		popUp.GitAmendCommitOutputViewport.PageDown()
	}
}

// ------------------------------------
//
//	Handle the async git commit result event. Clears the IsProcessing flag and
//	resets both text inputs on success; sets HasError on failure. No-ops if the
//	popup is not the active commit popup or the result is of an
//	older or cancelled run.
//
// ------------------------------------
func UpdateGitCommitResultEvent(m *types.GittiModel, data types.GitCommitResultEventDataStructure) {
	popUp, ok := m.PopUp.(*GitCommitPopUpModel)
	if !ok || (types.PopUpRun{PopUp: popUp, Run: popUp.Run}) != data.PopUpRun {
		return
	}

	popUp.IsProcessing.Store(false)
	if data.Success {
		popUp.HasError.Store(false)
		popUp.ProcessSuccess.Store(true)
		popUp.MessageTextInput.Reset()
		popUp.DescriptionTextAreaInput.Reset()
		motion.Play(m, types.Effect{Animation: settings.AnimationCommit, PopUp: popUp})
		return
	}

	popUp.HasError.Store(true)
	popUp.ProcessSuccess.Store(false)
}

// ------------------------------------
//
//	Handle the async git amend-commit result event. Clears the IsProcessing flag
//	and resets both text inputs on success; sets HasError on failure. No-ops if
//	the popup is not the active amend-commit popup or the result is of an
//	older or cancelled run.
//
// ------------------------------------
func UpdateGitAmendCommitResultEvent(m *types.GittiModel, data types.GitAmendCommitResultEventDataStructure) {
	popUp, ok := m.PopUp.(*GitAmendCommitPopUpModel)
	if !ok || (types.PopUpRun{PopUp: popUp, Run: popUp.Run}) != data.PopUpRun {
		return
	}

	popUp.IsProcessing.Store(false)
	if data.Success {
		popUp.HasError.Store(false)
		popUp.ProcessSuccess.Store(true)
		popUp.MessageTextInput.Reset()
		popUp.DescriptionTextAreaInput.Reset()
		motion.Play(m, types.Effect{Animation: settings.AnimationCommit, PopUp: popUp})
		return
	}

	popUp.HasError.Store(true)
	popUp.ProcessSuccess.Store(false)
}
