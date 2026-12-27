package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/types"
)

func (app *testApp) click(x int, y int) {
	app.t.Helper()
	app.screen() // a click is on what is drawn
	mouse := tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}
	app.send(tea.MouseClickMsg(mouse))
	app.send(tea.MouseReleaseMsg(mouse))
}

// screenLine returns a line of the screen from the column x on.
func (app *testApp) screenLine(x int, y int) string {
	return ansi.Cut(strings.Split(app.screen(), "\n")[y], x, app.model.Width)
}

func TestAClickSelectsTheRowUnderItInEveryPopUp(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		manyCommits(app)
		app.git("branch", "one")
		app.git("branch", "two")
	})
	clicked := 0
	for _, popUp := range everyPopUp(app) {
		app.resize(140, 45)
		app.open(popUp)
		if _, hasList := app.model.PopUp.(types.ListPopUp); !hasList {
			continue
		}
		for _, size := range [][2]int{{140, 45}, {60, 16}, {30, 9}} {
			app.resize(size[0], size[1])
			app.screen()
			for i, part := range app.model.PopUpParts {
				rows, isList := part.View.(*list.Model)
				if !isList {
					continue
				}
				first, end := rows.Paginator.GetSliceBounds(len(rows.Items()))
				for index := first; index < end; index++ {
					if index > first+3 && index < end-2 {
						continue
					}
					// the row with the mark shows where the item is
					rows.Select(index)
					app.screen()
					place := app.model.PopUpParts[i].Place
					x, y := app.model.PopUpPlace.X+place.X, app.model.PopUpPlace.Y+place.Y
					row := slices.IndexFunc(make([]int, place.Height), func(int) bool { y++; return strings.HasPrefix(app.screenLine(x, y-1), "❯") })
					if row < 0 {
						continue // another part of the popup is visible
					}
					rows.Select((index + 1) % len(rows.Items()))
					if rows.Paginator.Page != first/rows.Paginator.PerPage {
						rows.Select(first)
					}
					app.screen()
					place = app.model.PopUpParts[i].Place
					if place.Height <= row {
						continue
					}
					before := app.screenLine(x, y-1)
					if !strings.HasPrefix(before, "  ") && !strings.HasPrefix(before, "❯") {
						continue
					}
					app.model.Mouse = types.Mouse{}
					app.click(x+3, y-1)
					clicked++
					if size[1] > 20 && rows.Index() != index {
						t.Fatalf("%s at %v: a click on item %d selects %d\n%s", popUp.name, size, index, rows.Index(), app.screen())
					}
					if focused := app.model.PopUp.(types.ListPopUp).FocusedList(); focused != rows {
						t.Fatalf("%s: the clicked list has not got the focus", popUp.name)
					}
				}
			}
		}
	}
	if clicked < 60 {
		t.Fatalf("only %d rows were clicked", clicked)
	}
}

func TestAClickOutsideAPopUpKeepsIt(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.press("c")
	app.send(keyPress(t, "x"))
	before := app.screen()
	app.click(1, 1)
	app.click(app.model.Width-1, app.model.Height-1)
	if after := app.screen(); after != before {
		t.Fatalf("the screen was\n%s\nand is\n%s", before, after)
	}
}

func TestAClickMovesTheFocusBetweenInputs(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.press("c")
	app.screen()
	inputs := app.model.PopUp.(types.InputPopUp).Inputs()
	for _, i := range []int{1, 0} {
		place := app.model.PopUpParts[i].Place
		app.click(app.model.PopUpPlace.X+place.X+4, app.model.PopUpPlace.Y+place.Y)
		if !inputs[i].Focused() || inputs[1-i].Focused() {
			t.Fatalf("a click on input %d does not give it the focus", i)
		}
	}
}

func TestAClickOnATabShowsIt(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, width := range []int{200, 100, 60} {
		app.resize(width, 45)
		panels := map[string][]string{
			constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel: {constant.SHOW_TAG, constant.SHOW_WORKTREE, constant.SHOW_REMOTE, constant.SHOW_LOCAL_BRANCH},
			constant.CommitLogOrRefLogComponentPanel:                  {constant.SHOW_REFLOG, constant.SHOW_COMMITLOG},
		}
		for panel, tabs := range panels {
			for _, tab := range tabs {
				app.selectPanel(constant.StashComponentPanel)
				place := app.model.Places.Left[slices.Index(constant.ComponentPanelNavigationList[:], panel)]
				title := app.screenLine(0, place.Y)
				x := -1
				for column := range place.Width {
					if layout.TabAt(app.model, panel, column) == tab {
						x = column
						break
					}
				}
				if x < 0 || !strings.ContainsAny(ansi.Cut(title, x-2, x), "• ]") {
					t.Fatalf("%s starts at column %d of %q", tab, x, title)
				}
				app.click(x, place.Y)
				app.settle()
				m := app.model
				if m.CurrentSelectedComponent != panel || m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing != tab && m.CurrentCommitLogOrRefLogComponentShowing != tab {
					t.Fatalf("a click on %s at %d columns does not show it\n%s", tab, width, app.screen())
				}
			}
		}
	}
}

