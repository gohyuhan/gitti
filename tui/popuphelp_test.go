package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/i18n"
	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"
)

// Every text of the help can be read without scrolling sideways, at any window width.
func TestTheHelpIsWrapped(t *testing.T) {
	for _, language := range i18n.SUPPORTED_LANGUAGE_CODE {
		app := newTestApp(t)
		i18n.InitGittiLanguageMapping(language)
		app.press("?")
		for _, width := range []int{60, 80, 120, 200} {
			app.resize(width, 40)
			app.screen()
			text := &app.model.PopUp.(*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel).GlobalKeyBindingViewport
			content := ansi.Strip(text.GetContent())
			for line := range strings.SplitSeq(content, "\n") {
				if ansi.StringWidth(line) > text.Width() {
					t.Fatalf("%s at %d columns: the line %q is wider than %d", language, width, line, text.Width())
				}
			}
			squeeze := strings.NewReplacer(" ", "", "\n", "")
			for _, section := range app.model.PopUp.(*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel).Sections {
				for _, row := range section.Rows {
					if !strings.Contains(squeeze.Replace(content), squeeze.Replace(row.Key+row.Text)) {
						t.Fatalf("%s at %d columns: %q is missing", language, width, row.Text)
					}
				}
			}
		}
	}
	i18n.InitGittiLanguageMapping("EN")
}

func TestASearchInTheHelpFollowsTheWidth(t *testing.T) {
	app := newTestApp(t)
	app.resize(160, 40)
	app.press("?", "/")
	app.typeText("ctrl+k")
	app.press("enter")
	for _, width := range []int{70, 160} {
		app.resize(width, 40)
		if !strings.Contains(app.screen(), "ctrl+k") {
			t.Fatalf("the match is not visible at %d columns:\n%s", width, app.screen())
		}
	}
}
