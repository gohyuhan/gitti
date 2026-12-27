package layout

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
	gittiutils "github.com/gohyuhan/gitti/utils"
)

const lineCursorWidth = 3

// ------------------------------------
//
//	Show new content in the detail panels
//
// ------------------------------------
func UpdateDetailContent(m *types.GittiModel, update types.DetailPanelStateAndLayoutUpdateEventDataStructure) {
	m.ShownDiffSource = update.DiffSource
	if m.IsShownDiffSourceOutdated {
		m.ShownDiffSource = git.DiffSource{}
		m.IsShownDiffSourceOutdated = false
	}
	var stageType string
	var line int
	if focused := utils.DetailPanel(m, m.CurrentSelectedComponent); focused != nil {
		stageType, line = focused.StageType, focused.Line
	}
	for i := range m.Details {
		detail := &m.Details[i]
		if m.Selection.Text == &detail.Viewport && detail.Text != update.Contents[i].Text {
			m.Selection = types.Selection{}
		}
		detail.DetailContent = update.Contents[i]
		detail.Viewport.SetContent(textview.ExpandTabs(update.Contents[i].Text))
		textview.RefreshSearch(m, &detail.Viewport)
	}
	if m.CurrentSelectedComponent == constant.LogComponentPanel {
		m.Details[0].Viewport.GotoBottom()
	}
	m.ShowDetailPanelTwo.Store(update.IsSplit)
	if !update.IsSplit && m.CurrentSelectedComponent == constant.DetailComponentPanelTwo {
		m.CurrentSelectedComponent = constant.DetailComponentPanel
	}
	if !canEditLines(m) {
		m.IsLineEditingState.Store(false)
	}
	if m.IsLineEditingState.Load() {
		focusChanges(m, stageType, line)
	}
	ResizeDetailPanels(m)
}

// ------------------------------------
//
//	Put the line cursor on a line of the staged or of the unstaged changes. They change panels when
//	a file gets its first staged change or loses its last one.
//
// ------------------------------------
func focusChanges(m *types.GittiModel, stageType string, line int) {
	for i, component := range []string{constant.DetailComponentPanel, constant.DetailComponentPanelTwo} {
		if m.Details[i].StageType == stageType {
			m.CurrentSelectedComponent = component
			m.Details[i].Line = line
			return
		}
	}
}

// ------------------------------------
//
//	Show that the details of another item are being read
//
// ------------------------------------
func ClearDetailPanels(m *types.GittiModel) {
	m.ShownDiffSource = git.DiffSource{}
	m.ShowDetailPanelTwo.Store(false)
	for i := range m.Details {
		detail := &m.Details[i]
		if m.Selection.Text == &detail.Viewport {
			m.Selection = types.Selection{}
		}
		stageType := ""
		if m.IsLineEditingState.Load() {
			stageType = detail.StageType
		}
		detail.DetailContent = types.DetailContent{StageType: stageType}
		detail.Viewport.SetContent("")
		detail.Viewport.SetXOffset(0)
		detail.Viewport.SetYOffset(0)
	}
	m.Details[0].Viewport.SetContent(i18n.LANGUAGEMAPPING.Loading)
}

// ------------------------------------
//
//	Fit the text of the detail panels into their places
//
// ------------------------------------
func ResizeDetailPanels(m *types.GittiModel) {
	for i, place := range detailPlaces(m) {
		vp := &m.Details[i].Viewport
		width := place.Width - borders
		if m.IsLineEditingState.Load() {
			width -= lineCursorWidth
		}
		vp.SetWidth(max(0, width))
		vp.SetHeight(max(0, place.Height-borders))
		vp.SetXOffset(vp.XOffset())
		vp.SetYOffset(vp.YOffset())
	}
	if m.IsLineEditingState.Load() {
		for i := range m.Details {
			showLineCursor(&m.Details[i])
		}
	}
}

// ------------------------------------
//
//	Report whether the focus is on the changes of a file whose single lines can be edited
//
// ------------------------------------
func canEditLines(m *types.GittiModel) bool {
	return utils.DetailPanel(m, m.CurrentSelectedComponent) != nil && m.Details[0].StageType != ""
}

// ------------------------------------
//
//	Start to stage, unstage or discard single lines of the diff in the detail panels, from the first
//	visible line
//
// ------------------------------------
func EnterLineEditing(m *types.GittiModel) {
	if m.IsLineEditingState.Load() || !canEditLines(m) {
		return
	}
	m.IsLineEditingState.Store(true)
	for i := range m.Details {
		m.Details[i].Line = m.Details[i].Viewport.YOffset()
	}
	ResizeDetailPanels(m)
}

