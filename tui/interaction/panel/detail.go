package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/layout"
	filesPopUp "github.com/gohyuhan/gitti/tui/popup/files"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

var detailActions = types.Actions{
	keymap.StageLine:         stageOrUnstageLine,
	keymap.DiscardLine:       discardLine,
	keymap.LeaveLineEditing:  leaveLineEditing,
	keymap.LeaveDetails:      leaveDetail,
	keymap.ShowFirstDetails:  showDetail(constant.DetailComponentPanel),
	keymap.ShowSecondDetails: showDetail(constant.DetailComponentPanelTwo),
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

func leaveLineEditing(m *types.GittiModel) tea.Cmd {
	layout.LeaveLineEditing(m)
	return nil
}

func leaveDetail(m *types.GittiModel) tea.Cmd {
	layout.LeaveLineEditing(m) // the user can give this action a key of its own
	m.CurrentSelectedComponent = m.DetailPanelParentComponent
	m.DetailPanelParentComponent = ""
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
