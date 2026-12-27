package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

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

// effectAt plays an animation and returns the screen after the given time.
func (app *testApp) effectAt(name string, origin types.Point, after time.Duration) []string {
	app.t.Helper()
	motion.Play(app.model, types.Effect{Animation: name, Origin: origin})
	if app.model.Motion.Effect.Animation != name {
		app.t.Fatalf("%s is not played", name)
	}
	app.model.Motion.Effect.Start = time.Now().Add(-after)
	return strings.Split(ansi.Strip(layout.GittiMainPageView(app.model)), "\n")
}

func TestEveryEffectFitsEveryWindow(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, size := range [][2]int{{constant.MinWidth, constant.MinHeight}, {60, 40}, {120, 40}, {260, 70}} {
		app.resize(size[0], size[1])
		app.model.Motion.Effect = types.Effect{}
		still := strings.Split(ansi.Strip(layout.GittiMainPageView(app.model)), "\n")
		for _, name := range effectNames() {
			isSeen := false
			for _, origin := range []types.Point{{}, {X: 1, Y: 1}, {X: size[0] - 1, Y: size[1] - 1}} {
				for after := 20 * time.Millisecond; after < 900*time.Millisecond; after += 110 * time.Millisecond {
					screen := app.effectAt(name, origin, after)
					isSeen = isSeen || !slices.Equal(screen[:len(screen)-1], still[:len(still)-1])
					if len(screen) != len(still) {
						t.Fatalf("%s in %v: %d lines, not %d", name, size, len(screen), len(still))
					}
					for i, line := range screen {
						if ansi.StringWidth(line) > size[0] {
							t.Fatalf("%s in %v: line %d is %d wide", name, size, i, ansi.StringWidth(line))
						}
					}
					if hint, want := strings.TrimRight(screen[len(screen)-1], " "), strings.TrimRight(still[len(still)-1], " "); hint != want {
						t.Fatalf("%s in %v covers the hint line: %q, not %q", name, size, hint, want)
					}
				}
			}
			if !isSeen {
				t.Errorf("%s in %v shows nothing", name, size)
			}
			if screen := app.effectAt(name, types.Point{}, 3*time.Second); !slices.Equal(screen, still) {
				t.Errorf("%s in %v leaves something behind", name, size)
			}
		}
	}
}

func TestAnEffectEndsAndLeavesTheScreenAsItWas(t *testing.T) {
	app := newTestApp(t, manyCommits)
	still := app.View().Content
	app.send(types.GittiTuiUpdateMsg{Event: constant.ANIMATION_EVENT, Data: types.Effect{Animation: settings.AnimationDelete}})
	app.model.Motion.NextTick = time.Time{}
	screens := app.playMotion(app.send(types.MotionTickMsg{}))
	if len(screens) < 10 || len(screens) > 60 {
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
