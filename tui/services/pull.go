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
//	Pull the current branch
//
// ------------------------------------
func GitPullService(m *types.GittiModel, pullType string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation:  settings.AnimationPull,
		Title:      i18n.LANGUAGEMAPPING.GitPullTitle,
		Waiting:    i18n.LANGUAGEMAPPING.GitPullProcessing,
		Height:     16,
		CanCancel:  true,
		ReadOutput: m.GitOperations.GitPull.GetGitPullOutput,
	}, func(ctx context.Context) ([]string, bool) {
		return nil, m.GitOperations.GitPull.GitPull(ctx, pullType) == 0
	})
}
