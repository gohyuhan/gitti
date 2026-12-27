package types

import (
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
	// of the panel at that time. GlowingFiles are the paths that changed since then.
	StagedTime   time.Time
	FilesBefore  []list.Item
	GlowingFiles map[string]bool
	GlowTime     time.Time

	Effect Effect

	NextTick time.Time
}

// Effect is the animation that is played for a git action
type Effect struct {
	Animation string // a name from settings
	Origin    Point
	Start     time.Time
}

// MotionTickMsg draws the next frame
type MotionTickMsg struct{}
