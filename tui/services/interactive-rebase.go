package services

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Combine the selected commits into one with the given message
//
// ------------------------------------
func InteractiveRebaseFixupSquashService(m *types.GittiModel, originalRetrievedGitCommitInfo []git.CommitInfo, sortedSelectedCommits []git.CommitInfo, fixupSquashCommitMessage string, fixupSquashCommitDescription string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationRebase,
		Title:     i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashOutputPopUpTitle,
		Waiting:   i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashing,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		output, err := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseFixupSquash(ctx, originalRetrievedGitCommitInfo, sortedSelectedCommits, fixupSquashCommitMessage, fixupSquashCommitDescription)
		return output, err == nil
	})
}

// *************************************************************************************
//
//	INTERACTIVE REBASE - REWORD
//
// *************************************************************************************

// ------------------------------------
//
//	Change the message of the selected commit
//
// ------------------------------------
func InteractiveRebaseRewordService(m *types.GittiModel, originalRetrievedGitCommitInfo []git.CommitInfo, selectedCommit git.CommitInfo, rewordCommitMessage string, rewordCommitDescription string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationCommit,
		Title:     i18n.LANGUAGEMAPPING.InteractiveRebaseRewordOutputPopUpTitle,
		Waiting:   i18n.LANGUAGEMAPPING.InteractiveRebaseRewording,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		output, err := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseReword(ctx, originalRetrievedGitCommitInfo, selectedCommit, rewordCommitMessage, rewordCommitDescription)
		return output, err == nil
	})
}

// *************************************************************************************
//
//	INTERACTIVE REBASE - DROP
//
// *************************************************************************************

// ------------------------------------
//
//	Remove the selected commits
//
// ------------------------------------
func InteractiveRebaseDropService(m *types.GittiModel, originalRetrievedGitCommitInfo []git.CommitInfo, sortedSelectedCommits []git.CommitInfo) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationDelete,
		Title:     i18n.LANGUAGEMAPPING.InteractiveRebaseDropOutputPopUpTitle,
		Waiting:   i18n.LANGUAGEMAPPING.InteractiveRebaseDropping,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		output, err := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseDrop(ctx, originalRetrievedGitCommitInfo, sortedSelectedCommits)
		return output, err == nil
	})
}
