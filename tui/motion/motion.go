// Package motion answers an action on the screen: a message in the hint line, and a glow that
// moves over what was staged or copied, and an animation for a git action. Nothing moves, and no timer runs, when nothing happened.
package motion

import (
	"image/color"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
)

const (
	noticeDuration = 3 * time.Second
	fadeDuration   = 480 * time.Millisecond // the last part of noticeDuration
	glowDuration   = 480 * time.Millisecond
	frameDuration  = 40 * time.Millisecond

	// a change of a file after this time is not the result of the user's action
	stageDuration = 2 * time.Second
)

var fadeColors = map[bool][]lipgloss.Style{
	false: fade(style.ColorGreenSoft),
	true:  fade(style.ColorYellowWarm),
}

// ------------------------------------
//
//	Show a message in the hint line for a short time
//
// ------------------------------------
func Notify(m *types.GittiModel, text string, isWarning bool) {
	m.Motion.Notice, _, _ = strings.Cut(text, "\n")
	m.Motion.IsWarning = isWarning
	m.Motion.NoticeTime = time.Now()
}

// ------------------------------------
//
//	Return the message for the hint line in at most width cells, or ""
//
// ------------------------------------
func Notice(m *types.GittiModel, width int) string {
	age := time.Since(m.Motion.NoticeTime)
	if m.Motion.Notice == "" || age >= noticeDuration || width < 4 {
		return ""
	}
	mark := "✔ "
	if m.Motion.IsWarning {
		mark = "! "
	}
	colors := fadeColors[m.Motion.IsWarning]
	step := 0
	if fading := age - (noticeDuration - fadeDuration); fading > 0 && isOn() {
		step = min(int(fading*time.Duration(len(colors))/fadeDuration), len(colors)-1)
	}
	return colors[step].Render(ansi.Truncate(mark+m.Motion.Notice, width, "…"))
}

func fade(from color.Color) []lipgloss.Style {
	var steps []lipgloss.Style
	for _, step := range lipgloss.Blend1D(int(fadeDuration/frameDuration), from, style.ColorBlueGrayMuted) {
		steps = append(steps, style.NewStyle.Foreground(step))
	}
	return steps
}

func isOn() bool {
	return settings.GITTICONFIGSETTINGS == nil || settings.GITTICONFIGSETTINGS.Animation
}

// ------------------------------------
//
//	Return the column where the glow over a copied text of the given width starts. The glow leaves
//	the text from the left to the right.
//
// ------------------------------------
func CopiedGlowStart(m *types.GittiModel, width int) int {
	if m.Motion.CopiedTime.IsZero() || !isAnimationOn(settings.AnimationCopy) {
		return 0
	}
	return glowStart(m.Motion.CopiedTime, width)
}

func glowStart(since time.Time, width int) int {
	return max(0, min(width, int(time.Since(since)*time.Duration(width)/glowDuration)))
}

// ------------------------------------
//
//	Remember the files of the panel before the user's action stages or unstages something
//
// ------------------------------------
func StageStarted(m *types.GittiModel) {
	if isAnimationOn(settings.AnimationStage) {
		m.Motion.StagedTime = time.Now()
		m.Motion.FilesBefore = m.CurrentRepoModifiedFilesInfoList.Items()
	}
}

func IsStagingRecent(m *types.GittiModel) bool {
	return m.Motion.FilesBefore != nil && time.Since(m.Motion.StagedTime) < stageDuration
}

func GlowFiles(m *types.GittiModel, paths map[string]bool) {
	m.Motion.GlowingFiles, m.Motion.GlowTime, m.Motion.FilesBefore = paths, time.Now(), nil
}

// ------------------------------------
//
//	Return the column where the glow over a file starts in a panel of the given width, or false for
//	a file that does not glow
//
// ------------------------------------
func FileGlowStart(m *types.GittiModel, path string, width int) (start int, isGlowing bool) {
	if !m.Motion.GlowingFiles[path] {
		return 0, false
	}
	start = glowStart(m.Motion.GlowTime, width)
	return start, start < width
}

// ------------------------------------
//
//	Remove what was shown long enough, and return the timer for the next frame. A timer that is
//	already on its way is not started again.
//
// ------------------------------------
func Next(m *types.GittiModel) tea.Cmd {
	motion, now := &m.Motion, time.Now()
	wait := time.Duration(-1)
	waitFor := func(duration time.Duration) {
		if wait < 0 || duration < wait {
			wait = duration
		}
	}

	if motion.Notice != "" {
		switch left := noticeDuration - now.Sub(motion.NoticeTime); {
		case left <= 0:
			motion.Notice = ""
		case !isOn():
			waitFor(left)
		default:
			waitFor(max(frameDuration, left-fadeDuration))
		}
	}
	if !motion.CopiedTime.IsZero() {
		switch left := glowDuration - now.Sub(motion.CopiedTime); {
		case left <= 0 || m.Selection.State != types.SelectionCopied:
			motion.CopiedTime = time.Time{}
			if m.Selection.State == types.SelectionCopied {
				m.Selection = types.Selection{}
			}
		case !isAnimationOn(settings.AnimationCopy):
			waitFor(left)
		default:
			waitFor(frameDuration)
		}
	}
	if motion.GlowingFiles != nil {
		if now.Sub(motion.GlowTime) >= glowDuration {
			motion.GlowingFiles = nil
		} else {
			waitFor(frameDuration)
		}
	}
	if motion.Effect.Animation != "" {
		if effectTimeLeft(m) <= 0 {
			motion.Effect = types.Effect{}
		} else {
			waitFor(effectFrameDuration)
		}
	}

	if wait < 0 {
		return nil
	}
	next := now.Add(wait)
	if motion.NextTick.After(now) && !motion.NextTick.After(next) {
		return nil
	}
	motion.NextTick = next
	return tea.Tick(wait, func(time.Time) tea.Msg { return types.MotionTickMsg{} })
}
