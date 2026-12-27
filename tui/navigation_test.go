package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/rebase"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
)

// manyCommits makes a repository whose lists and diffs are longer than their panels.
func manyCommits(app *testApp) {
	app.manyCommits("main", 60)
	var long strings.Builder
	for i := range 300 {
		fmt.Fprintf(&long, "line %d\n", i)
	}
	for i := range 5 {
		app.write(fmt.Sprintf("file%d.txt", i), long.String())
	}
}

func (app *testApp) wheel(x int, y int, button tea.MouseButton) {
	app.t.Helper()
	app.send(tea.MouseWheelMsg(tea.Mouse{X: x, Y: y, Button: button}))
	app.settle()
}

// panelCenter finds a panel on the screen by its position function.
func (app *testApp) panelCenter(component string) (x int, y int) {
	app.t.Helper()
	for y := range app.model.Height {
		for _, x := range []int{5, app.model.WindowLeftPanelWidth + 5, app.model.Width - 5} {
			if at, top := layout.PanelAt(app.model, x, y); at == component && y > top+1 {
				return x, y
			}
		}
	}
	app.t.Fatalf("%s is not on the screen", component)
	return 0, 0
}

func TestNavigationKeysMoveTheSelectionOfAList(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	commits := &app.model.CurrentRepoCommitLogInfoList
	last, page := len(commits.Items())-1, commits.Paginator.PerPage
	if last != 60 || page < 3 || page >= last {
		t.Fatalf("%d commits, %d on a page", last+1, page)
	}
	for _, step := range []struct {
		key  string
		want int
	}{
		{"pgdown", page}, {"pgdown", 2 * page}, {"pgup", page}, {"G", last}, {"pgdown", last}, {"down", last},
		{"g", 0}, {"pgup", 0}, {"up", 0}, {"end", last}, {"home", 0}, {"j", 1}, {"k", 0},
	} {
		app.press(step.key)
		if got := commits.Index(); got != step.want {
			t.Fatalf("after %s the selection is %d, want %d", step.key, got, step.want)
		}
	}
	app.press("G")
	app.refresh()
	if got := commits.Index(); got != last {
		t.Fatalf("a refresh moved the selection to %d", got)
	}
	app.waitFor("details of the first commit", func() bool { return strings.Contains(app.detail(), "first commit") })
}

func TestNavigationKeysScrollTheDetailPanel(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("diff", func() bool { return strings.Contains(app.detail(), "line 299") })
	app.press("enter")
	vp := &app.model.DetailPanelViewport
	app.press("pgdown")
	if got := vp.YOffset(); got != vp.Height() {
		t.Fatalf("page down scrolled %d lines, want %d", got, vp.Height())
	}
	app.press("G")
	if !vp.AtBottom() {
		t.Fatal("G does not scroll to the end")
	}
	app.press("g")
	if !vp.AtTop() {
		t.Fatal("g does not scroll to the start")
	}
}

func TestNavigationKeysMoveTheLineEditingCursor(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("diff", func() bool { return strings.Contains(app.detail(), "line 299") })
	app.press("enter", "L")
	if !app.model.IsLineEditingState.Load() {
		t.Fatal("the line editing mode is off")
	}
	vp, cursor := &app.model.DetailPanelViewport, &app.model.LineEditingIndexPositionAndInfo
	total := vp.TotalLineCount()
	want := 0
	for _, step := range []struct {
		key  string
		move func(int) int
	}{
		{"down", func(i int) int { return i + 1 }},
		{"pgdown", func(i int) int { return i + vp.VisibleLineCount() }},
		{"pgdown", func(i int) int { return i + vp.VisibleLineCount() }},
		{"up", func(i int) int { return i - 1 }},
		{"pgup", func(i int) int { return i - vp.VisibleLineCount() }},
		{"G", func(int) int { return total - 1 }},
		{"down", func(int) int { return total - 1 }},
		{"g", func(int) int { return 0 }},
		{"up", func(int) int { return 0 }},
	} {
		want = step.move(want)
		app.press(step.key)
		row := cursor.DetailPanelViewportIndexPosition
		if got := cursor.DetailPanelViewportActualCurrentIndex; got != want || row != want-vp.YOffset() || row < 0 || row >= vp.VisibleLineCount() {
			t.Fatalf("after %s the cursor is on line %d in row %d (scrolled by %d), want line %d", step.key, got, row, vp.YOffset(), want)
		}
	}
}

