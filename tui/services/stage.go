package services

import (
	"regexp"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

var ansiEscape = regexp.MustCompile("[\u001B\u009B][[\\]()#;?]*(?:(?:(?:[a-zA-Z\\d]*(?:;[a-zA-Z\\d]*)*)?\u0007)|(?:(?:\\d{1,4}(?:;\\d{0,4})*)?[\\dA-PRZcf-ntgry=><~]))")

// services was to bridge api and the needs of the terminal interface logic so that it can be compatible and feels smooth and not clunky
// ------------------------------------
//
//	For Git Individual file stage or unstage
//
// ------------------------------------
func GitStageOrUnstageService(m *types.GittiModel, filePathName string) {
	runStageOperation(m, func() error {
		return m.GitOperations.GitFiles.StageOrUnstageFile(filePathName)
	})
}

// ------------------------------------
//
//	For Git Stage All
//
// ------------------------------------
func GitStageAllChangesService(m *types.GittiModel) {
	runStageOperation(m, func() error {
		return m.GitOperations.GitFiles.StageAllChanges()
	})
}

// ------------------------------------
//
//	For Git Unstage All
//
// ------------------------------------
func GitUnstageAllChangesService(m *types.GittiModel) {
	runStageOperation(m, func() error {
		return m.GitOperations.GitFiles.UnstageAllChanges()
	})
}

// ------------------------------------
//
//	Return the diff that the line cursor is in, without colours, and the line it is on. The diff is
//	nil while no lines are edited or the diff is still being read.
//
// ------------------------------------
func diffAtLineCursor(m *types.GittiModel) (diff []string, line int, stageType string) {
	detail := utils.DetailPanel(m, m.CurrentSelectedComponent)
	if detail == nil || !m.IsLineEditingState.Load() || len(detail.Diff) == 0 {
		return nil, 0, ""
	}
	diff = make([]string, len(detail.Diff))
	for i, coloredLine := range detail.Diff {
		diff[i] = ansiEscape.ReplaceAllString(coloredLine, "")
	}
	return diff, detail.Line, detail.StageType
}

// ------------------------------------
//
//	Stage or unstage a single diff line for the selected file
//
// ------------------------------------
func GitStageLineOrUnstageLineService(m *types.GittiModel, filePathName string) {
	diff, line, stageType := diffAtLineCursor(m)
	if diff == nil {
		return
	}
	runStageOperation(m, func() error {
		if stageType == constant.STAGE {
			return m.GitOperations.GitFiles.UnstageLine(filePathName, diff, line)
		}
		return m.GitOperations.GitFiles.StageLine(filePathName, diff, line)
	})
}
