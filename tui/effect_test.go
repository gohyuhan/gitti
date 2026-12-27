package tui

import (
	"image/color"
	"reflect"
	"slices"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/motion"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// withoutEffect are the animations that glow over a text instead of playing over the screen
var withoutEffect = []string{settings.AnimationStage, settings.AnimationCopy}

func effectNames() []string {
	return slices.DeleteFunc(slices.Clone(settings.AnimationNames), func(name string) bool {
		return slices.Contains(withoutEffect, name)
	})
}

// cell is what can be seen in one place of the screen.
type cell struct {
	glyph      string
	foreground color.Color
	background color.Color
	attributes uint8
}

// cellsOf returns the cells of a screen by row and column.
func cellsOf(width int, height int, content string) [][]cell {
	canvas := lipgloss.NewCanvas(width, height).Compose(lipgloss.NewLayer(content))
	rows := make([][]cell, height)
	for y := range rows {
		rows[y] = make([]cell, width)
		for x := range width {
			if drawn := canvas.CellAt(x, y); drawn != nil {
				rows[y][x] = cell{drawn.Content, drawn.Style.Fg, drawn.Style.Bg, drawn.Style.Attrs}
			}
		}
	}
	return rows
}

func TestEveryEffectStaysInsideItsPopUpOrPanel(t *testing.T) {
	app := newTestApp(t, manyCommits)
	m := app.model
	for _, size := range [][2]int{{constant.MinWidth, constant.MinHeight}, {60, 40}, {120, 40}, {260, 70}} {
		app.resize(size[0], size[1])
		for _, component := range []string{"popup", constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel, constant.CommitLogOrRefLogComponentPanel, constant.DetailComponentPanel} {
			m.PopUp, m.Motion.Effect = nil, types.Effect{}
			if component == "popup" {
				m.PopUp = &outputPopUp.PopUp{Title: "Push", State: outputPopUp.Succeeded}
			}
			still := cellsOf(size[0], size[1], layout.GittiMainPageView(m))
			place := m.PopUpPlace
			switch component {
			case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
				place = m.Places.Left[1]
			case constant.CommitLogOrRefLogComponentPanel:
				place = m.Places.Left[3]
			case constant.DetailComponentPanel:
				place = m.Places.Details
			}
			inside := types.Place{X: place.X + 1, Y: place.Y + 1, Width: place.Width - 2, Height: place.Height - 2}
			for _, name := range effectNames() {
				changed := 0
				for i, origin := range []types.Point{{}, {X: place.X + 1, Y: place.Y + place.Height - 2}} {
					for after := time.Duration(20+110*i) * time.Millisecond; after < 900*time.Millisecond; after += 220 * time.Millisecond {
						motion.Play(m, types.Effect{Animation: name, PopUp: m.PopUp, Component: component, Origin: origin})
						if m.Motion.Effect.Animation != name {
							t.Fatalf("%s is not played", name)
						}
						m.Motion.Effect.Start = time.Now().Add(-after)
						for y, row := range cellsOf(size[0], size[1], layout.GittiMainPageView(m)) {
							for x, glyph := range row {
								if glyph == still[y][x] {
									continue
								}
								if changed++; !inside.Contains(x, y) {
									t.Fatalf("%s in the %s of %v changes the cell %d, %d outside of %v", name, component, size, x, y, inside)
								}
							}
						}
					}
				}
				if changed == 0 && inside.Height > 3 {
					t.Errorf("%s in the %s of %v shows nothing", name, component, size)
				}
				m.Motion.Effect.Start = time.Now().Add(-3 * time.Second)
				if got := cellsOf(size[0], size[1], layout.GittiMainPageView(m)); !reflect.DeepEqual(got, still) {
					t.Errorf("%s in the %s of %v leaves something behind", name, component, size)
				}
			}
		}
	}
}

func TestAnEffectBelongsToItsPopUp(t *testing.T) {
	app := newTestApp(t, manyCommits)
	m := app.model
	own, other := &outputPopUp.PopUp{Title: "Push"}, &outputPopUp.PopUp{Title: "Pull"}
	played := types.Effect{Animation: settings.AnimationPush, PopUp: own}

	m.PopUp = other
	motion.Play(m, played)
	if m.Motion.Effect.Animation != "" {
		t.Error("it is played in another popup")
	}
	m.PopUp = own
	motion.Play(m, played)
	m.PopUp = nil
	app.send(types.MotionTickMsg{})
	if m.Motion.Effect != (types.Effect{}) {
		t.Error("it is still played after its popup was closed")
	}
	motion.Play(m, played)
	if m.Motion.Effect.PopUp != nil || m.Motion.Effect.Component != m.CurrentSelectedComponent {
		t.Errorf("a popup closed before the end: %+v is not played in the selected panel", m.Motion.Effect)
	}
}

func TestAnEffectEndsAndLeavesTheScreenAsItWas(t *testing.T) {
	app := newTestApp(t, manyCommits)
	still := app.View().Content
	app.send(types.GittiTuiUpdateMsg{Event: constant.ANIMATION_EVENT, Data: types.Effect{Animation: settings.AnimationDelete}})
	app.model.Motion.NextTick = time.Time{}
	screens := app.playMotion(app.send(types.MotionTickMsg{}))
	if len(screens) < 10 || len(screens) > 80 {
		t.Errorf("%d frames in one second", len(screens))
	}
	if screens[len(screens)-1] != still || app.model.Motion.Effect != (types.Effect{}) {
		t.Error("the screen is not as it was")
	}
}

func TestEachAnimationCanBeTurnedOff(t *testing.T) {
	app := newTestApp(t, manyCommits)
	isPlayed := func(name string) bool {
		app.model.Motion.Effect = types.Effect{}
		motion.Play(app.model, types.Effect{Animation: name})
		return app.model.Motion.Effect.Animation == name
	}
	for _, off := range effectNames() {
		settings.GITTICONFIGSETTINGS.AnimationsOff = []string{off}
		for _, name := range effectNames() {
			if isPlayed(name) == (name == off) {
				t.Errorf("%s is played: %v, while %s is off", name, name == off, off)
			}
		}
	}
	settings.GITTICONFIGSETTINGS.AnimationsOff = nil
	settings.GITTICONFIGSETTINGS.Animation = false
	for _, name := range effectNames() {
		if isPlayed(name) {
			t.Errorf("%s is played while all are off", name)
		}
	}
}

func TestActionsPlayTheirAnimation(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		manyCommits(app)
		app.git("branch", "one")
		app.git("branch", "two")
		app.git("tag", "v1")
	})
	m := app.model
	plays := func(want string, action func()) {
		t.Helper()
		m.PopUp, m.Motion.Effect = nil, types.Effect{}
		action()
		app.waitFor("the animation "+want, func() bool { return m.Motion.Effect.Animation == want })
	}
	plays(settings.AnimationCreate, func() { services.GitCreateNewBranchService(m, "three") })
	plays(settings.AnimationSwitchBranch, func() { services.GitSwitchBranchService(m, "one", git.SWITCHBRANCH, false) })
	plays(settings.AnimationMerge, func() { services.GitMergeService(m, []string{"two"}) })
	plays(settings.AnimationRebase, func() { services.GitRebaseService(m, "", "two") })
	plays(settings.AnimationDelete, func() { services.GitDeleteBranchService(m, "two") })
	app.write("a.txt", "changed\n")
	app.git("add", "-A")
	plays(settings.AnimationStash, func() { services.StartGitStashOperation(m, git.STASHALL, "", "", "later") })
	plays(settings.AnimationStashPop, func() { services.StartGitStashOperation(m, git.POPSTASH, "", "stash@{0}", "") })
	plays(settings.AnimationReset, func() { services.GitResetLatestCommitService(m, git.RESETHARD) })

	// a failed action has no animation
	m.PopUp, m.Motion.Effect = nil, types.Effect{}
	services.GitDeleteBranchService(m, "unknown")
	app.waitFor("the failure", func() bool {
		popUp, ok := m.PopUp.(*outputPopUp.PopUp)
		return ok && popUp.State == outputPopUp.Failed
	})
	app.settle()
	if m.Motion.Effect != (types.Effect{}) {
		t.Errorf("a failed action plays %s", m.Motion.Effect.Animation)
	}
}

