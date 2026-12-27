package motion

import (
	"image/color"
	"math"
	"slices"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

const effectFrameDuration = time.Second / 30

// effect is the animation of a git action. It draws what the screen shows after the part t (0 to 1)
// of the duration.
type effect struct {
	duration time.Duration
	draw     func(s *scene, t float64)
}

var effects = map[string]effect{
	settings.AnimationCommit:       {1100 * time.Millisecond, drawCommit},
	settings.AnimationPush:         {1500 * time.Millisecond, drawRocket},
	settings.AnimationForcePush:    {1400 * time.Millisecond, drawMeteor},
	settings.AnimationPull:         {1300 * time.Millisecond, drawRain},
	settings.AnimationMerge:        {1400 * time.Millisecond, drawBraid},
	settings.AnimationRebase:       {1100 * time.Millisecond, drawWave},
	settings.AnimationReset:        {1000 * time.Millisecond, drawRewind},
	settings.AnimationSwitchBranch: {900 * time.Millisecond, drawWarp},
	settings.AnimationCreate:       {1600 * time.Millisecond, drawTree},
	settings.AnimationStash:        {1100 * time.Millisecond, drawVortexIn},
	settings.AnimationStashPop:     {1100 * time.Millisecond, drawVortexOut},
	settings.AnimationDelete:       {1000 * time.Millisecond, drawExplosion},
}

// ------------------------------------
//
//	Play the animation of a git action that succeeded. It starts at the open popup, else at the
//	origin, else in the middle of the screen. It replaces an animation that still runs.
//
// ------------------------------------
func Play(m *types.GittiModel, played types.Effect) {
	if _, ok := effects[played.Animation]; !ok || !isAnimationOn(played.Animation) {
		return
	}
	switch {
	case m.PopUp != nil:
		played.Origin = m.PopUpPlace.Center()
	case played.Origin == (types.Point{}):
		played.Origin = types.Place{Width: m.Width, Height: m.Height}.Center()
	}
	played.Start = time.Now()
	m.Motion.Effect = played
}

// ------------------------------------
//
//	Draw the running animation over the screen. Only its own cells hide what is below them, and the
//	hint line stays free.
//
// ------------------------------------
func DrawEffect(m *types.GittiModel, screen string) string {
	playing, ok := effects[m.Motion.Effect.Animation]
	if !ok {
		return screen
	}
	t := float64(time.Since(m.Motion.Effect.Start)) / float64(playing.duration)
	if t >= 1 {
		return screen
	}
	canvas := lipgloss.NewCanvas(m.Width, m.Height).Compose(lipgloss.NewLayer(screen))
	origin := m.Motion.Effect.Origin
	playing.draw(&scene{
		canvas: canvas,
		width:  float64(m.Width), height: float64(m.Height - 1),
		x: float64(origin.X), y: float64(origin.Y),
		seed: uint64(m.Motion.Effect.Start.UnixNano()),
	}, max(0, t))
	return canvas.Render()
}

func effectTimeLeft(m *types.GittiModel) time.Duration {
	return effects[m.Motion.Effect.Animation].duration - time.Since(m.Motion.Effect.Start)
}

func isAnimationOn(name string) bool {
	return isOn() && (settings.GITTICONFIGSETTINGS == nil || !slices.Contains(settings.GITTICONFIGSETTINGS.AnimationsOff, name))
}

// scene is one frame of an animation. A row is as high as two columns are wide, so a distance is
// counted in rows and a circle is round.
type scene struct {
	canvas        *lipgloss.Canvas
	width, height float64
	x, y          float64 // the origin
	seed          uint64
}

// ------------------------------------
//
//	Draw one character, unless it is outside of the screen
//
// ------------------------------------
func (s *scene) put(x float64, y float64, glyph string, color color.Color) {
	column, row := int(math.Round(x)), int(math.Round(y))
	if column < 0 || row < 0 || column >= int(s.width) || row >= int(s.height) {
		return
	}
	below := s.canvas.CellAt(column, row)
	if below == nil {
		return
	}
	cell := *below // keeps the background
	cell.Content, cell.Width = glyph, 1
	cell.Style.Fg, cell.Style.Attrs, cell.Style.Underline = color, 0, 0
	s.canvas.SetCell(column, row, &cell)
}

// putAround draws a character at an angle and a distance from the origin.
func (s *scene) putAround(angle float64, distance float64, glyph string, color color.Color) {
	s.put(s.x+2*distance*math.Cos(angle), s.y+distance*math.Sin(angle), glyph, color)
}

// ------------------------------------
//
//	Return the distance in rows that an animation around the origin should reach
//
// ------------------------------------
func (s *scene) reach() float64 {
	return max(4, min(s.height*0.55, s.width*0.25, 20))
}

// ------------------------------------
//
//	Return a number from 0 to 1 that looks random, and is the same in every frame for the same keys
//
// ------------------------------------
func (s *scene) random(keys ...int) float64 {
	hash := s.seed
	for _, key := range keys {
		hash += uint64(int64(key)) + 0x9e3779b97f4a7c15
		hash = (hash ^ (hash >> 30)) * 0xbf58476d1ce4e5b9
		hash = (hash ^ (hash >> 27)) * 0x94d049bb133111eb
		hash ^= hash >> 31
	}
	return float64(hash>>11) / (1 << 53)
}

// ------------------------------------
//
//	Return the part of the way from start to end that t has gone, from 0 to 1
//
// ------------------------------------
func progress(t float64, start float64, end float64) float64 {
	return max(0, min(1, (t-start)/(end-start)))
}

func easeOut(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

func easeIn(t float64) float64 { return t * t * t }

// palette is a row of colors from the brightest one to the last one before a spark is gone.
type palette []color.Color

func newPalette(colors ...string) palette {
	var stops []color.Color
	for _, hex := range colors {
		stops = append(stops, lipgloss.Color(hex))
	}
	return lipgloss.Blend1D(24, stops...)
}

func (p palette) at(t float64) color.Color {
	return p[max(0, min(len(p)-1, int(t*float64(len(p)))))]
}

// glyphAt returns the character of a spark that fades from the first to the last glyph.
func glyphAt(glyphs []string, t float64) string {
	return glyphs[max(0, min(len(glyphs)-1, int(t*float64(len(glyphs)))))]
}
