package layout

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/textview"

	"charm.land/lipgloss/v2"
	gitticonst "github.com/gohyuhan/gitti/constant"
	"github.com/gohyuhan/gitti/i18n"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Draw a frame around the content of a panel, or return the last result when nothing changed
//
// ------------------------------------
func drawPanel(m *types.GittiModel, name string, frame style.Frame, content string) string {
	input := types.DrawingInput{IsSelected: frame.IsSelected, Width: frame.Width, Height: frame.Height, Contents: [5]string{content, frame.Title, frame.Footer}}
	return m.Drawing.Part(name, input, func() string { return frame.Render(content) })
}

// ------------------------------------
//
//	Put blocks of the same width below each other. Empty ones are left out.
//
// ------------------------------------
func joinRows(blocks ...string) string {
	return strings.Join(slices.DeleteFunc(blocks, func(block string) bool { return block == "" }), "\n")
}

// ------------------------------------
//
//	Put two blocks next to each other. The lines of left all have the same width.
//
// ------------------------------------
func joinColumns(left string, right string) string {
	if strings.Count(left, "\n") != strings.Count(right, "\n") {
		return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	}
	var joined strings.Builder
	joined.Grow(len(left) + len(right) + 1)
	for leftLine := range strings.Lines(left) {
		rightLine, rest, _ := strings.Cut(right, "\n")
		right = rest
		line, isCut := strings.CutSuffix(leftLine, "\n")
		joined.WriteString(line)
		joined.WriteString(rightLine)
		if isCut {
			joined.WriteByte('\n')
		}
	}
	return joined.String()
}

// ------------------------------------
//
//	Render the git status panel (top of the left column). Shows the repo name,
//	tracked branch with upstream icon, and remote sync counters (↑/↓). When a
//	git operation is in progress (e.g. rebase, merge), shows a warning line
//	instead.
//
// ------------------------------------
func renderGitStatusComponentPanel(m *types.GittiModel, place types.Place) string {
	const corners = 2
	width := place.Width - borders - corners
	var status string
	if m.CurrentGitRepoStatus != "" {
		text := fmt.Sprintf(i18n.LANGUAGEMAPPING.GitCertainStateStillInProgress, m.CurrentGitRepoStatus)
		status = style.ErrorStyle.Render("!") + " " + utils.TruncateString(text, width-2)
	} else {
		sync := style.ErrorStyle.Render("\uf00d")
		if m.RemoteSyncLocalState != "" && m.RemoteSyncRemoteState != "" {
			sync = style.LocalStatusStyle.Render(m.RemoteSyncLocalState+"↑") + " " + style.RemoteStatusStyle.Render(m.RemoteSyncRemoteState+"↓")
		}
		branch := m.CheckOutBranch
		if m.BranchUpStream != "" {
			branch = m.BranchUpStream
		}
		text := fmt.Sprintf(" %s -> %s %s", m.RepoName, m.TrackedUpstreamOrBranchIcon, branch)
		status = sync + utils.TruncateString(text, width-lipgloss.Width(sync))
	}

	frame := style.Frame{Width: place.Width, Height: place.Height, IsSelected: m.CurrentSelectedComponent == constant.GitStatusComponentPanel}
	if place.Height == 1 {
		frame.Title = status // the only line of the panel
	}
	return drawPanel(m, "status", frame, status)
}

// ------------------------------------
//
//	Render a left panel with a list
//
// ------------------------------------
func renderListPanel(m *types.GittiModel, component string, place types.Place) string {
	if place.Height == 0 {
		return ""
	}
	panelList, _ := PanelList(m, component)
	width := titleWidth(place)
	view := panelList.View()
	if component == constant.ModifiedFilesComponentPanel {
		view = withGlowingFiles(m, view, place.Width-borders)
	}
	return drawPanel(m, component, style.Frame{
		Title:      panelTitle(m, component, width),
		Footer:     panelFooter(m, component, width),
		Width:      place.Width,
		Height:     place.Height,
		IsSelected: m.CurrentSelectedComponent == component,
	}, view)
}