func TestTheExplosionStartsAtTheSelectedRow(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		manyCommits(app)
		app.git("branch", "one")
		app.git("branch", "two")
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.model.CurrentRepoBranchesInfoList.Select(2)
	app.screen()
	point, panel := layout.SelectedRowCenter(app.model), app.model.Places.Left[1]
	if point.Y != panel.Y+3 || !panel.Contains(point.X, point.Y) {
		t.Errorf("the explosion starts at %v in the panel %v", point, panel)
	}
}

func TestTheWindowCanBeResizedDuringAnEffect(t *testing.T) {
	app := newTestApp(t, manyCommits)
	m := app.model
	sizes := [][2]int{{120, 40}, {119, 40}, {60, 40}, {260, 70}, {constant.MinWidth, constant.MinHeight}, {5, 2}, {80, 24}, {200, 8}, {24, 60}, {120, 40}}
	for _, component := range []string{"popup", constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel, constant.StashComponentPanel, constant.DetailComponentPanel} {
		for _, name := range effectNames() {
			app.resize(sizes[0][0], sizes[0][1])
			m.PopUp = nil
			if component == "popup" {
				m.PopUp = &outputPopUp.PopUp{Title: "Push", State: outputPopUp.Succeeded}
			}
			motion.Play(m, types.Effect{Animation: name, PopUp: m.PopUp, Component: component, Origin: types.Point{X: 40, Y: 20}})
			for i, size := range sizes {
				app.resize(size[0], size[1])
				m.Motion.Effect.Start = time.Now().Add(-time.Duration(150+70*i) * time.Millisecond)
				app.checkScreen(name + " in the " + component)
				if size[0] < constant.MinWidth {
					continue
				}
				playing, effect := cellsOf(size[0], size[1], app.View().Content), m.Motion.Effect
				if effect.Animation != name {
					t.Fatalf("%s in the %s ends at %v", name, component, size)
				}
				m.Motion.Effect = types.Effect{}
				still := cellsOf(size[0], size[1], app.View().Content)
				place := m.PopUpPlace
				switch component {
				case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
					place = m.Places.Left[1]
				case constant.StashComponentPanel:
					place = m.Places.Left[4]
				case constant.DetailComponentPanel:
					place = m.Places.Details
				}
				m.Motion.Effect = effect
				for y, row := range playing {
					for x, glyph := range row {
						if glyph != still[y][x] && (x <= place.X || y <= place.Y || x >= place.X+place.Width-1 || y >= place.Y+place.Height-1) {
							t.Fatalf("%s in the %s changes the cell %d, %d outside of %v after a resize to %v", name, component, x, y, place, size)
						}
					}
				}
			}
		}
	}
}
