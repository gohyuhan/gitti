package services

import (
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Continue the current in-progress git operation (rebase, merge, cherry-pick, etc.)
//
// ------------------------------------
func GitStateUniversalUtilsContinueService(m *types.GittiModel) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitStateUniversalUtils.GitUniversalContinue()
	})
}

// ------------------------------------
//
//	Abort the current in-progress git operation
//
// ------------------------------------
func GitStateUniversalUtilsAbortService(m *types.GittiModel) {
	runAnimatedGitOperation(m, settings.AnimationReset, func() error {
		return m.GitOperations.GitStateUniversalUtils.GitUniversalAbort()
	})
}

// ------------------------------------
//
//	Skip the current step of the in-progress git operation
//
// ------------------------------------
func GitStateUniversalUtilsSkipService(m *types.GittiModel) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitStateUniversalUtils.GitUniversalSkip()
	})
}
