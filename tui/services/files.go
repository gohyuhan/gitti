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
	switch m.CurrentSelectedComponent {
	case constant.DetailComponentPanel:
		contentArray := stripAnsi(m.DetailPanelViewportOGStringArray)
		overflowIndexCount := m.LineEditingIndexPositionAndInfo.DetailPanelViewportOverflowIndexCount
		actualCurrentIndex := m.LineEditingIndexPositionAndInfo.DetailPanelViewportActualCurrentIndex

		switch m.LineEditingIndexPositionAndInfo.DetailPanelViewportStageType {
		case constant.STAGE:
			runGitOperation(m, func() error {
				return m.GitOperations.GitFiles.GitDiscardFileLineChange(filePathName, contentArray, overflowIndexCount, actualCurrentIndex, git.STAGE)
			})
		case constant.UNSTAGE:
			runGitOperation(m, func() error {
				return m.GitOperations.GitFiles.GitDiscardFileLineChange(filePathName, contentArray, overflowIndexCount, actualCurrentIndex, git.UNSTAGE)
			})
		default:
			return
		}

	case constant.DetailComponentPanelTwo:
		contentArray := stripAnsi(m.DetailPanelTwoViewportOGStringArray)
		overflowIndexCount := m.LineEditingIndexPositionAndInfo.DetailPanelTwoViewportOverflowIndexCount
		actualCurrentIndex := m.LineEditingIndexPositionAndInfo.DetailPanelTwoViewportActualCurrentIndex

		switch m.LineEditingIndexPositionAndInfo.DetailPanelTwoViewportStageType {
		case constant.STAGE:
			runGitOperation(m, func() error {
				return m.GitOperations.GitFiles.GitDiscardFileLineChange(filePathName, contentArray, overflowIndexCount, actualCurrentIndex, git.STAGE)
			})
		case constant.UNSTAGE:
			runGitOperation(m, func() error {
				return m.GitOperations.GitFiles.GitDiscardFileLineChange(filePathName, contentArray, overflowIndexCount, actualCurrentIndex, git.UNSTAGE)
			})
		default:
			return
		}
	}
}
