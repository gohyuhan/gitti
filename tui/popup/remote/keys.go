package remote

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *ChooseRemotePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseRemotePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if remote, ok := popUp.RemoteList.SelectedItem().(GitRemoteItem); ok {
		return popUp.Choose(m, remote.Name)
	}
	return nil
}

func (popUp *RemoveRemoteConfirmationPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *RemoveRemoteConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	services.GitRemoveRemoteService(m, popUp.RemoteName)
	m.PopUp = nil
	return nil
}

func (popUp *RemoteAsTrackingUpstreamConfirmationPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *RemoteAsTrackingUpstreamConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	services.GitSetRemoteAsTrackingUpstreamService(m, popUp.RemoteName)
	m.PopUp = nil
	return nil
}

func (popUp *AddRemotePromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.Close: popUp.cancel}
}

func (popUp *AddRemotePromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	types.FocusInput(popUp, &popUp.RemoteNameTextInput)
	if !popUp.IsProcessing.Load() && utf8.RuneCountInString(popUp.RemoteNameTextInput.Value()) > 0 && utf8.RuneCountInString(popUp.RemoteUrlTextInput.Value()) > 0 {
		popUp.start(m)
	}
	return nil
}

func (popUp *EditRemotePromptPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *EditRemotePromptPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	// trimmed so "origin " is treated as an unchanged "origin" instead of a rename
	newRemoteName := strings.TrimSpace(popUp.NewRemoteNameTextInput.Value())
	newRemoteUrl := strings.TrimSpace(popUp.NewRemoteUrlTextInput.Value())

	services.GitEditRemoteNameAndUrlService(m, popUp.OldRemoteName, newRemoteName, popUp.OldRemoteUrl, newRemoteUrl)
	m.PopUp = nil
	return nil
}

// ------------------------------------
//
//	Add the remote in the background, the output is shown in the popup
//
// ------------------------------------
func (popUp *AddRemotePromptPopUpModel) start(m *types.GittiModel) {
	ctx, cancel := context.WithCancel(context.Background())
	popUp.CancelFunc = cancel
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	popUp.IsProcessing.Store(true)
	popUp.Run++
	run := types.PopUpRun{PopUp: popUp, Run: popUp.Run}

	// only an untouched input is ignored; whitespace-only values go on so git/the url check report them
	if len(popUp.RemoteNameTextInput.Value()) < 1 || len(popUp.RemoteUrlTextInput.Value()) < 1 {
		popUp.IsProcessing.Store(false)
		cancel()
		return
	}
	remoteName := strings.TrimSpace(popUp.RemoteNameTextInput.Value())
	remoteUrl := strings.TrimSpace(popUp.RemoteUrlTextInput.Value())

	go func(ctx context.Context, remoteName string, remoteUrl string) {
		defer cancel()

		gitAddRemoteResult, exitStatusCode := m.GitOperations.GitRemote.GitAddRemote(ctx, remoteName, remoteUrl)
		if exitStatusCode == 0 {
			gitAddRemoteResult = append(gitAddRemoteResult, fmt.Sprintf(i18n.LANGUAGEMAPPING.AddRemotePopUpRemoteAddSuccess, remoteName, remoteUrl))
		}

		data := types.GitAddRemoteResultEventDataStructure{
			PopUpRun: run,
			Result:   gitAddRemoteResult,
			Success:  exitStatusCode == 0,
		}
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.GIT_ADD_REMOTE_RESULT_EVENT,
			Data:  data,
		}
	}(ctx, remoteName, remoteUrl)
}

// ------------------------------------
//
//	Stop adding the remote and close the popup
//
// ------------------------------------
func (popUp *AddRemotePromptPopUpModel) cancel(m *types.GittiModel) tea.Cmd {
	popUp.Run++ // the result of the cancelled run is ignored
	if popUp.CancelFunc != nil {
		popUp.CancelFunc() // Cancel the context, which terminates the command and goroutine
	}

	m.PopUp = nil
	m.AddRemoteDraft = popUp
	textview.SetText(m, &popUp.AddRemoteOutputViewport, "") // set the git commit output viewport to nothing
	popUp.IsProcessing.Store(false)
	popUp.HasError.Store(false)
	popUp.ProcessSuccess.Store(false)
	return nil
}
