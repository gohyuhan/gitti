package nontyping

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
//	Make the left panels wider or narrower. The width is saved once it stays the same for a moment.
//
// ------------------------------------
func changeLeftPanelRatio(m *types.GittiModel, change float64) (*types.GittiModel, tea.Cmd) {
	if m.ShowPopUp.Load() {
		return m, nil
	}
	ratio := math.Round((m.WindowLeftPanelRatio+change)*100) / 100
	ratio = max(settings.MINLEFTPANELWIDTHRATIO, min(settings.MAXLEFTPANELWIDTHRATIO, ratio))
	if ratio == m.WindowLeftPanelRatio {
		return m, nil
	}
	m.WindowLeftPanelRatio = ratio
	return m, tea.Tick(quietTimeBeforeSaving, func(time.Time) tea.Msg { return types.SaveLeftPanelRatioMsg{Ratio: ratio} })
}
