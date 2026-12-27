package layout

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/popup"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the text of the whole screen: the panels, the key hints below them, the open popup in
//	front of them, and the running animation in front of all
//
// ------------------------------------
func GittiMainPageView(m *types.GittiModel) string {
	if m.Width < constant.MinWidth || m.Height < constant.MinHeight {
		return ansi.Truncate(i18n.LANGUAGEMAPPING.WindowTooSmall, m.Width, "")
	}
	return motion.DrawEffect(m, stillView(m), effectPlace(m))
}

func stillView(m *types.GittiModel) string {

	var lists [constant.LeftPanelCount]string
	for i, component := range constant.ComponentPanelNavigationList {
		place := m.Places.Left[i]
		switch component {
		case constant.GitStatusComponentPanel:
			lists[i] = renderGitStatusComponentPanel(m, place)
		case constant.CommitLogOrRefLogComponentPanel:
			lists[i] = renderListPanel(m, commitPanel(m), place)
		default:
			lists[i] = renderListPanel(m, component, place)
		}
	}
	panels, details := joinRows(lists[:]...), joinRows(renderDetailPanels(m), renderLogComponentPanel(m))
	if m.Places.Details.X > 0 || m.Places.Log.X > 0 {
		panels = joinColumns(panels, details)
	} else {
		panels = joinRows(panels, details)
	}
	mainView := joinRows(panels, renderKeyBindingComponentPanel(m.Width, m))

	if m.PopUp != nil {
		lines := popup.Fit(m, m.Width, m.Height-hintRows)
		popUp := strings.Join(lines, "\n")
		width := lipgloss.Width(popUp)
		m.PopUpPlace = types.Place{X: (m.Width - width) / 2, Y: (m.Height - hintRows - len(lines)) / 2, Width: width, Height: len(lines)}

		return m.Drawing.Part("popUp", types.DrawingInput{Width: m.Width, Height: m.Height, Contents: [5]string{mainView, popUp}}, func() string {
			return lipgloss.NewCompositor(
				lipgloss.NewLayer(mainView),
				lipgloss.NewLayer(popUp).X(m.PopUpPlace.X).Y(m.PopUpPlace.Y).Z(1),
			).Render()
		})
	}

	return mainView
}
