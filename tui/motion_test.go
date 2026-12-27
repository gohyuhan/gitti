package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

// playMotion runs the timers of the animations until there is none left, and returns the screen
// after each of them.
func (app *testApp) playMotion(cmd tea.Cmd) (screens []string) {
	app.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); cmd != nil; {
		if time.Now().After(deadline) {
			app.t.Fatal("the animation does not end")
		}
		msg, ok := cmd().(types.MotionTickMsg)
		if !ok {
			app.t.Fatal("this is not a timer of an animation")
		}
		cmd = app.send(msg)
		screens = append(screens, app.View().Content)
	}
	return screens
}

// soonOver makes the message in the hint line older, so that a test does not wait for its end.
func (app *testApp) soonOver() tea.Cmd {
	app.model.Motion.NoticeTime = app.model.Motion.NoticeTime.Add(-2400 * time.Millisecond)
	app.model.Motion.NextTick = time.Time{}
	return app.send(types.MotionTickMsg{})
}

func TestNothingMovesWithoutAnAction(t *testing.T) {
	app := openDiff(t)
	for _, key := range []string{"down", "2", "enter", "esc", "?", "esc"} {
		if app.send(keyPress(t, key)) != nil {
			t.Errorf("%s starts a timer", key)
		}
		app.settle()
	}
	app.refresh()
	if app.send(types.MotionTickMsg{}) != nil {
		t.Error("a timer starts another one")
	}
}

func TestAMessageShowsAndFades(t *testing.T) {
	app := newTestApp(t, manyCommits)
	if app.send(types.CopyFinishedMsg{Value: "the text"}) == nil {
		t.Fatal("there is no timer")
	}
	screens := append([]string{app.View().Content}, app.playMotion(app.soonOver())...)
	if len(screens) < 5 || len(screens) > 60 {
		t.Errorf("%d frames", len(screens))
	}
	if first := hintOf(screens[0]); !strings.Contains(first, "✔ Copied") || !strings.Contains(first, "the text") {
		t.Errorf("the hint line is %q", first)
	}
	if last := hintOf(screens[len(screens)-1]); strings.Contains(last, "Copied") {
		t.Errorf("the message stays: %q", last)
	}
	different := map[string]bool{}
	for _, screen := range screens {
		different[screen] = true
	}
	if len(different) < 5 {
		t.Errorf("only %d frames differ", len(different))
	}

	settings.GITTICONFIGSETTINGS.Animation = false
	app.send(types.ClipboardReadMsg{Err: errors.New("no clipboard")})
	screens = app.playMotion(app.soonOver())
	if len(screens) != 1 || strings.Contains(hintOf(screens[0]), "no clipboard") {
		t.Errorf("without animations there are %d frames", len(screens))
	}
}

func hintOf(screen string) string {
	lines := strings.Split(strings.TrimRight(screen, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestAMessageFitsEveryWidth(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.send(types.CopyFinishedMsg{Value: strings.Repeat("long 語 ", 60)})
	for width := 200; width >= 20; width -= 9 {
		app.resize(width, 24)
		app.checkScreen("a message")
		if width >= 60 && !strings.Contains(hintLine(app), "[?] all keys") {
			t.Errorf("%d columns: the way to all keys is not shown: %q", width, hintLine(app))
		}
	}
}

func TestStagedFilesGlow(t *testing.T) {
	const glow = "48;2;152;251;152" // the green background
	for _, isOn := range []bool{true, false} {
		app := newTestApp(t, func(app *testApp) {
			app.write("a.txt", "b\n")
			app.write("new.txt", "b\n")
			app.write("other.txt", "b\n")
		})
		settings.GITTICONFIGSETTINGS.Animation = isOn
		app.selectPanel(constant.ModifiedFilesComponentPanel)
		app.settle()
		app.send(keyPress(t, "space"))
		app.settle()
		app.refresh()
		if glowing := len(app.model.Motion.GlowingFiles); isOn != (glowing == 1) {
			t.Fatalf("animations %t: %d files glow", isOn, glowing)
		}
		if !isOn {
			continue
		}
		app.model.Motion.GlowTime = time.Now().Add(-150 * time.Millisecond)
		app.checkScreen("a file glows")
		if got := strings.Count(app.View().Content, glow); got != 1 {
			t.Errorf("%d rows glow", got)
		}
		app.model.Motion.NextTick = time.Time{}
		app.model.Motion.Notice = ""
		screens := app.playMotion(app.send(types.MotionTickMsg{}))
		if strings.Contains(screens[len(screens)-1], glow) || app.model.Motion.GlowingFiles != nil {
			t.Error("the glow does not end")
		}

		// a change that is not the user's
		app.git("add", ".")
		app.model.Motion.StagedTime = time.Now().Add(-time.Minute)
		app.refresh()
		if app.model.Motion.GlowingFiles != nil {
			t.Error("a change from outside glows")
		}
	}
}

func TestUnstagedFilesGlowRedInTheOtherDirection(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "b\n") })
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.settle()
	for _, want := range []struct {
		name  string
		isRed bool
	}{{"stage", false}, {"unstage", true}} {
		app.send(keyPress(t, "space"))
		app.settle()
		app.refresh()
		app.model.Motion.GlowTime = time.Now().Add(-350 * time.Millisecond)
		place := app.model.Places.Left[2]
		cells := cellsOf(app.model.Width, app.model.Height, app.View().Content)
		left, right := cells[place.Y+1][place.X+2].background, cells[place.Y+1][place.X+place.Width-3].background
		shown, gone := right, left
		if want.isRed {
			shown, gone = left, right
		}
		if shown == nil {
			t.Fatalf("%s: the side that leaves last does not glow", want.name)
		}
		red, green, _, _ := shown.RGBA()
		if (red > green) != want.isRed {
			t.Errorf("%s: the glow has the color %v", want.name, shown)
		}
		if gone != nil {
			goneRed, goneGreen, _, _ := gone.RGBA()
			if max(goneRed, goneGreen) >= max(red, green) {
				t.Errorf("%s: the glow leaves in the wrong direction", want.name)
			}
		}
	}
}

func TestCopiedTextGlowsAndIsNoLongerMarked(t *testing.T) {
	for _, isOn := range []bool{true, false} {
		app := openDiff(t)
		settings.GITTICONFIGSETTINGS.Animation = isOn
		if app.dragText("one()", "one()") == "" || !strings.Contains(app.View().Content, "\x1b[38;2;26;27;38;48;2;152;251;152m") {
			t.Fatalf("animations %t: the copied text does not glow", isOn)
		}
		app.model.Motion.NextTick = time.Time{}
		app.model.Motion.Notice = ""
		app.playMotion(app.send(types.MotionTickMsg{}))
		if textview.HasSelection(app.model) {
			t.Errorf("animations %t: the copied text stays marked", isOn)
		}
	}
}
