package layout

import (
	"charm.land/bubbles/v2/list"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the list that a left panel shows, and where its selection is remembered. Both are nil
//	for a component without a list.
//
// ------------------------------------
func PanelList(m *types.GittiModel, component string) (*list.Model, *int) {
	selections := &m.ListNavigationIndexPosition
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return &m.CurrentRepoBranchesInfoList, &selections.LocalBranchComponent
		case constant.SHOW_TAG:
			return &m.CurrentRepoTagInfoList, &selections.TagComponent
		case constant.SHOW_REMOTE:
			return &m.CurrentRepoRemoteInfoList, &selections.RemoteComponent
		case constant.SHOW_WORKTREE:
			return &m.CurrentRepoWorktreeInfoList, &selections.WorktreeComponent
		}
	case constant.ModifiedFilesComponentPanel:
		return &m.CurrentRepoModifiedFilesInfoList, &selections.ModifiedFilesComponent
	case constant.CommitLogOrRefLogComponentPanel:
		switch m.CurrentCommitLogOrRefLogComponentShowing {
		case constant.SHOW_COMMITLOG:
			return &m.CurrentRepoCommitLogInfoList, &selections.CommitLogComponent
		case constant.SHOW_REFLOG:
			return &m.CurrentRepoRefLogInfoList, &selections.RefLogComponent
		}
	case constant.CommitFilesComponentPanel:
		return &m.CurrentRepoCommitFilesList, &selections.CommitFilesComponent
	case constant.StashComponentPanel:
		return &m.CurrentRepoStashInfoList, &selections.StashComponent
	}
	return nil, nil
}

// ------------------------------------
//
//	Return the place that the running animation stays in: its popup or its panel
//
// ------------------------------------
func effectPlace(m *types.GittiModel) types.Place {
	switch effect := m.Motion.Effect; {
	case effect.PopUp != nil:
		return m.PopUpPlace
	case effect.Component == constant.DetailComponentPanel:
		return m.Places.Details
	case effect.Component == constant.LogComponentPanel:
		return m.Places.Log
	default:
		return m.Places.Left[indexOfPanel(effect.Component)]
	}
}

// ------------------------------------
//
//	Return the middle of the selected row of the list panel with the focus, or the zero Point
//
// ------------------------------------
func SelectedRowCenter(m *types.GittiModel) types.Point {
	for i, component := range constant.ComponentPanelNavigationList {
		if component == constant.CommitLogOrRefLogComponentPanel {
			component = commitPanel(m)
		}
		rows, _ := PanelList(m, component)
		if component != m.CurrentSelectedComponent || rows == nil || m.Places.Left[i].Height == 0 {
			continue
		}
		first, _ := rows.Paginator.GetSliceBounds(len(rows.Items()))
		place := m.Places.Left[i]
		return types.Point{X: place.Center().X, Y: min(place.Y+1+rows.Index()-first, place.Y+place.Height-1)}
	}
	return types.Point{}
}

// ------------------------------------
//
//	Return every list that a left panel can show
//
// ------------------------------------
func listsOfPanel(m *types.GittiModel, component string) []*list.Model {
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		return []*list.Model{&m.CurrentRepoBranchesInfoList, &m.CurrentRepoTagInfoList, &m.CurrentRepoRemoteInfoList, &m.CurrentRepoWorktreeInfoList}
	case constant.ModifiedFilesComponentPanel:
		return []*list.Model{&m.CurrentRepoModifiedFilesInfoList}
	case constant.CommitLogOrRefLogComponentPanel:
		return []*list.Model{&m.CurrentRepoCommitLogInfoList, &m.CurrentRepoRefLogInfoList, &m.CurrentRepoCommitFilesList}
	case constant.StashComponentPanel:
		return []*list.Model{&m.CurrentRepoStashInfoList}
	}
	return nil
}

// ------------------------------------
//
//	Return the component at a position of the screen and the row of its top border, or "" when
//	there is none
//
// ------------------------------------
func PanelAt(m *types.GittiModel, x int, y int) (component string, top int) {
	for i, place := range m.Places.Left {
		if place.Contains(x, y) {
			component = constant.ComponentPanelNavigationList[i]
			if component == constant.CommitLogOrRefLogComponentPanel {
				component = commitPanel(m)
			}
			return component, place.Y
		}
	}
	for i, place := range detailPlaces(m) {
		if place.Contains(x, y) {
			return [...]string{constant.DetailComponentPanel, constant.DetailComponentPanelTwo}[i], place.Y
		}
	}
	if m.Places.Log.Contains(x, y) {
		return constant.LogComponentPanel, m.Places.Log.Y
	}
	return "", 0
}

// ------------------------------------
//
//	Report whether the column x is the border between the lists and the details next to them
//
// ------------------------------------
func IsDivider(m *types.GittiModel, x int, y int) bool {
	right := m.Places.Details.X
	return right > 0 && y < m.Height-hintRows && (x == right || x == right-1)
}

// ------------------------------------
//
//	Return the share of the window that makes the left panels columns wide
//
// ------------------------------------
func LeftPanelRatio(m *types.GittiModel, columns int) float64 {
	// half a column more, so that rounding never makes them narrower
	return (float64(columns) + 0.5) / float64(max(1, m.Width))
}
