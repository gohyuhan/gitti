package layout

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the text of the whole screen: the panels, the key hints below them, and the open popup
//	in front of them
//
// ------------------------------------
func GittiMainPageView(m *types.GittiModel) string {
	if m.Width < constant.MinWidth || m.Height < constant.MinHeight {
		return ansi.Truncate(i18n.LANGUAGEMAPPING.WindowTooSmall, m.Width, "")
	}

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

	if m.ShowPopUp.Load() {
		// Render the popup view into a string.
		popUpComponent := popup.RenderPopUpComponent(m)

		return m.Drawing.Part("popUp", types.DrawingInput{Width: m.Width, Height: m.Height, Contents: [5]string{mainView, popUpComponent}}, func() string {
			// Calculate the X and Y coordinates to center the popup.
			x := (m.Width - lipgloss.Width(popUpComponent)) / 2
			y := (m.Height - lipgloss.Height(popUpComponent)) / 2
			return lipgloss.NewCompositor(
				lipgloss.NewLayer(mainView),
				lipgloss.NewLayer(popUpComponent).X(x).Y(y).Z(1),
			).Render()
		})
	}

	return mainView
}
