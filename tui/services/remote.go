package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	For Adding Git Remote
//
// ------------------------------------
func GitAddRemoteService(m *types.GittiModel) {
	popUp, ok := m.PopUpModel.(*remotePopUp.AddRemotePromptPopUpModel)
	if ok {
		ctx, cancel := context.WithCancel(context.Background())
		popUp.CancelFunc = cancel
		popUp.HasError.Store(false)
		popUp.ProcessSuccess.Store(false)
		popUp.IsProcessing.Store(true)
		popUp.IsCancelled.Store(false)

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
				Result:  gitAddRemoteResult,
				Success: exitStatusCode == 0,
			}
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.GIT_ADD_REMOTE_RESULT_EVENT,
				Data:  data,
			}
		}(ctx, remoteName, remoteUrl)
	} else {
		return
	}
}

// ------------------------------------
//
//	Cancel the current add remote operation and clean up pop-up state
//
// ------------------------------------
func GitAddRemoteCancelService(m *types.GittiModel) {
	popUp, ok := m.PopUpModel.(*remotePopUp.AddRemotePromptPopUpModel)
	if ok {
		popUp.IsCancelled.Store(true) // set cancellation flag first to prevent race condition
		if popUp.CancelFunc != nil {
			popUp.CancelFunc() // Cancel the context, which terminates the command and goroutine
		}
	}

	m.ShowPopUp.Store(false) // close the pop up
	m.IsTyping.Store(false)  // reset typing mode
	m.PopUpType = constant.NoPopUp
	if ok {
		popUp.AddRemoteOutputViewport.SetContent("") // set the git commit output viewport to nothing
		popUp.IsProcessing.Store(false)
		popUp.HasError.Store(false)
		popUp.ProcessSuccess.Store(false)
	}
}

// ------------------------------------
//
//	For Removal of Remote
//
// ------------------------------------
func GitRemoveRemoteService(m *types.GittiModel, remoteName string) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitRemote.GitRemoveRemote(remoteName)
	})
}

// ------------------------------------
//
//	For setting remote as tracking upstream
//
// ------------------------------------
func GitSetRemoteAsTrackingUpstreamService(m *types.GittiModel, remoteName string) {
	branchName := m.CheckOutBranch
	runGitOperation(m, func() error {
		return m.GitOperations.GitRemote.GitSetRemoteAsTrackingUpstream(remoteName, branchName)
	})
}

// ------------------------------------
//
//	For editing remote name and url
//
// ------------------------------------
func GitEditRemoteNameAndUrlService(m *types.GittiModel, oldRemoteName string, newRemoteName string, oldRemoteUrl string, newRemoteUrl string) {
	runGitOperation(m, func() error {
		if oldRemoteName != newRemoteName {
			if err := m.GitOperations.GitRemote.GitChangeRemoteName(oldRemoteName, newRemoteName); err != nil {
				return err
			}
		}

		if oldRemoteUrl != newRemoteUrl {
			return m.GitOperations.GitRemote.GitChangeRemoteUrl(newRemoteName, newRemoteUrl)
		}
		return nil
	})
}
