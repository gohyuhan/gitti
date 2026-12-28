package services

import (
	"context"

	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Push the current branch to target
//
// ------------------------------------
func GitRemotePushService(m *types.GittiModel, target git.PushTarget, pushType string) tea.Cmd {
	checkoutBranch := m.CheckOutBranch
	animation := settings.AnimationForcePush
	if pushType == git.PUSH {
		animation = settings.AnimationPush
	}
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation:  animation,
		Title:      i18n.LANGUAGEMAPPING.GitRemotePushPopUpTitle,
		Waiting:    i18n.LANGUAGEMAPPING.GitRemotePushPopUpProcessing,
		CanCancel:  true,
		ReadOutput: m.GitOperations.GitCommit.GitRemotePushOutput,
	}, func(ctx context.Context) ([]string, bool) {
		return nil, m.GitOperations.GitCommit.GitPush(ctx, target, pushType, checkoutBranch) == 0
	})
}

// ------------------------------------
//
//	Return the reason why there is nothing to push now, or "" when there is a branch with commits
//
// ------------------------------------
func NothingToPushReason(m *types.GittiModel) string {
	if m.GitOperations.GitBranch.CurrentCheckOut().IsDetached {
		return i18n.LANGUAGEMAPPING.PushNotOnABranch
	}
	if m.GitOperations.GitBranch.IsRepoUnborn() {
		return i18n.LANGUAGEMAPPING.PushNoCommitYet
	}
	return ""
}

// ------------------------------------
//
//	Show why the branch cannot be pushed
//
// ------------------------------------
func ShowPushProblem(m *types.GittiModel, reason []string) {
	outputPopUp.OpenFailed(m, i18n.LANGUAGEMAPPING.GitRemotePushPopUpTitle, reason)
}
