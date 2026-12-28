package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var logActions = types.Actions{
	keymap.OpenLog:   openLog,
	keymap.ExportLog: exportLog,
	keymap.LeaveLog:  leaveLog,
}

func openLog(m *types.GittiModel) tea.Cmd {
	m.CurrentSelectedComponent = constant.DetailComponentPanel
	m.DetailPanelParentComponent = constant.LogComponentPanel
	return nil
}

func exportLog(m *types.GittiModel) tea.Cmd {
	go m.GittiLogger.ExportLogging()
	return nil
}

func leaveLog(m *types.GittiModel) tea.Cmd {
	m.CurrentSelectedComponent = constant.ComponentPanelNavigationList[m.CurrentSelectedComponentIndex]
	services.FetchDetailComponentPanelInfoService(m, true)
	return nil
}
