package panel

import (
	"math"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

const quietTimeBeforeSaving = 500 * time.Millisecond

// ------------------------------------
//
//	Make the left panels wider or narrower
//
// ------------------------------------
func changeLeftPanelRatio(m *types.GittiModel, change float64) tea.Cmd {
	return SetLeftPanelRatio(m, math.Round((m.WindowLeftPanelRatio+change)*100)/100)
}

// ------------------------------------
//
//	Give the left panels a share of the window, and save it once it stays the same for a moment
//
// ------------------------------------
func SetLeftPanelRatio(m *types.GittiModel, ratio float64) tea.Cmd {
	ratio = max(settings.MINLEFTPANELWIDTHRATIO, min(settings.MAXLEFTPANELWIDTHRATIO, ratio))
	if ratio == m.WindowLeftPanelRatio {
		return nil
	}
	m.WindowLeftPanelRatio = ratio
	return tea.Tick(quietTimeBeforeSaving, func(time.Time) tea.Msg { return types.SaveLeftPanelRatioMsg{Ratio: ratio} })
}
