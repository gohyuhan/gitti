package layout

import (
	"slices"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

const (
	hintRows   = 1
	statusRows = 3 // one line of text
	borders    = 2

	minColumnsSideBySide = 80 // a narrower window has the lists above the details, or only one of them
	minRowsStacked       = 36
	minRowsWithLog       = 21 // with fewer rows, the log is only shown while it has the focus
	minRowsAllFramed     = 20 // with fewer rows, the left panels without focus are only their title
	minRowsAllLists      = 8  // with fewer rows, the left panel with the focus is alone
	minRowsThreeItems    = 27 // with fewer rows, they show one item, from here three or more

	minColumnsWithVersion = 60

	minColumnsOfDiff = 24 // of the staged and unstaged changes next to or above each other
	minRowsOfDiff    = 5
)

// ------------------------------------
//
//	Work out the place of every panel for the size of the window and the focus, and fit the lists
//	and texts into them. Does nothing when neither changed.
//
// ------------------------------------
func Arrange(m *types.GittiModel) {
	arrangement := types.Arrangement{
		Width: m.Width, Height: m.Height, LeftRatio: m.WindowLeftPanelRatio, IsZoomed: m.IsZoomed,
		Focus: m.CurrentSelectedComponent, FocusedList: focusedList(m),
	}
	if arrangement == m.Arrangement {
		return
	}
	m.Arrangement = arrangement
	m.Places = placesFor(arrangement)

	width := max(1, m.Places.Lists().Width-borders)
	for i, component := range constant.ComponentPanelNavigationList {
		height := max(1, m.Places.Left[i].Height-borders)
		for _, panelList := range listsOfPanel(m, component) {
			panelList.SetSize(width, height)
		}
	}
	ResizeDetailPanels(m)
	m.CurrentLogComponentViewport.SetWidth(max(0, m.Places.Log.Width-borders))
	m.CurrentLogComponentViewport.SetHeight(max(0, m.Places.Log.Height-borders))
	m.CurrentLogComponentViewport.SetYOffset(m.CurrentLogComponentViewport.YOffset())
}

// ------------------------------------
//
//	Return the places of the panels. A wide window has the lists next to the details, a narrow and
//	tall one has them above the details, and any other one shows the side with the focus.
//
// ------------------------------------
func placesFor(a types.Arrangement) types.Places {
	window := types.Place{Width: a.Width, Height: a.Height - hintRows}
	isRightFocused := slices.Contains([]string{constant.DetailComponentPanel, constant.DetailComponentPanelTwo, constant.LogComponentPanel}, a.Focus)

	var places types.Places
	switch {
	case a.IsZoomed && !isRightFocused:
		places.Left[indexOfPanel(a.Focus)] = window
	case a.IsZoomed:
		places.Details, places.Log = placesOfDetails(window, a.Focus, false)
	case a.Width >= minColumnsSideBySide:
		lists, details := window, window
		lists.Width = int(float64(a.Width) * a.LeftRatio)
		details.X, details.Width = lists.Width, a.Width-lists.Width
		places.Left = placesOfLists(lists, a)
		places.Details, places.Log = placesOfDetails(details, a.Focus, window.Height >= minRowsWithLog)
	case window.Height >= minRowsStacked:
		lists, details := window, window
		lists.Height = max(minRowsAllFramed, window.Height/2)
		details.Y, details.Height = lists.Height, window.Height-lists.Height
		places.Left = placesOfLists(lists, a)
		places.Details, places.Log = placesOfDetails(details, a.Focus, false)
	case isRightFocused:
		places.Details, places.Log = placesOfDetails(window, a.Focus, false)
	default:
		places.Left = placesOfLists(window, a)
	}
	return places
}

// ------------------------------------
//
//	Share a column between the left panels. The one with the focus gets the most room.
//
// ------------------------------------
func placesOfLists(column types.Place, a types.Arrangement) [constant.LeftPanelCount]types.Place {
	var places [constant.LeftPanelCount]types.Place
	const lists = constant.LeftPanelCount - 1 // all but the status panel
	focused := indexOfPanel(a.FocusedList)
	if column.Height < minRowsAllLists {
		places[indexOfPanel(a.Focus)] = column
		return places
	}

	status, other := statusRows, 0
	rows := column.Height - statusRows
	isShared := a.FocusedList == "" && column.Height >= minRowsAllFramed
	switch {
	case column.Height < minRowsAllFramed:
		status, other = 1, 1
		rows = column.Height - status
	case isShared:
		focused = indexOfPanel(constant.ModifiedFilesComponentPanel) // gets the rows that cannot be shared equally
		other = rows / lists
	case column.Height < minRowsThreeItems:
		other = 1 + borders
	default:
		itemRows := rows - lists*borders
		other = max(constant.MinUnSelectedComponentPanelHeight, int(float64(itemRows)*(1.0-constant.SelectedLeftPanelComponentHeightRatio))/(lists-1)) + borders
	}
	y := column.Y
	for i := range places {
		height := other
		switch i {
		case 0:
			height = status
		case focused:
			height = rows - other*(lists-1)
		}
		places[i] = types.Place{X: column.X, Y: y, Width: column.Width, Height: height}
		y += height
	}
	return places
}

// ------------------------------------
//
//	Share the right side between the details and the log. Without room for both, the log is only
//	shown while it has the focus.
//
// ------------------------------------
func placesOfDetails(side types.Place, focus string, hasRoomForBoth bool) (details types.Place, log types.Place) {
	if !hasRoomForBoth {
		if focus == constant.LogComponentPanel {
			return types.Place{}, side
		}
		return side, types.Place{}
	}
	details, log = side, side
	log.Height = max(constant.MinLogComponentHeight, int(float64(side.Height-borders)*constant.LogComponentHeightRatio)) + borders
	details.Height -= log.Height
	log.Y += details.Height
	return details, log
}

// ------------------------------------
//
//	Return the places of the detail panels. They share the place of the details while a file has
//	staged and unstaged changes. Without room for both, only the one with the focus is shown.
//
// ------------------------------------
func detailPlaces(m *types.GittiModel) [2]types.Place {
	whole := m.Places.Details
	if !m.ShowDetailPanelTwo.Load() {
		return [2]types.Place{whole}
	}
	first, second := whole, whole
	// a cell of a terminal is about twice as high as it is wide
	isBesideNicer := (whole.Height-borders)*2 <= whole.Width
	fitsBeside, fitsBelow := whole.Width >= 2*minColumnsOfDiff, whole.Height >= 2*minRowsOfDiff
	switch {
	case fitsBeside && (isBesideNicer || !fitsBelow):
		first.Width /= 2
		second.X += first.Width
		second.Width -= first.Width
	case fitsBelow:
		first.Height /= 2
		second.Y += first.Height
		second.Height -= first.Height
	case m.CurrentSelectedComponent == constant.DetailComponentPanelTwo:
		return [2]types.Place{{}, whole}
	default:
		return [2]types.Place{whole}
	}
	return [2]types.Place{first, second}
}

// ------------------------------------
//
//	Return the left panel that gets the most room: the focused one, the one whose details have the
//	focus, or the branches while the status panel has it. "" when the log panel has the focus.
//
// ------------------------------------
func focusedList(m *types.GittiModel) string {
	component := m.CurrentSelectedComponent
	if component == constant.DetailComponentPanel || component == constant.DetailComponentPanelTwo {
		component = m.DetailPanelParentComponent
	}
	switch component {
	case constant.GitStatusComponentPanel:
		return constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel
	case constant.CommitFilesComponentPanel:
		return constant.CommitLogOrRefLogComponentPanel
	case constant.LogComponentPanel:
		return ""
	}
	return component
}

// ------------------------------------
//
//	Return the index of a left panel. The files of a commit are shown in the commit panel. A
//	component that is no left panel counts as the branches.
//
// ------------------------------------
func indexOfPanel(component string) int {
	if component == constant.CommitFilesComponentPanel {
		component = constant.CommitLogOrRefLogComponentPanel
	}
	if index := slices.Index(constant.ComponentPanelNavigationList[:], component); index >= 0 {
		return index
	}
	return 1
}
