package services

import (
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Discard a single line change for the selected file in the detail panel
//
// ------------------------------------
func GitDiscardLineFileChangeService(m *types.GittiModel, filePathName string) {
	diff, line, stageType := diffAtLineCursor(m)
	if diff == nil {
		return
	}
	stageStatus := git.UNSTAGE
	if stageType == constant.STAGE {
		stageStatus = git.STAGE
	}
	runGitOperation(m, func() error {
		return m.GitOperations.GitFiles.GitDiscardFileLineChange(filePathName, diff, line, stageStatus)
	})
}
