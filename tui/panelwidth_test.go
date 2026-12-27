package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

func TestTheWidthOfTheLeftPanelsIsKept(t *testing.T) {
	app := newTestApp(t)
	saved := func() float64 {
		t.Helper()
		settings.GITTICONFIGSETTINGS = nil
		if err := settings.InitOrReadConfig(); err != nil {
			t.Fatal(err)
		}
		return settings.GITTICONFIGSETTINGS.LeftPanelWidthRatio
	}
	if got := saved(); got != 0.3 {
		t.Fatalf("the width starts at %v", got)
	}
	var messages []tea.Msg
	for range 3 {
		_, cmd := app.Update(tea.KeyPressMsg{Code: '+', Text: "+"})
		messages = append(messages, cmd())
	}
	app.send(messages[0])
	if got := saved(); got != 0.3 {
		t.Errorf("a width that changed again is saved as %v", got)
	}
	app.send(messages[2])
	if got := saved(); got != 0.33 || app.model.WindowLeftPanelRatio != got {
		t.Errorf("the saved width is %v, the shown one %v", got, app.model.WindowLeftPanelRatio)
	}
	if settings.GITTICONFIGSETTINGS.LanguageCode != "EN" {
		t.Errorf("saving the width changed the language to %q", settings.GITTICONFIGSETTINGS.LanguageCode)
	}

	app.send(types.SaveLeftPanelRatioMsg{Ratio: 0.5})
	if got := saved(); got != 0.33 {
		t.Errorf("a width that is not shown is saved as %v", got)
	}
}
