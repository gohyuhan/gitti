package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
)

var leftPanels = []string{
	constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel, constant.ModifiedFilesComponentPanel,
	constant.CommitLogOrRefLogComponentPanel, constant.StashComponentPanel,
}

func (app *testApp) resize(width int, height int) {
	app.t.Helper()
	app.send(tea.WindowSizeMsg{Width: width, Height: height})
}

// leftColumn returns the lines of the left panels.
func (app *testApp) leftColumn() []string {
	lines := strings.Split(app.screen(), "\n")
	lines = lines[:len(lines)-1]
	for i := range lines {
		lines[i] = ansi.Cut(lines[i], 0, app.model.Places.Lists().Width)
	}
	return lines
}

// panelRows returns the number of rows inside the border of a left panel.
func (app *testApp) panelRows(component string) int {
	return app.model.Places.Left[slices.Index(constant.ComponentPanelNavigationList[:], component)].Height - 2
}

// checkScreen fails when the screen is not exactly as large as the window.
func (app *testApp) checkScreen(name string) {
	app.t.Helper()
	width, height := app.model.Width, app.model.Height
	screen := app.screen()
	lines := strings.Split(screen, "\n")
	if isTooSmall := width < constant.MinWidth || height < constant.MinHeight; isTooSmall {
		if len(lines) != 1 || ansi.StringWidth(screen) > width {
			app.t.Fatalf("%s: %q", name, screen)
		}
		return
	}
	if len(lines) != height {
		app.t.Fatalf("%s: %d rows are drawn\n%s", name, len(lines), screen)
	}
	for row, line := range lines {
		if got := ansi.StringWidth(line); got != width {
			app.t.Fatalf("%s: row %d is %d cells wide\n%s", name, row, got, screen)
		}
	}
}

func TestTheScreenFitsEveryWindowSize(t *testing.T) {
	app := newTestApp(t, manyCommits, func(app *testApp) {
		app.write("a.txt", "staged\n")
		app.git("add", ".")
		app.write("a.txt", "unstaged\n")
	})
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("enter")
	var sizes [][2]int
	for width := 1; width <= 200; width += 13 {
		sizes = append(sizes, [2]int{width, 24}, [2]int{width, 45})
	}
	for height := 1; height <= 60; height += 1 + height/10 {
		sizes = append(sizes, [2]int{20 + height, height}, [2]int{100, height})
	}
	components := append([]string{constant.GitStatusComponentPanel, constant.LogComponentPanel, constant.CommitFilesComponentPanel}, leftPanels...)
	for _, size := range sizes {
		for _, component := range components {
			for _, focus := range []string{component, constant.DetailComponentPanel, constant.DetailComponentPanelTwo} {
				app.model.DetailPanelParentComponent, app.model.CurrentSelectedComponent = "", focus
				if focus != component {
					app.model.DetailPanelParentComponent = component
				}
				app.model.ShowDetailPanelTwo.Store(component == constant.ModifiedFilesComponentPanel)
				for _, app.model.IsZoomed = range []bool{false, true} {
					app.resize(size[0], size[1])
					app.checkScreen(fmt.Sprintf("%v, %s in %s, zoom %t", size, focus, component, app.model.IsZoomed))
				}
			}
		}
	}
}

func TestAShortWindowGivesTheFocusedPanelTheRoom(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.resize(80, 24)
	for _, component := range leftPanels {
		app.selectPanel(component)
		for _, other := range leftPanels {
			want := 1
			if other == component {
				want = 9
			}
			height := app.panelRows(other)
			if height != want {
				t.Errorf("%s has the focus and %s has %d lines, want %d", component, other, height, want)
			}
		}
	}
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	left := strings.Join(app.leftColumn(), "\n")
	for _, want := range []string{"[1]", "1/1", "[2]", "1/5", "1/61", "[4]", "0/0"} {
		if !strings.Contains(left, want) {
			t.Errorf("%q is not on the screen", want)
		}
	}
	if t.Failed() {
		t.Log("\n" + app.screen())
	}
	app.resize(80, 28)
	if got := app.panelRows(constant.StashComponentPanel); got != constant.MinUnSelectedComponentPanelHeight {
		t.Errorf("a panel without focus has %d lines at %d rows", got, 28)
	}
}

func TestACompactPanelKeepsItsSelectionAndFilter(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.resize(80, 24)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("down", "down", "down")
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	if !strings.Contains(strings.Join(app.leftColumn(), "\n"), "4/5") {
		t.Fatalf("the position of the files is not shown:\n%s", app.screen())
	}
	app.model.PanelFilterQuery[constant.ModifiedFilesComponentPanel] = "file"
	app.refresh()
	if !strings.Contains(strings.Join(app.leftColumn(), "\n"), "/file") {
		t.Fatalf("the filter of the files is not shown:\n%s", app.screen())
	}
	delete(app.model.PanelFilterQuery, constant.ModifiedFilesComponentPanel)
	app.refresh()

	files := &app.model.CurrentRepoModifiedFilesInfoList
	selected := files.Index()
	x, y := app.titleRow(constant.ModifiedFilesComponentPanel)
	app.send(tea.MouseClickMsg(tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}))
	if app.model.CurrentSelectedComponent != constant.ModifiedFilesComponentPanel || files.Index() != selected {
		t.Fatalf("a click on the title focuses %s and selects %d, want %d", app.model.CurrentSelectedComponent, files.Index(), selected)
	}
	if !strings.Contains(strings.Join(app.leftColumn(), "\n"), "file0.txt") {
		t.Fatalf("the clicked panel does not show its files:\n%s", app.screen())
	}
}

func (app *testApp) titleRow(component string) (x int, y int) {
	app.t.Helper()
	for y := range app.model.Height {
		if at, top := layout.PanelAt(app.model, 5, y); at == component {
			return 5, top + 1
		}
	}
	app.t.Fatalf("%s is not on the screen", component)
	return 0, 0
}

func TestZShowsOnlyTheSelectedPanel(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	before := app.screen()
	wantOnly := func(component string) {
		t.Helper()
		app.checkScreen(component)
		for _, corner := range [][2]int{{0, 0}, {139, 0}, {0, 43}, {139, 43}} {
			if at, _ := layout.PanelAt(app.model, corner[0], corner[1]); at != component {
				t.Fatalf("%s is at %v, want %s\n%s", at, corner, component, app.screen())
			}
		}
	}
	app.press("z")
	wantOnly(constant.ModifiedFilesComponentPanel)
	if !strings.Contains(app.screen(), "[z] all panels") {
		t.Errorf("the way back is not shown:\n%s", app.screen())
	}
	app.press("enter")
	wantOnly(constant.DetailComponentPanel)
	app.press("esc", "3")
	wantOnly(constant.CommitLogOrRefLogComponentPanel)
	app.press("/")
	wantOnly(constant.LogComponentPanel)
	app.press("esc")
	wantOnly(constant.CommitLogOrRefLogComponentPanel)
	app.press("2", "z")
	app.waitFor("the same screen as before", func() bool { return app.screen() == before })
}
