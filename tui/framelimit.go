package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/tui/types"
)

// the terminal shows at most 60 screens per second
const timeBetweenScreens = time.Second / 60

type drawScreenMsg struct{}

// frameLimiter draws the screen of the app at most once per timeBetweenScreens. Every message
// reaches the app at once, and the screen after the last one is always drawn.
type frameLimiter struct {
	app *GittiAppModel

	view    tea.View
	drawnAt time.Time
	isDue   bool // the next View draws
	isTimed bool // a drawScreenMsg is on its way

	// what the last screen was drawn for
	popUp         types.PopUp
	width, height int
}

// ------------------------------------
//
//	Return the app as a model that skips the screens that the terminal has no time to show
//
// ------------------------------------
func LimitFrames(app *GittiAppModel) tea.Model {
	return &frameLimiter{app: app, isDue: true}
}

func (f *frameLimiter) Init() tea.Cmd {
	return f.app.Init()
}

func (f *frameLimiter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(drawScreenMsg); ok {
		f.isTimed = false
		f.isDue = true
		return f, nil
	}

	_, cmd := f.app.Update(msg)
	m := f.app.model
	// drawing a popup also measures it, and the next key can depend on its size
	isNewShape := m.PopUp != f.popUp || m.Width != f.width || m.Height != f.height
	wait := timeBetweenScreens - time.Since(f.drawnAt)
	if isNewShape || wait <= 0 {
		f.isDue = true
	} else if !f.isTimed {
		f.isTimed = true
		cmd = tea.Batch(cmd, tea.Tick(wait, func(time.Time) tea.Msg { return drawScreenMsg{} }))
	}
	return f, cmd
}

func (f *frameLimiter) View() tea.View {
	if f.isDue {
		f.isDue = false
		f.view = f.app.View()
		f.drawnAt = time.Now()
		m := f.app.model
		f.popUp, f.width, f.height = m.PopUp, m.Width, m.Height
	}
	return f.view
}
