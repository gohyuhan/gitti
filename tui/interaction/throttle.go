package interaction

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const minTimeBetweenMouseMessages = 16 * time.Millisecond // about 60 per second

// ------------------------------------
//
//	Return a filter for the messages of the app that drops wheel and motion messages which come
//	faster than the screen is drawn. A click or a release always gets through.
//
// ------------------------------------
func MouseThrottle() func(tea.Model, tea.Msg) tea.Msg {
	var last time.Time
	return func(_ tea.Model, msg tea.Msg) tea.Msg {
		switch msg.(type) {
		case tea.MouseWheelMsg, tea.MouseMotionMsg:
			if time.Since(last) < minTimeBetweenMouseMessages {
				return nil
			}
			last = time.Now()
		}
		return msg
	}
}
