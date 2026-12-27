package types

import (
	"image/color"
	"time"

	"charm.land/bubbles/v2/list"
)

// Motion is what the screen shows for a short time as the answer to an action
type Motion struct {
	Notice     string // in the hint line
	IsWarning  bool
	NoticeTime time.Time

	CopiedTime time.Time // when the marked text was copied

	// StagedTime is when the user last staged or unstaged something, and FilesBefore are the files
	// of the panel at that time. GlowingFiles are the paths that changed since then: true for a file
	// that was staged, false for one that was unstaged.
	StagedTime   time.Time
	FilesBefore  []list.Item
	GlowingFiles map[string]bool
	GlowTime     time.Time

	Effect Effect

	// the colors of the terminal, or nil when it does not tell them
	Background, Foreground color.Color

	NextTick time.Time
}

// Effect is the animation that is played for a git action, inside of its popup or else of a panel
type Effect struct {
	Animation string // a name from settings
	PopUp     PopUp  // the popup that shows the result, or nil
	Component string // the panel of the action, or "" for the selected one
	Origin    Point  // on the screen, or the zero Point for the middle
	Start     time.Time
}

// MotionTickMsg draws the next frame
type MotionTickMsg struct{}
