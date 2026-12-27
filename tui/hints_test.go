package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
)

func hintLine(app *testApp) string {
	lines := strings.Split(app.screen(), "\n")
	return lines[len(lines)-1]
}

func TestTheHintLineFitsAndEndsWithTheLastHint(t *testing.T) {
	for _, language := range []string{"EN", "JA", "ZH-HANS", "ZH-HANT"} {
		app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
		i18n.InitGittiLanguageMapping(language)
		help := i18n.LANGUAGEMAPPING.KeyBindingForGitStatusComponent
		for _, width := range []int{200, 120, 100, constant.MinWidth} {
			app.send(tea.WindowSizeMsg{Width: width, Height: 45})
			for _, panel := range constant.ComponentPanelNavigationList[1:] {
				app.selectPanel(panel)
				line := hintLine(app)
				if !strings.Contains(line, help[len(help)-1]) {
					t.Errorf("%s, %s at %d columns does not lead to all keys: %q", language, panel, width, line)
				}
				if got := ansi.StringWidth(line); got > width {
					t.Errorf("%s, %s at %d columns is %d cells wide: %q", language, panel, width, got, line)
				}
			}
		}
	}
}

func TestTheHintLineShowsTheMostUsefulKeysAt80Columns(t *testing.T) {
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	for panel, keys := range map[string][]string{
		constant.ModifiedFilesComponentPanel:     {"[space] stage", "[c] commit"},
		constant.CommitLogOrRefLogComponentPanel: {"[enter]", "[i] interactive rebase"},
	} {
		app.selectPanel(panel)
		for _, key := range keys {
			if line := hintLine(app); !strings.Contains(line, key) {
				t.Errorf("%s: %q does not show %s", panel, line, key)
			}
		}
	}
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("s")
	if line := hintLine(app); !strings.Contains(line, "[esc]") {
		t.Errorf("the popup hint %q does not show the way out", line)
	}
	app.press("esc", "c")
	if line := hintLine(app); !strings.HasPrefix(strings.TrimSpace(line), "[ctrl+e] commit changes") || !strings.Contains(line, "[esc]") {
		t.Errorf("the commit popup shows %q, want the key that commits first and the way out", line)
	}
	app.press("esc")
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	app.press("n")
	if line := hintLine(app); !strings.Contains(line, "[enter]") || !strings.Contains(line, "[esc]") {
		t.Errorf("the new-branch options show %q, want enter and esc", line)
	}
}

func TestThePausedOperationKeysAreShownFirst(t *testing.T) {
	for _, test := range []struct {
		command []string
		want    string
	}{
		{[]string{"merge", "main"}, "[C] continue | [ctrl+a] abort | [r] resolve conflict | "},
		{[]string{"rebase", "main"}, "[C] continue | [ctrl+a] abort | [ctrl+k] skip | "},
		{[]string{"cherry-pick", "main"}, "[C] continue | [ctrl+a] abort | [ctrl+k] skip | "},
	} {
		app := newTestApp(t, setupPaused(test.command...))
		app.selectPanel(constant.ModifiedFilesComponentPanel)
		if line := strings.TrimSpace(hintLine(app)); !strings.HasPrefix(line, test.want) {
			t.Errorf("git %v: the hint line is %q, want it to start with %q", test.command, line, test.want)
		}
		app.git(test.command[0], "--abort")
		app.refresh()
		if line := hintLine(app); strings.Contains(line, "abort") {
			t.Errorf("git %v: the hint line after the end is %q", test.command, line)
		}
	}
}
