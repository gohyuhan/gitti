package services

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Rebase the current branch onto a branch, of a remote when remote is set
//
// ------------------------------------
func GitRebaseService(m *types.GittiModel, remote string, branchName string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation:  settings.AnimationRebase,
		Title:      i18n.LANGUAGEMAPPING.GitRebaseTitle,
		Waiting:    i18n.LANGUAGEMAPPING.GitRebaseProcessing,
		CanCancel:  true,
		ReadOutput: m.GitOperations.GitRebase.GetGitRebaseOutput,
	}, func(ctx context.Context) ([]string, bool) {
		return nil, m.GitOperations.GitRebase.GitRebase(ctx, remote, branchName) == 0
	})
}