// ------------------------------------
//
//	Draw the glow over the files that were just staged or unstaged
//
// ------------------------------------
func withGlowingFiles(m *types.GittiModel, view string, width int) string {
	if m.Motion.GlowingFiles == nil {
		return view
	}
	lines := strings.Split(view, "\n")
	files := &m.CurrentRepoModifiedFilesInfoList
	first, last := files.Paginator.GetSliceBounds(len(files.Items()))
	for i, item := range files.Items()[first:last] {
		file := item.(filesComponent.GitModifiedFilesItem)
		if i < len(lines) {
			lines[i] = motion.GlowFile(m, file.NewFilePathname, lines[i], width)
		}
	}
	return strings.Join(lines, "\n")
}

// ------------------------------------
//
//	Return the commit panel, or the panel with the files of a commit that takes its place
//
// ------------------------------------
func commitPanel(m *types.GittiModel) string {
	if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel ||
		(m.CurrentSelectedComponent == constant.DetailComponentPanel && m.DetailPanelParentComponent == constant.CommitFilesComponentPanel) {
		return constant.CommitFilesComponentPanel
	}
	return constant.CommitLogOrRefLogComponentPanel
}

// ------------------------------------
//
//	Render the log panel showing the gitti application log viewport at the
//	bottom of the right column.
//
// ------------------------------------
func renderLogComponentPanel(m *types.GittiModel) string {
	isSelected := m.CurrentSelectedComponent == constant.LogComponentPanel
	return drawPanel(m, "log", style.Frame{
		Title:      style.TitleCurrentComponentStyle.Render(keyLabel(keymap.FocusLog) + i18n.LANGUAGEMAPPING.LogTitle),
		Footer:     scrollPosition(&m.CurrentLogComponentViewport),
		Width:      m.Places.Log.Width,
		Height:     m.Places.Log.Height,
		IsSelected: isSelected,
	}, textview.View(m, &m.CurrentLogComponentViewport))
}

// ------------------------------------
//
//	Join the key hints into one line of at most width cells. Hints that do not fit are left
//	out from the end, except the last one: it is the way to all keys, or out of a popup.
//
// ------------------------------------
func fitKeyBindingLine(keys []string, width int) string {
	const separator = " | "
	line := strings.Join(keys, separator)
	for shown := len(keys) - 2; lipgloss.Width(line) > width && shown >= 0; shown-- {
		line = strings.Join(append(slices.Clone(keys[:shown]), keys[len(keys)-1]), separator)
	}
	return utils.TruncateString(line, width)
}

// ------------------------------------
//
//	Render the keybinding help bar at the bottom of the screen. Shows
//	context-sensitive key hints for the currently focused panel, the most
//	useful first, with the app version right-aligned.
//
// ------------------------------------
func renderKeyBindingComponentPanel(width int, m *types.GittiModel) string {
	keys := mode.HintTexts(m, currentHints(m))
	search := ""
	if text, _ := textview.Focused(m); text != nil && text == m.Search.Text && textview.HasSearch(m) {
		search = textview.SearchStatus(m, width) + "  "
	}
	right := ""
	if notice := motion.Notice(m, width*2/3); notice != "" {
		right = " " + notice
	} else if width >= minColumnsWithVersion {
		right = " " + style.NewStyle.Foreground(style.ColorYellowWarm).Render(gitticonst.APPVERSION)
	}
	return m.Drawing.Part("keys", types.DrawingInput{Width: width, Contents: [5]string{strings.Join(keys, "\x00"), search, right}}, func() string {
		line := search + fitKeyBindingLine(keys, width-ansi.StringWidth(right+search))
		return style.BottomKeyBindingStyle.Width(width).Height(hintRows).
			Render(line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line+right))) + right)
	})
}
