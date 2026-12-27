package nontyping

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Esc key interaction.
//	Responsibility: Universal "cancel" or "back" operation.
//	- If operations are processing (pushing, pulling, etc.), blocking esc prevents interruption.
//	- Cancels out of active background git services if possible.
//	- Dismisses almost any active open popup, returning the user to the underlying view.
//	- If in Detail line-editing mode, exits that specific mode back to the parent panel.
//
// ------------------------------------
func handleNonTypingEscKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch m.CurrentSelectedComponent {
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		if m.IsLineEditingState.Load() {
			layout.LeaveLineEditing(m)
		} else {
			m.CurrentSelectedComponent = m.DetailPanelParentComponent
			m.DetailPanelParentComponent = ""
		}
	case constant.LogComponentPanel:
		m.CurrentSelectedComponent = constant.ComponentPanelNavigationList[m.CurrentSelectedComponentIndex]
		services.FetchDetailComponentPanelInfoService(m, true)
	case constant.CommitFilesComponentPanel:
		delete(m.PanelFilterQuery, constant.CommitFilesComponentPanel)
		m.CurrentSelectedComponent = constant.CommitLogOrRefLogComponentPanel
		m.CurrentRepoCommitFilesList = list.New(nil, commitfiles.GitCommitFileItemDelegate{}, 0, 0)
		m.ListNavigationIndexPosition.CommitFilesComponent = 0
		commitfiles.ClearCachedCommitFiles(m)
		services.FetchDetailComponentPanelInfoService(m, true)
		return m, nil
	}
	return m, nil
}
