package services

import (
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	For Removal of Remote
//
// ------------------------------------
func GitRemoveRemoteService(m *types.GittiModel, remoteName string) {
	runAnimatedGitOperation(m, settings.AnimationDelete, func() error {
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
