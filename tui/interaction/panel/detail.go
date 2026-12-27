package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	filesPopUp "github.com/gohyuhan/gitti/tui/popup/files"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

var detailKeys = types.Keys{
	"space": stageOrUnstageLine,
	"d":     discardLine,
	"esc":   leaveDetail,
	"[":     showDetail(constant.DetailComponentPanel),
	"]":     showDetail(constant.DetailComponentPanelTwo),
}

// ------------------------------------
//
//	Return the keys of the list whose details are shown that also work in its details
//
// ------------------------------------
func detailKeysOf(m *types.GittiModel) types.Keys {
	keys := listKeys(m, m.DetailPanelParentComponent)
	return types.Keys{"f": keys["f"], "ctrl+p": keys["ctrl+p"]}
}

func stageOrUnstageLine(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok && m.IsLineEditingState.Load() {
		services.GitStageLineOrUnstageLineService(m, file.NewFilePathname)
	}
	return nil
}

// ------------------------------------
//
//	Discard the line under the cursor. Taking a line out of the index keeps it in the file, so only
//	the other changes ask first.
//
// ------------------------------------
func discardLine(m *types.GittiModel) tea.Cmd {
	file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList)
	if !ok || !m.IsLineEditingState.Load() {
		return nil
	}
	if detail := utils.DetailPanel(m, m.CurrentSelectedComponent); detail.StageType == constant.UNSTAGE && len(detail.Diff) > 0 {
		filesPopUp.InitGitDiscardFileLineChangeConfirmPopUpModel(m)
	} else {
		services.GitDiscardLineFileChangeService(m, file.NewFilePathname)
	}
	return nil
}

func leaveDetail(m *types.GittiModel) tea.Cmd {
	if m.IsLineEditingState.Load() {
		layout.LeaveLineEditing(m)
	} else {
		m.CurrentSelectedComponent = m.DetailPanelParentComponent
		m.DetailPanelParentComponent = ""
	}
	return nil
}

func showDetail(component string) func(m *types.GittiModel) tea.Cmd {
	return func(m *types.GittiModel) tea.Cmd {
		if component == constant.DetailComponentPanel || m.ShowDetailPanelTwo.Load() {
			m.CurrentSelectedComponent = component
		}
		return nil
	}
}
