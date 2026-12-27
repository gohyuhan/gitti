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
}
