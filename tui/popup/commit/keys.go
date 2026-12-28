package commit

import (
	"context"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *GitResetLatestCommitTypeOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitResetLatestCommitTypeOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedResetLatestCommitType := popUp.ResetLatestCommitTypeOptionList.SelectedItem()
	if selectedResetLatestCommitType != nil {
		resetType := selectedResetLatestCommitType.(GitResetLatestCommitTypeOptionItem).ResetType
		InitGitResetLatestCommitConfirmPromptPopUpModel(m, resetType)
	}
	return nil
}

func (popUp *GitResetLatestCommitConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitResetLatestCommitConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedResetLatestCommitType := popUp.GitResetLatestCommitType
	services.GitResetLatestCommitService(m, selectedResetLatestCommitType)
	m.PopUp = nil
	return nil
}

func (popUp *GitResetToSelectedCommitTypeOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitResetToSelectedCommitTypeOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedResetToSelectedCommitType := popUp.ResetToSelectedCommitTypeOptionList.SelectedItem()
	if selectedResetToSelectedCommitType != nil {
		resetType := selectedResetToSelectedCommitType.(GitResetToSelectedCommitTypeOptionItem).ResetType
		InitGitResetToSelectedCommitConfirmPromptPopUpModel(m, resetType, popUp.SelectedCommitHash, popUp.CommitInfoMessage, popUp.CommitInfoAuthor)
	}
	return nil
}

func (popUp *GitResetToSelectedCommitConfirmPromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitResetToSelectedCommitConfirmPromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedResetToSelectedCommitType := popUp.GitResetToSelectedCommitType
	services.GitResetToSelectedCommitService(m, selectedResetToSelectedCommitType, popUp.SelectedCommitHash)
	m.PopUp = nil
	return nil
}

func (popUp *GitCommitPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Submit: popUp.confirm, keymap.Close: popUp.cancel}
}

func (popUp *GitCommitPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	types.FocusInput(popUp, &popUp.MessageTextInput)
	if !popUp.IsProcessing.Load() && utf8.RuneCountInString(popUp.MessageTextInput.Value()) > 0 {
		if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			gitArgs := m.GitOperations.GitCommit.GitCommitWithSigning(popUp.MessageTextInput.Value(), popUp.DescriptionTextAreaInput.Value(), false)
			return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.COMMIT_WITH_SIGNING_OPS)
		}
		popUp.start(m)
		popUp.InitialCommitStarted.Store(true)
		return popUp.Spinner.Tick
	}
	return nil
}

func (popUp *GitAmendCommitPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Submit: popUp.confirm, keymap.Close: popUp.cancel}
}

func (popUp *GitAmendCommitPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	types.FocusInput(popUp, &popUp.MessageTextInput)
	if !popUp.IsProcessing.Load() && utf8.RuneCountInString(popUp.MessageTextInput.Value()) > 0 {
		if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			gitArgs := m.GitOperations.GitCommit.GitCommitWithSigning(popUp.MessageTextInput.Value(), popUp.DescriptionTextAreaInput.Value(), true)
			return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.AMEND_COMMIT_WITH_SIGNING_OPS)
		}
		popUp.start(m)
		popUp.InitialCommitStarted.Store(true)
		return popUp.Spinner.Tick
	}
	return nil
}

// ------------------------------------
//
//	Commit in the background, the output is shown in the popup
//
// ------------------------------------
func (popUp *GitCommitPopUpModel) start(m *types.GittiModel) {
	ctx, cancel := context.WithCancel(context.Background())
	popUp.CancelFunc = cancel
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	popUp.IsProcessing.Store(true)
	popUp.Run++
	run := types.PopUpRun{PopUp: popUp, Run: popUp.Run}
	message := popUp.MessageTextInput.Value()
	description := popUp.DescriptionTextAreaInput.Value()

	go func(ctx context.Context, message string, description string) {
		defer cancel()

		exitStatusCode := m.GitOperations.GitCommit.GitCommit(ctx, message, description, false)
		data := types.GitCommitResultEventDataStructure{
			PopUpRun: run,
			Success:  exitStatusCode == 0,
		}
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.GIT_COMMIT_RESULT_EVENT,
			Data:  data,
		}
	}(ctx, message, description)
}

// ------------------------------------
//
//	Commit in the background, the output is shown in the popup
//
// ------------------------------------
func (popUp *GitAmendCommitPopUpModel) start(m *types.GittiModel) {
	ctx, cancel := context.WithCancel(context.Background())
	popUp.CancelFunc = cancel
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	popUp.IsProcessing.Store(true)
	popUp.Run++
	run := types.PopUpRun{PopUp: popUp, Run: popUp.Run}
	message := popUp.MessageTextInput.Value()
	description := popUp.DescriptionTextAreaInput.Value()

	go func(ctx context.Context, message string, description string) {
		defer cancel()

		exitStatusCode := m.GitOperations.GitCommit.GitCommit(ctx, message, description, true)
		data := types.GitAmendCommitResultEventDataStructure{
			PopUpRun: run,
			Success:  exitStatusCode == 0,
		}
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.GIT_AMEND_COMMIT_RESULT_EVENT,
			Data:  data,
		}
	}(ctx, message, description)
}

// ------------------------------------
//
//	Stop a running commit and close the popup
//
// ------------------------------------
func (popUp *GitCommitPopUpModel) cancel(m *types.GittiModel) tea.Cmd {
	popUp.Run++ // the result of the cancelled run is ignored
	if popUp.CancelFunc != nil {
		popUp.CancelFunc() // Cancel the context, which terminates the command and goroutine
	}
	m.GitOperations.GitCommit.ClearGitCommitOutput() // clear the git commit output log

	m.PopUp = nil
	m.CommitDraft = popUp
	textview.SetText(m, &popUp.GitCommitOutputViewport, "") // set the git commit output viewport to nothing
	popUp.IsProcessing.Store(false)
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	return nil
}

// ------------------------------------
//
//	Stop a running commit and close the popup
//
// ------------------------------------
func (popUp *GitAmendCommitPopUpModel) cancel(m *types.GittiModel) tea.Cmd {
	popUp.Run++ // the result of the cancelled run is ignored
	if popUp.CancelFunc != nil {
		popUp.CancelFunc() // Cancel the context, which terminates the command and goroutine
	}
	m.GitOperations.GitCommit.ClearGitCommitOutput() // clear the git commit output log

	m.PopUp = nil
	textview.SetText(m, &popUp.GitAmendCommitOutputViewport, "") // set the git commit output viewport to nothing
	popUp.IsProcessing.Store(false)
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	return nil
}
