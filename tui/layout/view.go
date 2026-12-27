package layout

import (
	"fmt"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Assemble and return the full Gitti main page view string. Shows a terminal
//	size warning if the window is too small. Otherwise joins all left-column
//	panels and the right-column detail/log panels, then overlays any active
//	popup centered on screen.
//
// ------------------------------------
func GittiMainPageView(m *types.GittiModel) string {
	if m.Width < constant.MinWidth || m.Height < constant.MinHeight {
		title := style.NewStyle.
			Bold(true).
			Render(i18n.LANGUAGEMAPPING.TerminalSizeWarning)

		// Styles for the metric labels and values
		labelStyle := style.NewStyle
		passStyle := style.NewStyle.Foreground(style.ColorGreenSoft)
		failStyle := style.NewStyle.Foreground(style.ColorError)

		// Height
		heightStatus := passStyle.Render(fmt.Sprintf("%s: %v", i18n.LANGUAGEMAPPING.CurrentTerminalHeight, m.Height))
		if m.Height < constant.MinHeight {
			heightStatus = failStyle.Render(fmt.Sprintf("%s: %v", i18n.LANGUAGEMAPPING.CurrentTerminalHeight, m.Height))
		}

		// Width
		widthStatus := passStyle.Render(fmt.Sprintf("%s: %v", i18n.LANGUAGEMAPPING.CurrentTerminalWidth, m.Width))
		if m.Width < constant.MinWidth {
			widthStatus = failStyle.Render(fmt.Sprintf("%s: %v", i18n.LANGUAGEMAPPING.CurrentTerminalWidth, m.Width))
		}

		// Combine formatted text
		warningLine := lipgloss.JoinVertical(
			lipgloss.Center,
			title,
			fmt.Sprintf(
				"\n%s %d\n%s %d\n%s\n%s",
				labelStyle.Render(fmt.Sprintf("%s: ", i18n.LANGUAGEMAPPING.MinimumTerminalHeight)), constant.MinHeight,
				labelStyle.Render(fmt.Sprintf("%s: ", i18n.LANGUAGEMAPPING.MinimumTerminalWidth)), constant.MinWidth,
				heightStatus,
				widthStatus,
			),
		)

		centered := style.NewStyle.
			Width(m.Width).
			Height(m.Height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(warningLine)

		return centered
	}

	// --- Components ---
	GitStatusPanel := renderGitStatusComponentPanel(m)
	localBranchesOrTagOrRemotePanel := renderLocalBranchesOrTagOrRemoteOrWorktreeComponentPanel(m.WindowLeftPanelWidth, m.LocalBranchesComponentPanelHeight, m)
	modifiedFilesPanel := renderModifiedFilesComponentPanel(m.WindowLeftPanelWidth, m.ModifiedFilesComponentPanelHeight, m)
	commitLogOrRefLogPanel := renderCommitLogOrRefLogComponentPanel(m.WindowLeftPanelWidth, m.CommitLogComponentPanelHeight, m)
	stashFilesPanel := renderStashComponentPanel(m.WindowLeftPanelWidth, m.StashComponentPanelHeight, m)
	detailPanel := renderDetailComponentPanel(m.DetailComponentPanelWidth, m.DetailComponentPanelHeight, m)
	logPanel := renderLogComponentPanel(m.DetailComponentPanelWidth, m.LogComponentPanelHeight, m)
	bottomBar := renderKeyBindingComponentPanel(m.Width, m)

	leftPanels := [5]string{GitStatusPanel, localBranchesOrTagOrRemotePanel, modifiedFilesPanel, commitLogOrRefLogPanel, stashFilesPanel}
	leftColumn := m.Drawing.Part("leftColumn", types.DrawingInput{Contents: leftPanels}, func() string {
		return lipgloss.JoinVertical(lipgloss.Left, leftPanels[:]...)
	})
	rightColumn := m.Drawing.Part("rightColumn", types.DrawingInput{Contents: [5]string{detailPanel, logPanel}}, func() string {
		return lipgloss.JoinVertical(lipgloss.Left, detailPanel, logPanel)
	})
	mainView := m.Drawing.Part("mainPage", types.DrawingInput{Contents: [5]string{leftColumn, rightColumn, bottomBar}}, func() string {
		return lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, leftColumn, rightColumn), bottomBar)
	})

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
