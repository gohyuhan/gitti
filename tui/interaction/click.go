package interaction

import (
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

const doubleClickTime = 500 * time.Millisecond

// a double click picks a row in these popups, and enter confirms all picked rows
var popUpsWithPicks = []string{
	constant.GitCherryPickPopUp,
	constant.ChooseBranchOptionForMergePopUp,
	constant.InteractiveRebaseFixupSquashSelectionPopUp,
	constant.InteractiveRebaseDropSelectionPopUp,
}

// ------------------------------------
//
//	Handle a left mouse click: focus the clicked panel, show the clicked tab and select the clicked
//	row. The second click on a row is the enter key. A click on the border between the left and
//	the right panels starts to drag it. While a popup is open, only the popup is clicked.
//
// ------------------------------------
func handleLeftMouseClick(msg tea.MouseClickMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	mouse := msg.Mouse()
	m.Selection = types.Selection{}
	if textview.IsTypingSearch(m) {
		textview.KeepSearch(m)
	}
	if m.ShowPopUp.Load() {
		return clickPopUp(m, mouse)
	}
	if layout.IsDivider(m, mouse.X, mouse.Y) {
		m.Mouse.IsDividerDragged = true
		m.Mouse.DividerGrab = m.Places.Details.X - mouse.X
		return m, nil
	}

	component, top := layout.PanelAt(m, mouse.X, mouse.Y)
	isDetails := component == constant.DetailComponentPanel || component == constant.DetailComponentPanelTwo
	if component == "" || m.IsLineEditingState.Load() && !isDetails {
		return m, nil
	}
	m.IsPanelFiltering.Store(false) // the filter stays, like after enter
	switch {
	case isDetails:
		text, left := &utils.DetailPanel(m, component).Viewport, layout.DetailTextLeft(m, component)
		textview.Press(m, text, left, top+1, mouse.X, mouse.Y)
		focusDetailPanel(m, component)
		if detail := utils.DetailPanel(m, component); m.IsLineEditingState.Load() {
			layout.MoveLineCursor(detail, func(int, int, int) int { return detail.Viewport.YOffset() + mouse.Y - top - 1 })
		}
	case component == constant.LogComponentPanel:
		textview.Press(m, &m.CurrentLogComponentViewport, m.Places.Log.X+1, top+1, mouse.X, mouse.Y)
		if m.CurrentSelectedComponent != component {
			m.CurrentSelectedComponent = component
			m.DetailPanelParentComponent = ""
			services.FetchDetailComponentPanelInfoService(m, true)
		}
	default:
		return clickListPanel(m, component, mouse.X, mouse.Y-top)
	}
	return m, nil
}

// ------------------------------------
//
//	Handle a click on the title (row 0) or on a row of a left panel
//
// ------------------------------------
func clickListPanel(m *types.GittiModel, component string, x int, row int) (*types.GittiModel, tea.Cmd) {
	// the row must be known before the panel gets the focus, which resizes the panels
	clickedList, navigationIndex := layout.PanelList(m, component)
	index := -1
	if clickedList != nil {
		index = clickedItem(clickedList, row-1)
	}
	isChanged := m.CurrentSelectedComponent != component
	if isChanged {
		m.CurrentSelectedComponent = component
		m.CurrentSelectedComponentIndex = leftPanelIndex(component)
		m.DetailPanelParentComponent = ""
	}
	if row == 0 {
		isChanged = showTab(m, component, layout.TabAt(m, component, x)) || isChanged
	}
	if index >= 0 && index != clickedList.Index() {
		clickedList.Select(index)
		*navigationIndex = index
		isChanged = true
	}
	if isChanged {
		services.FetchDetailComponentPanelInfoService(m, true)
	}
	if isDoubleClick(m, clickedList, index) {
		return GittiKeyInteraction(tea.KeyPressMsg{Code: tea.KeyEnter}, m)
	}
	return m, nil
}

// ------------------------------------
//
//	Show a tab of a left panel. Returns true when it was not shown before.
//
// ------------------------------------
func showTab(m *types.GittiModel, component string, tab string) bool {
	var shown *string
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		shown = &m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing
	case constant.CommitLogOrRefLogComponentPanel:
		shown = &m.CurrentCommitLogOrRefLogComponentShowing
	}
	if shown == nil || tab == "" || *shown == tab {
		return false
	}
	*shown = tab
	return true
}

