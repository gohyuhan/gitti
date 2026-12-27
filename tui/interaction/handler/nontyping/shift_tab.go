package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Shift+Tab key interaction.
//	Responsibility: Backward navigation.
//	- No popup: Cycles the primary active focus to the *previous* main component panel in the UI layout.
//	- Merge Popup: Shifts section focus from the selected branch list back to the branch option list.
//
// ------------------------------------
func handleNonTypingShiftTabKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	previousNavigation := m.CurrentSelectedComponentIndex - 1
	if previousNavigation >= 0 {
		m.CurrentSelectedComponentIndex = previousNavigation
		m.CurrentSelectedComponent = constant.ComponentPanelNavigationList[previousNavigation]
		m.DetailPanelParentComponent = ""
		services.FetchDetailComponentPanelInfoService(m, true)
	}
	return m, nil
}
