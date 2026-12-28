package motion

import (
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// effect is the animation of a git action. It draws what the screen shows after the part t (0 to 1)
// of the duration.
type effect struct {
	duration time.Duration
	draw     func(s *scene, t float64)
}

var effects = map[string]effect{
	settings.AnimationCommit:       {1400 * time.Millisecond, drawCommit},
	settings.AnimationPush:         {1600 * time.Millisecond, drawRocket},
	settings.AnimationForcePush:    {1700 * time.Millisecond, drawMeteor},
	settings.AnimationPull:         {1500 * time.Millisecond, drawRain},
	settings.AnimationMerge:        {1600 * time.Millisecond, drawBraid},
	settings.AnimationRebase:       {1200 * time.Millisecond, drawWave},
	settings.AnimationReset:        {1100 * time.Millisecond, drawRewind},
	settings.AnimationSwitchBranch: {1300 * time.Millisecond, drawWarp},
	settings.AnimationCreate:       {2000 * time.Millisecond, drawTree},
	settings.AnimationStash:        {1300 * time.Millisecond, drawVortexIn},
	settings.AnimationStashPop:     {1300 * time.Millisecond, drawVortexOut},
	settings.AnimationDelete:       {1200 * time.Millisecond, drawExplosion},
}

// ------------------------------------
//
//	Play the animation of a git action that succeeded, unless another popup is open now. It replaces
//	an animation that still runs.
//
// ------------------------------------
func Play(m *types.GittiModel, played types.Effect) {
	if _, ok := effects[played.Animation]; !ok || !isAnimationOn(played.Animation) {
		return
	}
	if m.PopUp == nil {
		played.PopUp = nil
	}
	if m.PopUp != played.PopUp {
		return
	}
	if played.Component == "" {
		played.Component = m.CurrentSelectedComponent
	}
	played.Start = time.Now()
	m.Motion.Effect = played
}

// ------------------------------------
//
//	Draw the running animation over the screen, inside of the borders of the given place. What is
//	below shines through, and the animation comes and goes softly.
//
// ------------------------------------
func DrawEffect(m *types.GittiModel, screen string, place types.Place) string {
	played := m.Motion.Effect
	playing, ok := effects[played.Animation]
	columns, rows := place.Width-2, place.Height-2
	if !ok || m.PopUp != played.PopUp || columns <= 0 || rows <= 0 {
		return screen
	}
	t := float64(time.Since(played.Start)) / float64(playing.duration)
	if t <= 0 || t >= 1 {
		return screen
	}
	origin := played.Origin
	if origin == (types.Point{}) || !place.Contains(origin.X, origin.Y) {
		origin = place.Center()
	}
	scene := newScene(columns, rows)
	scene.x, scene.y = float64(origin.X-place.X)-0.5, float64(2*(origin.Y-place.Y)-1)
	scene.seed = uint64(played.Start.UnixNano())
	scene.strength = strengthAt(t)
	playing.draw(scene, t)

	lines := strings.Split(screen, "\n")
	if len(lines) < place.Y+1+rows {
		return screen
	}
	covered := lines[place.Y+1 : place.Y+1+rows]
	canvas := lipgloss.NewCanvas(m.Width, rows).Compose(lipgloss.NewLayer(strings.Join(covered, "\n")))
	scene.showOn(canvas, place.X+1, m)
	copy(covered, strings.Split(canvas.Render(), "\n"))
	return strings.Join(lines, "\n")
}

// strengthAt lets an animation come and go softly.
func strengthAt(t float64) float64 { return smooth(t/0.07) * (1 - smooth(progress(t, 0.8, 1))) }

func effectTimeLeft(m *types.GittiModel) time.Duration {
	return effects[m.Motion.Effect.Animation].duration - time.Since(m.Motion.Effect.Start)
}

func isAnimationOn(name string) bool {
	return isOn() && (settings.GITTICONFIGSETTINGS == nil || !slices.Contains(settings.GITTICONFIGSETTINGS.AnimationsOff, name))
}
