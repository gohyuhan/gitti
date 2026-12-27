package tui

import (
	"fmt"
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
		lines[i] = ansi.Cut(lines[i], 0, app.model.WindowLeftPanelWidth)
	}
	return lines
}

func TestTheLeftPanelsFillEveryWindowSize(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("enter")
	if app.model.CurrentSelectedComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("enter opens %s", app.model.CurrentSelectedComponent)
	}
	for height := constant.MinHeight; height <= 60; height++ {
		for _, component := range append([]string{constant.GitStatusComponentPanel, constant.LogComponentPanel, constant.CommitFilesComponentPanel}, leftPanels...) {
			for _, isDetail := range []bool{false, true} {
				app.model.DetailPanelParentComponent, app.model.CurrentSelectedComponent = "", component
				if isDetail {
					app.model.DetailPanelParentComponent = component
					app.model.CurrentSelectedComponent = constant.DetailComponentPanel
				}
				app.resize(100, height)
				name := fmt.Sprintf("height %d, %s, details %t", height, component, isDetail)
				lines := strings.Split(app.screen(), "\n")
				if len(lines) != height {
					t.Fatalf("%s: %d rows are drawn", name, len(lines))
				}
				if last := app.leftColumn()[height-2]; !strings.ContainsAny(last, "╰╚") {
					t.Fatalf("%s: the left panels end before the hint line: %q", name, last)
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
			want := constant.CompactPanelHeight
			if other == component {
				want = 9
			}
			height := map[string]int{
				leftPanels[0]: app.model.LocalBranchesComponentPanelHeight, leftPanels[1]: app.model.ModifiedFilesComponentPanelHeight,
				leftPanels[2]: app.model.CommitLogComponentPanelHeight, leftPanels[3]: app.model.StashComponentPanelHeight,
			}[other]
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
	app.resize(80, constant.CompactLeftPanelWindowHeight)
	if got := app.model.StashComponentPanelHeight; got != constant.MinUnSelectedComponentPanelHeight {
		t.Errorf("a panel without focus has %d lines at %d rows", got, constant.CompactLeftPanelWindowHeight)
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
