// Package motion answers an action on the screen: a message in the hint line, a glow that moves over
// what was staged or copied, and an animation for a git action. Nothing moves, and no timer runs,
// when nothing happened.
package motion

import (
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
	glowDuration   = 700 * time.Millisecond
	appearDuration = 120 * time.Millisecond
	frameDuration  = time.Second / 60

	// a change of a file after this time is not the result of the user's action
	stageDuration = 2 * time.Second
)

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
	c := rgbOf(style.ColorGreenSoft, usualForeground)
	if m.Motion.IsWarning {
		c = rgbOf(style.ColorYellowWarm, usualForeground)
	}
	if isOn() {
		seen := smooth(float64(age)/float64(appearDuration)) * smooth(float64(noticeDuration-age)/float64(fadeDuration))
		c = background(m).mix(c, seen)
	}
	return style.NewStyle.Foreground(c.color()).Render(ansi.Truncate(mark+m.Motion.Notice, width, "…"))
}

func isOn() bool {
	return settings.GITTICONFIGSETTINGS == nil || settings.GITTICONFIGSETTINGS.Animation
}

// ------------------------------------
//
//	Draw the glow over the columns of a copied text, from start to before end
//
// ------------------------------------
func GlowCopied(m *types.GittiModel, line string, start int, end int) string {
	age := time.Duration(0)
	if isAnimationOn(settings.AnimationCopy) {
		age = time.Since(m.Motion.CopiedTime)
	}
	return glowOver(m, line, start, end, age, 1, true)
}

// ------------------------------------
//
//	Draw the glow over a line of the files panel if its file was just staged or unstaged. The glow
//	of an unstaged file is red, and it leaves in the other direction.
//
// ------------------------------------
func GlowFile(m *types.GittiModel, path string, line string, width int) string {
	isStaged, isGlowing := m.Motion.GlowingFiles[path]
	if !isGlowing {
		return line
	}
	age := time.Since(m.Motion.GlowTime)
	return glowOver(m, line, 0, width, age, smooth(float64(age)/float64(appearDuration)), isStaged)
}

// glowOver draws a glow that leaves with a soft edge: a green one to the right, or a red one to the left.
func glowOver(m *types.GittiModel, line string, start int, end int, age time.Duration, strength float64, isGreen bool) string {
	const soft = 14.0
	if start >= end || age >= glowDuration {
		return line
	}
	t := float64(age) / float64(glowDuration)
	edge := (float64(end-start) + soft) * lerp(t, t*t, 0.6)
	glow := rgbOf(style.ColorError, usualForeground)
	if isGreen {
		glow = rgbOf(style.ColorGreenSoft, usualForeground)
	}
	canvas := lipgloss.NewCanvas(max(end, ansi.StringWidth(line)), 1).Compose(lipgloss.NewLayer(line))
	for column := start; column < end; column++ {
		below := canvas.CellAt(column, 0)
		if below == nil || below.Width == 0 {
			continue
		}
		way := column - start
		if !isGreen {
			way = end - 1 - column
		}
		seen := strength * smooth((float64(way)+soft-edge)/soft)
		if seen <= barelySeen {
			continue
		}
		cell := *below
		cell.Style.Fg = rgbOf(cell.Style.Fg, foreground(m)).mix(glowText, seen).color()
		cell.Style.Bg = rgbOf(cell.Style.Bg, background(m)).mix(glow, seen).color()
		canvas.SetCell(column, 0, &cell)
	}
	return canvas.Render()
}

var glowText = hex("#1A1B26")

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
		case noticeDuration-left < appearDuration:
			waitFor(frameDuration)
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
		if effectTimeLeft(m) <= 0 || m.PopUp != motion.Effect.PopUp {
			motion.Effect = types.Effect{}
		} else {
			waitFor(frameDuration)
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