func TestADoubleClickIsTheEnterKey(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		manyCommits(app)
		app.git("branch", "other")
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	place := app.model.Places.Left[1]
	app.click(5, place.Y+2)
	app.model.Mouse.LastRow.Time = time.Now().Add(-time.Second)
	app.click(5, place.Y+2)
	if app.model.PopUp != nil {
		t.Fatal("two slow clicks are a double click")
	}
	app.click(5, place.Y+1)
	app.click(5, place.Y+2)
	if app.model.PopUp != nil {
		t.Fatal("clicks on two rows are a double click")
	}
	app.click(5, place.Y+2)
	app.wantPopUp((*branchPopUp.ChooseSwitchBranchTypePopUpModel)(nil))
}

// The first click gives the panel the focus, which moves its rows away from the mouse.
func TestADoubleClickInAnotherPanelKeepsTheClickedRow(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		manyCommits(app)
		for _, name := range []string{"one", "two", "three", "four"} {
			app.git("branch", name)
		}
	})
	panels := constant.ComponentPanelNavigationList
	lists := panels[1:] // the first panel is the status, which has no list
	for _, from := range lists {
		for _, to := range lists {
			clicked, _ := layout.PanelList(app.model, to)
			if from == to || clicked == nil || len(clicked.Items()) < 2 {
				continue
			}
			app.selectPanel(to)
			clicked.Select(0)
			app.selectPanel(from)
			app.screen()
			x, y := 5, app.model.Places.Left[slices.Index(panels[:], to)].Y+2
			app.click(x, y)
			row := clicked.Index()
			app.screen()
			app.click(x, y)
			if clicked.Index() != row {
				t.Errorf("from %s to %s: the second click moved from row %d to row %d", from, to, row, clicked.Index())
			}
			if app.model.PopUp == nil && app.model.CurrentSelectedComponent == to {
				t.Errorf("from %s to %s: the double click did nothing", from, to)
			}
			app.model.PopUp = nil
			app.model.Mouse.LastRow = types.RowClick{}
		}
	}
}

func TestADoubleClickPicksACommit(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, popUp := range everyPopUp(app) {
		if popUp.name != "InteractiveRebaseDropSelectionPopUp" {
			continue
		}
		app.open(popUp)
		opened := app.model.PopUp
		app.screen()
		place := app.model.PopUpParts[0].Place
		x, y := app.model.PopUpPlace.X+place.X+5, app.model.PopUpPlace.Y+place.Y
		app.click(x, y)
		app.click(x, y)
		app.wantPopUp(opened)
		if picked := strings.Count(app.screen(), "[X]") + strings.Count(app.screen(), "[x]") + strings.Count(app.screen(), "✓"); picked != 1 {
			t.Fatalf("%d commits are picked\n%s", picked, app.screen())
		}
	}
}

func TestTheDividerFollowsTheMouse(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, grab := range []int{0, 1} { // either of the two border columns
		app.model.WindowLeftPanelRatio = 0.45
		app.resize(140, 45)
		start := app.model.Places.Details.X
		app.send(tea.MouseClickMsg{X: start - grab, Y: 10, Button: tea.MouseLeft})
		for x := start - 8; x < start+8; x++ {
			app.send(tea.MouseMotionMsg{X: x, Y: 12, Button: tea.MouseLeft})
			if got := app.model.Places.Details.X; got != x+grab {
				t.Fatalf("the mouse is at %d and the details start at %d", x, got)
			}
		}
		app.send(tea.MouseReleaseMsg{X: start + 9, Y: 12, Button: tea.MouseLeft})
		if got := app.model.Places.Details.X; got != start+9+grab {
			t.Fatalf("the details start at %d after the release", got)
		}
		app.send(tea.MouseMotionMsg{X: start, Y: 12, Button: tea.MouseLeft})
		if got := app.model.Places.Details.X; got != start+9+grab {
			t.Fatal("the border still moves after the release")
		}
	}
	app.checkScreen("dragging")

	app.send(tea.MouseClickMsg{X: app.model.Places.Details.X, Y: 10, Button: tea.MouseLeft})
	for _, x := range []int{0, app.model.Width - 1} {
		app.send(tea.MouseMotionMsg{X: x, Y: 12, Button: tea.MouseLeft})
		if ratio := app.model.WindowLeftPanelRatio; ratio != settings.MINLEFTPANELWIDTHRATIO && ratio != settings.MAXLEFTPANELWIDTHRATIO {
			t.Fatalf("the mouse at %d makes the ratio %v", x, ratio)
		}
	}
}

func TestTheMouseFilterKeepsClicksAndReleases(t *testing.T) {
	filter := interaction.MouseThrottle()
	isKept := func(msg tea.Msg) bool { return filter(nil, msg) != nil }
	if !isKept(tea.MouseMotionMsg{}) {
		t.Fatal("the first motion is dropped")
	}
	if isKept(tea.MouseMotionMsg{}) || isKept(tea.MouseWheelMsg{}) {
		t.Fatal("a second motion at once is kept")
	}
	for _, msg := range []tea.Msg{tea.MouseClickMsg{}, tea.MouseReleaseMsg{}, tea.KeyPressMsg{}} {
		if !isKept(msg) {
			t.Fatalf("%T is dropped", msg)
		}
	}
}