// ------------------------------------
//
//	Leave the line editing mode
//
// ------------------------------------
func LeaveLineEditing(m *types.GittiModel) {
	m.IsLineEditingState.Store(false)
	ResizeDetailPanels(m)
}

// ------------------------------------
//
//	Move the line cursor of a detail panel
//
// ------------------------------------
func MoveLineCursor(detail *types.DetailPanel, move func(line int, lines int, visibleLines int) int) {
	detail.Line = move(detail.Line, len(detail.Diff), detail.Viewport.Height())
	showLineCursor(detail)
}

// ------------------------------------
//
//	Keep the line cursor of a detail panel on a line of its diff, and scroll it into view. The cursor
//	stays where it is while the diff is being read.
//
// ------------------------------------
func showLineCursor(detail *types.DetailPanel) {
	if detail.Diff == nil {
		return
	}
	vp := &detail.Viewport
	detail.Line = max(0, min(detail.Line, len(detail.Diff)-1))
	if detail.Line < vp.YOffset() {
		vp.SetYOffset(detail.Line)
	} else if rows := vp.Height(); detail.Line >= vp.YOffset()+rows {
		vp.SetYOffset(detail.Line - rows + 1)
	}
}

// ------------------------------------
//
//	Render the detail panels
//
// ------------------------------------
func renderDetailPanels(m *types.GittiModel) string {
	places := detailPlaces(m)
	first := renderDetailPanel(m, constant.DetailComponentPanel, places[0])
	second := renderDetailPanel(m, constant.DetailComponentPanelTwo, places[1])
	if places[1].X > places[0].X && first != "" {
		return joinColumns(first, second)
	}
	return joinRows(first, second)
}

func renderDetailPanel(m *types.GittiModel, component string, place types.Place) string {
	if place.Height == 0 {
		return ""
	}
	detail := utils.DetailPanel(m, component)
	label, text := detail.Label, textview.View(m, &detail.Viewport)
	if m.IsLineEditingState.Load() {
		label = joinTitle(i18n.LANGUAGEMAPPING.LineEditingModeTitle, label)
		if detail.Diff != nil {
			text = withLineCursor(text, detail.Line-detail.Viewport.YOffset())
		}
	}
	return drawPanel(m, component, style.Frame{
		Title:      detailTitle(label, detail.Title, place.Width-4),
		Footer:     scrollPosition(&detail.Viewport),
		Width:      place.Width,
		Height:     place.Height,
		IsSelected: m.CurrentSelectedComponent == component,
	}, text)
}

// ------------------------------------
//
//	Return the label and the title of a detail panel in at most width cells. The start of a title
//	that is too long is cut, so the name of a file stays visible.
//
// ------------------------------------
func detailTitle(label string, title string, width int) string {
	title = gittiutils.EscapeControlCharacters(title)
	if label != "" && title != "" {
		label += tabSeparator
	}
	label = ansi.Truncate(label, max(0, width), "…")
	title = utils.TruncateStringLeft(title, width-ansi.StringWidth(label))
	return style.TitleNonCurrentComponentStyle.Render(label) + style.TitleCurrentComponentStyle.Render(title)
}

// ------------------------------------
//
//	Return the column of the screen where the text of a detail panel starts
//
// ------------------------------------
func DetailTextLeft(m *types.GittiModel, component string) int {
	places := detailPlaces(m)
	left := places[0].X + 1
	if component == constant.DetailComponentPanelTwo {
		left = places[1].X + 1
	}
	if m.IsLineEditingState.Load() {
		left += lineCursorWidth
	}
	return left
}

func joinTitle(first string, second string) string {
	if first == "" || second == "" {
		return first + second
	}
	return first + tabSeparator + second
}

// ------------------------------------
//
//	Put a column with the line cursor in front of the lines of text
//
// ------------------------------------
func withLineCursor(text string, cursorRow int) string {
	var lines strings.Builder
	row := 0
	for line := range strings.Lines(text) {
		if row == cursorRow {
			lines.WriteString(style.SelectedItemStyle.Render("❯") + strings.Repeat(" ", lineCursorWidth-1))
		} else {
			lines.WriteString(strings.Repeat(" ", lineCursorWidth))
		}
		lines.WriteString(line)
		row++
	}
	return lines.String()
}

// ------------------------------------
//
//	Return the last visible line and the number of lines, e.g. "40/312", for a text that is longer
//	than its panel
//
// ------------------------------------
func scrollPosition(vp *viewport.Model) string {
	total := vp.TotalLineCount()
	if total <= vp.Height() {
		return ""
	}
	return style.PanelFooterStyle.Render(fmt.Sprintf("%d/%d", min(total, vp.YOffset()+vp.Height()), total))
}
