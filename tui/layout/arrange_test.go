package layout

import (
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// The panels have to cover every window exactly, and the one with the focus has to be readable.
func TestThePanelsCoverEveryWindow(t *testing.T) {
	const list = constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel
	focuses := [][2]string{
		{constant.DetailComponentPanel, list}, {constant.DetailComponentPanelTwo, constant.ModifiedFilesComponentPanel},
		{constant.DetailComponentPanel, ""}, {constant.LogComponentPanel, ""}, {constant.GitStatusComponentPanel, list},
		{constant.CommitFilesComponentPanel, constant.CommitLogOrRefLogComponentPanel},
	}
	for _, component := range constant.ComponentPanelNavigationList[1:] {
		focuses = append(focuses, [2]string{component, component})
	}
	check := func(a types.Arrangement) {
		places := placesFor(a)
		panels := append(places.Left[:], places.Details, places.Log)
		area := 0
		for i, panel := range panels {
			if panel.Height == 0 {
				continue
			}
			area += panel.Width * panel.Height
			if panel.X < 0 || panel.Y < 0 || panel.Width < 2 || panel.Height < 1 || panel.X+panel.Width > a.Width || panel.Y+panel.Height > a.Height-hintRows {
				t.Fatalf("%+v: panel %d is at %+v", a, i, panel)
			}
			for _, other := range panels[:i] {
				if other.Height > 0 && panel.X < other.X+other.Width && other.X < panel.X+panel.Width && panel.Y < other.Y+other.Height && other.Y < panel.Y+panel.Height {
					t.Fatalf("%+v: %+v and %+v overlap", a, panel, other)
				}
			}
		}
		if area != a.Width*(a.Height-hintRows) {
			t.Fatalf("%+v: the panels do not fill the window: %+v", a, places)
		}
		focused, rows := places.Details, 3
		switch a.Focus {
		case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		case constant.LogComponentPanel:
			focused = places.Log
		default:
			focused = places.Left[indexOfPanel(a.Focus)]
		}
		if a.Focus == constant.GitStatusComponentPanel {
			rows = 1
		}
		if focused.Height < rows {
			t.Fatalf("%+v: the panel with the focus is at %+v", a, focused)
		}
	}
	for width := constant.MinWidth; width <= 200; width++ {
		for height := constant.MinHeight; height <= 90; height++ {
			for _, focus := range focuses {
				for _, ratio := range []float64{0.3, 0.35, 0.65} {
					a := types.Arrangement{Width: width, Height: height, LeftRatio: ratio, Focus: focus[0], FocusedList: focus[1]}
					check(a)
					a.IsZoomed = true
					check(a)
				}
			}
		}
	}
}