func TestTheWheelMovesWhatIsUnderTheMouse(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("diff", func() bool { return strings.Contains(app.detail(), "line 299") })
	files, commits, detail := &app.model.CurrentRepoModifiedFilesInfoList, &app.model.CurrentRepoCommitLogInfoList, &app.model.DetailPanelViewport

	x, y := app.panelCenter(constant.ModifiedFilesComponentPanel)
	app.wheel(x, y, tea.MouseWheelDown)
	if files.Index() != 1 || detail.YOffset() != 0 {
		t.Fatalf("the wheel over the files selects %d and scrolls the diff by %d", files.Index(), detail.YOffset())
	}
	app.waitFor("diff of the second file", func() bool { return strings.Contains(app.detail(), "file1.txt") })

	x, y = app.panelCenter(constant.CommitLogOrRefLogComponentPanel)
	app.wheel(x, y, tea.MouseWheelDown)
	if commits.Index() != 1 || app.model.CurrentSelectedComponent != constant.ModifiedFilesComponentPanel {
		t.Fatalf("the wheel over the commits selects %d and focuses %s", commits.Index(), app.model.CurrentSelectedComponent)
	}

	x, y = app.panelCenter(constant.DetailComponentPanel)
	app.wheel(x, y, tea.MouseWheelDown)
	app.wheel(x, y, tea.MouseWheelDown)
	app.wheel(x, y, tea.MouseWheelUp)
	if detail.YOffset() != 1 || files.Index() != 1 {
		t.Fatalf("the wheel over the diff scrolls by %d and selects file %d", detail.YOffset(), files.Index())
	}

	app.press("enter", "L")
	app.wheel(5, 12, tea.MouseWheelDown)
	if files.Index() != 1 {
		t.Fatal("the wheel changed the file while its lines are edited")
	}
}

func TestPanelAtMatchesTheScreen(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.write("a.txt", "staged\n")
		app.git("add", ".")
		app.write("a.txt", "unstaged\n")
	})
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("two diffs", func() bool { return app.model.ShowDetailPanelTwo.Load() })
	check := func(name string) {
		t.Helper()
		screen := strings.Split(app.screen(), "\n")
		for y, line := range screen[:len(screen)-1] {
			for _, x := range []int{0, app.model.Width / 6, app.model.WindowLeftPanelWidth - 1, app.model.WindowLeftPanelWidth, app.model.Width - 1} {
				cell := ansi.Cut(line, x, x+1)
				_, top := layout.PanelAt(app.model, x, y)
				component, _ := layout.PanelAt(app.model, x, y)
				isTopLeft, isTopRight := cell == "╭" || cell == "╔", cell == "╮" || cell == "╗"
				if component == "" {
					t.Fatalf("%s: nothing at %d,%d (%q)", name, x, y, cell)
				}
				isTitle := app.model.IsLineEditingState.Load() && x >= app.model.WindowLeftPanelWidth && y < 3
				if (isTopLeft || isTopRight) != (y == top) && (x == 0 || x == app.model.Width-1 || x == app.model.WindowLeftPanelWidth) && !isTitle {
					t.Fatalf("%s: %q at %d,%d, but %s starts at row %d\n%s", name, cell, x, y, component, top, app.screen())
				}
				if (x == app.model.WindowLeftPanelWidth && isTopRight) || (x == app.model.WindowLeftPanelWidth-1 && isTopLeft) {
					t.Fatalf("%s: the panels do not meet at column %d", name, x)
				}
			}
		}
		if app.model.DetailComponentPanelLayout == constant.HORIZONTAL {
			middle := app.model.WindowLeftPanelWidth + app.model.DetailComponentPanelWidth/2
			_, top := layout.PanelAt(app.model, middle, 5)
			if cell := ansi.Cut(screen[top], middle, middle+1); cell != "╭" && cell != "╔" {
				t.Fatalf("%s: the second diff does not start at column %d (%q)", name, middle, cell)
			}
			if left, _ := layout.PanelAt(app.model, middle-1, 5); left != constant.DetailComponentPanel {
				t.Fatalf("%s: %s left of the second diff", name, left)
			}
		}
	}
	for _, size := range [][2]int{{140, 45}, {80, 24}, {200, 30}, {100, 60}, {81, 25}} {
		app.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		check(fmt.Sprintf("%v", size))
		app.press("enter", "L")
		check(fmt.Sprintf("%v with line editing", size))
		app.press("esc", "esc")
	}
}

