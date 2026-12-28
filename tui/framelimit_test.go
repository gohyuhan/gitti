package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
)

// limitedScreen sends the message like Bubble Tea does, and returns the screen after it.
func limitedScreen(limiter tea.Model, msg tea.Msg) (string, tea.Cmd) {
	_, cmd := limiter.Update(msg)
	return ansi.Strip(limiter.View().Content), cmd
}

func TestFastMessagesShareAScreen(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	limiter := LimitFrames(app.GittiAppModel).(*frameLimiter)
	first := ansi.Strip(limiter.View().Content)
	down := tea.KeyPressMsg{Code: tea.KeyDown}

	limiter.drawnAt = time.Now().Add(time.Hour) // the next screen is not due
	selected := app.model.CurrentRepoCommitLogInfoList.Index()
	for range 5 {
		if screen, _ := limitedScreen(limiter, down); screen != first {
			t.Fatal("a screen was drawn before its time")
		}
	}
	if got := app.model.CurrentRepoCommitLogInfoList.Index(); got != selected+5 {
		t.Fatalf("the keys must act at once: row %d, want %d", got, selected+5)
	}
	if !limiter.isTimed {
		t.Fatal("nothing draws the screen after the last key")
	}

	if screen, _ := limitedScreen(limiter, drawScreenMsg{}); screen != app.screen() || screen == first {
		t.Fatalf("the last screen is missing\n%s", screen)
	}
	if limiter.isTimed {
		t.Fatal("a second timer would never start")
	}
}

func TestAKeyAfterAPauseIsDrawnAtOnce(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	limiter := LimitFrames(app.GittiAppModel).(*frameLimiter)
	limiter.View()
	limiter.drawnAt = time.Now().Add(-time.Second)
	if screen, _ := limitedScreen(limiter, tea.KeyPressMsg{Code: tea.KeyDown}); screen != app.screen() {
		t.Fatalf("the key is not on the screen\n%s", screen)
	}
}

func TestPopUpsAndNewSizesAreDrawnAtOnce(t *testing.T) {
	app := newTestApp(t)
	limiter := LimitFrames(app.GittiAppModel).(*frameLimiter)
	limiter.View()
	previous := app.screen()
	for _, step := range []struct {
		name string
		msg  tea.Msg
	}{
		{"popup opens", tea.KeyPressMsg{Code: '?', Text: "?"}},
		{"new size", tea.WindowSizeMsg{Width: 90, Height: 30}},
		{"popup closes", tea.KeyPressMsg{Code: tea.KeyEscape}},
	} {
		limiter.drawnAt = time.Now().Add(time.Hour)
		screen, _ := limitedScreen(limiter, step.msg)
		if screen != app.screen() || screen == previous {
			t.Errorf("%s: the screen is old\n%s", step.name, screen)
		}
		previous = screen
	}
}
