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

func (limiter *frameLimiter) Init() tea.Cmd {
	return limiter.app.Init()
}

func (limiter *frameLimiter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(drawScreenMsg); ok {
		limiter.isTimed = false
		limiter.isDue = true
		return limiter, nil
	}

	_, cmd := limiter.app.Update(msg)
	m := limiter.app.model
	// drawing a popup also measures it, and the next key can depend on its size
	isNewShape := m.PopUp != limiter.popUp || m.Width != limiter.width || m.Height != limiter.height
	wait := timeBetweenScreens - time.Since(limiter.drawnAt)
	if isNewShape || wait <= 0 {
		limiter.isDue = true
	} else if !limiter.isTimed {
		limiter.isTimed = true
		cmd = tea.Batch(cmd, tea.Tick(wait, func(time.Time) tea.Msg { return drawScreenMsg{} }))
	}
	return limiter, cmd
}

func (limiter *frameLimiter) View() tea.View {
	if limiter.isDue {
		limiter.isDue = false
		limiter.view = limiter.app.View()
		limiter.drawnAt = time.Now()
		m := limiter.app.model
		limiter.popUp, limiter.width, limiter.height = m.PopUp, m.Width, m.Height
	}
	return limiter.view
}