func TestClickingADetailPanelFocusesIt(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.write("a.txt", "staged\n")
		app.git("add", ".")
		app.write("a.txt", "unstaged\n")
	})
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("two diffs", func() bool { return app.model.ShowDetailPanelTwo.Load() })
	for _, component := range []string{constant.DetailComponentPanelTwo, constant.DetailComponentPanel} {
		x, y := app.panelCenter(component)
		app.send(tea.MouseClickMsg(tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}))
		if got := app.model.CurrentSelectedComponent; got != component {
			t.Fatalf("clicked %s, %s has the focus", component, got)
		}
	}
	app.press("esc")
	if got := app.model.CurrentSelectedComponent; got != constant.ModifiedFilesComponentPanel {
		t.Fatalf("esc returns to %s", got)
	}
}

func TestEveryOutputPopUpScrolls(t *testing.T) {
	app := newTestApp(t)
	lines := strings.Repeat("output\n", 200)
	for popUpType, model := range map[string]any{
		constant.GitDeleteBranchOutputPopUp:           &branchPopUp.GitDeleteBranchOutputPopUpModel{BranchDeleteOutputViewport: viewport.New()},
		constant.CreateBranchBasedOnRemoteOutputPopUp: &branchPopUp.CreateBranchBasedOnRemoteOutputPopUpModel{CreateBranchBasedOnRemoteOutputViewport: viewport.New()},
		constant.DeleteTagOutputPopUp:                 &tagPopUp.DeleteTagOutputPopUpModel{DeleteTagOutputViewport: viewport.New()},
		constant.PushTagOutputPopUp:                   &tagPopUp.PushTagOutputPopUpModel{PushTagOutputViewport: viewport.New()},
		constant.FetchTagOutputPopUp:                  &tagPopUp.FetchTagOutputPopUpModel{FetchTagOutputViewport: viewport.New()},
		constant.GitRebaseOutputPopUp:                 &rebasePopUp.GitRebaseOutputPopUpModel{GitRebaseOutputViewport: viewport.New()},
		constant.InteractiveRebaseRewordOutputPopUp:   &interactiverebasePopUp.InteractiveRebaseRewordOutputPopUpModel{RewordOutputViewport: viewport.New()},
		constant.InteractiveRebaseDropOutputPopUp:     &interactiverebasePopUp.InteractiveRebaseDropOutputPopUpModel{DropOutputViewport: viewport.New()},
		constant.WorktreeAddNewWorktreeOutputPopUp:    &worktreePopUp.WorktreeAddNewWorktreeOutputPopUpModel{AddNewWorktreeOutputViewport: viewport.New()},
	} {
		utils.RestorePopUp(app.model, types.PopUpState{Type: popUpType, Model: model})
		vp := model.(types.ViewportPopUp).FocusedViewport()
		vp.SetWidth(40)
		vp.SetHeight(8)
		vp.SetContent(lines)
		app.press("down")
		app.wheel(0, 0, tea.MouseWheelDown)
		if got := vp.YOffset(); got != 2 {
			t.Errorf("%s scrolled by %d, want 2", popUpType, got)
		}
		app.press("G", "g", "pgdown")
		if got := vp.YOffset(); got != vp.Height() {
			t.Errorf("%s scrolled by %d after a page, want %d", popUpType, got, vp.Height())
		}
	}
}

func TestTheWheelMovesTheSelectionOfAPopUp(t *testing.T) {
	app := newTestApp(t)
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.press("n")
	app.wheel(0, 0, tea.MouseWheelDown)
	options := app.model.PopUpModel.(types.ListPopUp).FocusedList()
	if options.Index() != 1 || !strings.Contains(app.screen(), "2/4") {
		t.Fatalf("option %d is selected:\n%s", options.Index(), app.screen())
	}
}
