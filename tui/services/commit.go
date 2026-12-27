package services

import (
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	For Git Reset Commit Service (apply to latest commit only)
//
// ------------------------------------
func GitResetLatestCommitService(m *types.GittiModel, resetType string) {
	runAnimatedGitOperation(m, settings.AnimationReset, func() error {
		return m.GitOperations.GitCommit.GitResetLatestCommit(resetType)
	})
}

// ------------------------------------
//
//	For Git Reset Commit Service (apply to selected commit [using commit hash])
//
// ------------------------------------
func GitResetToSelectedCommitService(m *types.GittiModel, resetType string, commitHash string) {
	runAnimatedGitOperation(m, settings.AnimationReset, func() error {
		return m.GitOperations.GitCommit.GitResetToSelectedCommit(resetType, commitHash)
	})
}