// ------------------------------------
//
//	Handle a click in the open popup: focus the clicked input, list or text, and select the clicked
//	row
//
// ------------------------------------
func clickPopUp(m *types.GittiModel, mouse tea.Mouse) (*types.GittiModel, tea.Cmd) {
	x, y := mouse.X-m.PopUpPlace.X, mouse.Y-m.PopUpPlace.Y
	for _, part := range m.PopUpParts {
		if !part.Place.Contains(x, y) {
			continue
		}
		if popUp, ok := m.PopUpModel.(types.MultiPartPopUp); ok {
			popUp.FocusPart(part.View)
		}
		switch view := part.View.(type) {
		case types.Input:
			if popUp, ok := m.PopUpModel.(types.InputPopUp); ok {
				handler.FocusInput(popUp, view)
			}
		case *viewport.Model:
			left, top := m.PopUpPlace.X+part.Place.X, m.PopUpPlace.Y+part.Place.Y-part.HiddenRows
			textview.Press(m, view, left, top, mouse.X, mouse.Y)
		case *list.Model:
			index := clickedItem(view, y-part.Place.Y+part.HiddenRows)
			if index >= 0 && index != view.Index() {
				view.Select(index)
				view.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, view)
			}
			if isDoubleClick(m, view, index) {
				key := tea.KeyPressMsg{Code: tea.KeyEnter}
				if slices.Contains(popUpsWithPicks, m.PopUpType) {
					key = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
				}
				return GittiKeyInteraction(key, m)
			}
		}
		break
	}
	return m, nil
}

// ------------------------------------
//
//	Return the item that is drawn on a row of a list, or -1. All items of a list are equally high.
//
// ------------------------------------
func clickedItem(clicked *list.Model, row int) int {
	l := *clicked
	first, end := l.Paginator.GetSliceBounds(len(l.Items()))
	if row < 0 || first == end {
		return -1
	}
	l.Select(first + 1)
	itemRows := selectedRow(l.View())
	if end-first == 1 { // the only item ends above the first empty row
		text, _, _ := strings.Cut(ansi.Strip(l.View()), "\n\n")
		itemRows = 1 + strings.Count(text, "\n")
	}
	if index := first + row/max(1, itemRows); index < end {
		return index
	}
	return -1
}

// ------------------------------------
//
//	Return the first row of the selected item in a drawn list
//
// ------------------------------------
func selectedRow(view string) int {
	row := 0
	for line := range strings.Lines(ansi.Strip(view)) {
		if strings.HasPrefix(line, "❯") {
			return row
		}
		row++
	}
	return -1
}

// ------------------------------------
//
//	Remember a click on an item of a list, and report whether it is the second one in a short time
//
// ------------------------------------
func isDoubleClick(m *types.GittiModel, clicked *list.Model, index int) bool {
	last := m.Mouse.LastRow
	m.Mouse.LastRow = types.RowClick{}
	if index < 0 {
		return false
	}
	if last.List == clicked && last.Index == index && time.Since(last.Time) < doubleClickTime {
		return true
	}
	m.Mouse.LastRow = types.RowClick{List: clicked, Index: index, Time: time.Now()}
	return false
}

// ------------------------------------
//
//	Focus one of the detail panels. The panel that had the focus is remembered, so esc returns to it.
//
// ------------------------------------
func focusDetailPanel(m *types.GittiModel, component string) {
	switch m.CurrentSelectedComponent {
	case constant.GitStatusComponentPanel:
		return
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
	default:
		m.DetailPanelParentComponent = m.CurrentSelectedComponent
	}
	m.CurrentSelectedComponent = component
}

func leftPanelIndex(component string) int {
	if component == constant.CommitFilesComponentPanel {
		component = constant.CommitLogOrRefLogComponentPanel
	}
	return max(0, slices.Index(constant.ComponentPanelNavigationList[:], component))
}
