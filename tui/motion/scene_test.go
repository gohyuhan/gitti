package motion

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/tui/types"
)

var sceneSizes = [][2]int{{1, 1}, {35, 2}, {35, 9}, {101, 13}, {170, 50}}

func sceneAt(name string, size [2]int, t float64) *scene {
	s := newScene(size[0], size[1])
	s.x, s.y, s.seed, s.strength = s.width/2, s.height/2, 7, strengthAt(t)
	effects[name].draw(s, t)
	return s
}

// strongest returns the strength of the brightest pixel or character.
func (picture *scene) strongest() float64 {
	strongest := 0.0
	for _, lights := range [][]light{picture.pixels, picture.glyphLights} {
		for _, l := range lights {
			strongest = max(strongest, l.strength*picture.strength)
		}
	}
	return strongest
}

func TestEffectsComeAndGoSoftly(t *testing.T) {
	for name, effect := range effects {
		frame := float64(frameDuration) / float64(effect.duration)
		for _, size := range sceneSizes {
			for _, at := range []float64{0.1 * frame, 1 - 0.5*frame} {
				if strength := sceneAt(name, size, at).strongest(); strength > 0.05 {
					t.Errorf("%s in %v at %.3f: a pixel has the strength %.2f", name, size, at, strength)
				}
			}
		}
	}
}

func TestEffectsDoNotJumpBetweenFrames(t *testing.T) {
	black := rgb{}
	for name, effect := range effects {
		size, frame := [2]int{101, 13}, float64(frameDuration)/float64(effect.duration)
		before, most, bright := sceneAt(name, size, 0), 0.0, 0.0
		when := 0.0
		for at := frame; at < 1+frame; at += frame {
			now, changed, sum := sceneAt(name, size, min(at, 1)), 0.0, 0.0
			for i := range now.pixels {
				a, b := black.mix(before.pixels[i].rgb, before.strength*before.pixels[i].strength), black.mix(now.pixels[i].rgb, now.strength*now.pixels[i].strength)
				changed += a.distance(b)
				sum += b.r + b.g + b.b
			}
			pixels := 3 * 255 * float64(len(now.pixels))
			if changed/pixels > most {
				most, when = changed/pixels, at
			}
			bright = max(bright, sum/pixels)
			before = now
		}
		t.Logf("%-10s changes at most %.3f of the light in a frame at %.2f, is at most %.3f bright", name, most, when, bright)
		if most > 0.09 {
			t.Errorf("%s: %.3f of the light changes in one frame", name, most)
		}
	}
}

func TestEffectsStayInRange(t *testing.T) {
	for name := range effects {
		for _, size := range sceneSizes {
			for at := 0.0; at <= 1; at += 0.02 {
				for i, l := range sceneAt(name, size, at).pixels {
					for _, value := range []float64{l.r / 255, l.g / 255, l.b / 255, l.strength} {
						if math.IsNaN(value) || value < 0 || value > 1.0001 {
							t.Fatalf("%s in %v at %.2f: pixel %d is %+v", name, size, at, i, l)
						}
					}
				}
			}
		}
	}
}

func TestTextShinesThrough(t *testing.T) {
	m := &types.GittiModel{Width: 12, Height: 4}
	m.Motion.Background, m.Motion.Foreground = lipgloss.Color("#000000"), lipgloss.Color("#FFFFFF")
	screen := "╭──────────╮\n│hello 語語│\n│          │\n╰──────────╯"
	m.Motion.Effect = types.Effect{Animation: "rebase"}
	for age := time.Duration(0); age < effects["rebase"].duration; age += 40 * time.Millisecond {
		m.Motion.Effect.Start = time.Now().Add(-age)
		canvas := lipgloss.NewCanvas(12, 4).Compose(lipgloss.NewLayer(DrawEffect(m, screen, types.Place{Width: 12, Height: 4})))
		text := strings.Builder{}
		for x := 1; x < 11; x++ {
			text.WriteString(canvas.CellAt(x, 1).Content)
		}
		if got := text.String(); got != "hello 語語" && got != "hello▀語語" && got != "hello▄語語" {
			t.Fatalf("after %v the text is %q", age, got)
		}
	}
}

func TestColorsAreDeeperOnABrightBackground(t *testing.T) {
	m := &types.GittiModel{Width: 1, Height: 1}
	show := func(background string) rgb {
		m.Motion.Background = lipgloss.Color(background)
		canvas, s := lipgloss.NewCanvas(1, 1), newScene(1, 1)
		s.disc(0.5, 1, 9, ice[2], 1)
		s.showOn(canvas, 0, m)
		return rgbOf(canvas.CellAt(0, 0).Style.Bg, rgb{})
	}
	if got := show("#1e1e2e"); got.distance(ice[2]) > 2 {
		t.Errorf("on a dark background: %v, want %v", got, ice[2])
	}
	if got := show("#eff1f5"); got.r >= ice[2].r || got.g >= ice[2].g {
		t.Errorf("on a bright background: %v is not deeper than %v", got, ice[2])
	}
}

func TestEffectsUseFewColors(t *testing.T) {
	m := &types.GittiModel{Width: 101, Height: 15}
	screen := strings.TrimSuffix(strings.Repeat(strings.Repeat(" ", 101)+"\n", 15), "\n")
	for name, effect := range effects {
		drawn, frames := map[string]bool{}, 0
		for age := frameDuration; age < effect.duration; age += frameDuration {
			frames++
			m.Motion.Effect = types.Effect{Animation: name, Start: time.Now().Add(-age)}
			canvas := lipgloss.NewCanvas(101, 15).Compose(lipgloss.NewLayer(DrawEffect(m, screen, types.Place{Width: 101, Height: 15})))
			for i := range 101 * 15 {
				if cell := canvas.CellAt(i%101, i/101); !isBlank(cell.Content) {
					drawn[fmt.Sprint(cell.Content, cell.Style.Fg, cell.Style.Bg)] = true
				}
			}
		}
		t.Logf("%-10s %5d different characters in %d frames", name, len(drawn), frames)
		if len(drawn) > 8000 {
			t.Errorf("%s draws %d different characters", name, len(drawn))
		}
	}
}
