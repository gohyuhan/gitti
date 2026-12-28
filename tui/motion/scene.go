package motion

import (
	"image/color"
	"math"
	"strconv"

	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/tui/types"
)

// barelySeen is the strength below which a pixel is not drawn
const barelySeen = 1.0 / 128

// the colors of a terminal that does not tell its own
var (
	usualBackground = hex("#16161E")
	usualForeground = hex("#C8D0E8")
)

type rgb struct{ r, g, b float64 }

func hex(code string) rgb {
	number, _ := strconv.ParseUint(code[1:], 16, 32)
	return rgb{float64(number >> 16), float64(number >> 8 & 0xff), float64(number & 0xff)}
}

func rgbOf(c color.Color, otherwise rgb) rgb {
	if c == nil {
		return otherwise
	}
	r, g, b, _ := c.RGBA()
	return rgb{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
}

// Terminals that are built on xterm.js, such as the one of VS Code, draw wrong characters after too
// many combinations of a character and its colors. So a cell whose halves are alike is a space, which
// can have any color, and the colors of a character are rounded: at an edge nobody sees that.
const (
	alike    = 45 // the distance between two colors
	edgeStep = 16
	textStep = 6
)

func (base rgb) color() color.Color {
	return color.RGBA{uint8(base.r + 0.5), uint8(base.g + 0.5), uint8(base.b + 0.5), 255}
}

func (base rgb) rounded(step float64) color.Color {
	round := func(value float64) float64 { return min(255, step*math.Round(value/step)) }
	return rgb{round(base.r), round(base.g), round(base.b)}.color()
}

// mix returns the color after the part t of the way to the other one.
func (base rgb) mix(other rgb, t float64) rgb {
	return rgb{base.r + (other.r-base.r)*t, base.g + (other.g-base.g)*t, base.b + (other.b-base.b)*t}
}

func (base rgb) isBright() bool { return 0.3*base.r+0.6*base.g+0.1*base.b > 128 }

// deeper returns a color that is easier to see on a bright background.
func (base rgb) deeper() rgb {
	return rgb{base.r * base.r / 255, base.g * base.g / 255, base.b * base.b / 255}
}

// distance returns how far two colors are apart, over all three parts.
func (base rgb) distance(other rgb) float64 {
	return math.Abs(base.r-other.r) + math.Abs(base.g-other.g) + math.Abs(base.b-other.b)
}

// palette has colors in the order in which an animation goes through them.
type palette []rgb

func newPalette(codes ...string) palette {
	var colors palette
	for _, code := range codes {
		colors = append(colors, hex(code))
	}
	return colors
}

func (colors palette) at(t float64) rgb {
	place := clamp(t) * float64(len(colors)-1)
	i := min(int(place), len(colors)-2)
	return colors[i].mix(colors[i+1], place-float64(i))
}

// light is a color that covers what is below it by its strength, from 0 to 1.
type light struct {
	rgb
	strength float64
}

func (source *light) cover(c rgb, strength float64) {
	all := strength + source.strength*(1-strength)
	if all > 0 {
		source.rgb, source.strength = source.mix(c, strength/all), all
	}
}

// scene is one frame of an animation. A row of the screen has two rows of pixels, so a pixel is a
// square. Shapes have soft edges: they move by less than a pixel, and nothing jumps.
type scene struct {
	width, height float64 // in pixels
	x, y          float64 // the origin
	strength      float64 // of the whole picture
	seed          uint64

	columns int
	pixels  []light

	// characters by row and column of the screen, which light the text below instead of hiding it
	glyphs      []string
	glyphLights []light
}

func newScene(columns int, rows int) *scene {
	return &scene{
		width: float64(columns), height: float64(2 * rows), strength: 1,
		columns: columns, pixels: make([]light, 2*rows*columns),
	}
}

// ------------------------------------
//
//	Light the pixels in a rectangle. shade returns the color and the strength at the middle of a pixel.
//
// ------------------------------------
func (picture *scene) shade(left float64, top float64, right float64, bottom float64, shade func(x float64, y float64) (rgb, float64)) {
	for row := max(0, int(top)); row <= min(int(picture.height)-1, int(math.Ceil(bottom))); row++ {
		for column := max(0, int(left)); column <= min(picture.columns-1, int(math.Ceil(right))); column++ {
			c, strength := shade(float64(column)+0.5, float64(row)+0.5)
			if strength > 0 {
				picture.pixels[row*picture.columns+column].cover(c, min(1, strength))
			}
		}
	}
}

func (picture *scene) disc(x float64, y float64, radius float64, c rgb, strength float64) {
	picture.line(x, y, x, y, radius, radius, light{c, strength}, light{c, strength})
}

// glow is a disc that gets weaker from its middle to its edge.
func (picture *scene) glow(x float64, y float64, radius float64, c rgb, strength float64) {
	picture.shade(x-radius, y-radius, x+radius, y+radius, func(px, py float64) (rgb, float64) {
		near := clamp(1 - math.Hypot(px-x, py-y)/radius)
		return c, strength * near * near
	})
}

func (picture *scene) ring(x float64, y float64, radius float64, width float64, c rgb, strength float64) {
	edge := radius + width
	picture.shade(x-edge, y-edge, x+edge, y+edge, func(px, py float64) (rgb, float64) {
		return c, strength * smooth(1-math.Abs(math.Hypot(px-x, py-y)-radius)/width)
	})
}

// line has round ends. Its radius and its light change on the way.
func (picture *scene) line(x1 float64, y1 float64, x2 float64, y2 float64, radius1 float64, radius2 float64, from light, to light) {
	dx, dy, edge := x2-x1, y2-y1, max(radius1, radius2)+1
	length := dx*dx + dy*dy
	picture.shade(min(x1, x2)-edge, min(y1, y2)-edge, max(x1, x2)+edge, max(y1, y2)+edge, func(x, y float64) (rgb, float64) {
		way := 0.0
		if length > 0 {
			way = clamp(((x-x1)*dx + (y-y1)*dy) / length)
		}
		away := math.Hypot(x-x1-way*dx, y-y1-way*dy)
		return from.mix(to.rgb, way), clamp(radius1+(radius2-radius1)*way+0.5-away) * (from.strength + (to.strength-from.strength)*way)
	})
}

func (picture *scene) glyph(column int, row int, glyph string, c rgb, strength float64) {
	if picture.glyphs == nil {
		picture.glyphs = make([]string, len(picture.pixels)/2)
		picture.glyphLights = make([]light, len(picture.pixels)/2)
	}
	i := row*picture.columns + column
	picture.glyphs[i], picture.glyphLights[i] = glyph, light{c, clamp(strength)}
}

// ------------------------------------
//
//	Put the scene over the canvas at the given column. The text below shines through: it takes the
//	color of the light above it.
//
// ------------------------------------
func (picture *scene) showOn(canvas *lipgloss.Canvas, left int, m *types.GittiModel) {
	if background(m).isBright() {
		for _, lights := range [][]light{picture.pixels, picture.glyphLights} {
			for i := range lights {
				lights[i].rgb = lights[i].deeper()
			}
		}
	}
	for i := range len(picture.pixels) / 2 {
		column, row := i%picture.columns, i/picture.columns
		upper, lower := picture.pixels[2*row*picture.columns+column], picture.pixels[(2*row+1)*picture.columns+column]
		upper.strength *= picture.strength
		lower.strength *= picture.strength
		if picture.glyphs != nil && picture.glyphLights[i].strength*picture.strength > barelySeen {
			shown := picture.glyphLights[i].strength * picture.strength
			if below := canvas.CellAt(left+column, row); below != nil && below.Width > 0 {
				cell, from := *below, rgbOf(below.Style.Fg, foreground(m))
				if isBlank(cell.Content) && cell.Style.Attrs == 0 {
					cell.Content, from = picture.glyphs[i], rgbOf(cell.Style.Bg, background(m))
				}
				cell.Style.Fg = from.mix(picture.glyphLights[i].rgb, shown).rounded(textStep)
				canvas.SetCell(left+column, row, &cell)
			}
			continue
		}
		if max(upper.strength, lower.strength) > barelySeen {
			tint(canvas, left+column, row, upper, lower, m)
		}
	}
}

// ------------------------------------
//
//	Light one cell: the upper and the lower half of an empty one, or a text
//
// ------------------------------------
func tint(canvas *lipgloss.Canvas, column int, row int, upper light, lower light, m *types.GittiModel) {
	below := canvas.CellAt(column, row)
	if below == nil || below.Width == 0 { // the second half of a wide character
		return
	}
	cell := *below
	behind := rgbOf(cell.Style.Bg, background(m))
	if !isBlank(cell.Content) || cell.Style.Attrs != 0 {
		both := upper
		both.cover(lower.rgb, 0.5)
		if sum := upper.strength + lower.strength; sum > 0 {
			both.rgb = upper.mix(lower.rgb, lower.strength/sum)
		}
		both.strength = (upper.strength + lower.strength) / 2
		cell.Style.Fg = rgbOf(cell.Style.Fg, foreground(m)).mix(both.rgb, both.strength).rounded(textStep)
		if cell.Style.Bg != nil || m.Motion.Background != nil {
			cell.Style.Bg = behind.mix(both.rgb, both.strength).rounded(textStep)
		}
		canvas.SetCell(column, row, &cell)
		return
	}
	cell.Width = 1
	above, under := behind.mix(upper.rgb, upper.strength), behind.mix(lower.rgb, lower.strength)
	switch {
	case above.distance(under) < alike:
		cell.Content, cell.Style.Bg = " ", above.mix(under, 0.5).color()
	case lower.strength <= barelySeen:
		cell.Content, cell.Style.Fg = "▀", above.rounded(edgeStep)
	case upper.strength <= barelySeen:
		cell.Content, cell.Style.Fg = "▄", under.rounded(edgeStep)
	default:
		cell.Content, cell.Style.Fg, cell.Style.Bg = "▀", above.rounded(edgeStep), under.rounded(edgeStep)
	}
	canvas.SetCell(column, row, &cell)
}

func isBlank(content string) bool { return content == "" || content == " " }

func background(m *types.GittiModel) rgb { return rgbOf(m.Motion.Background, usualBackground) }

func foreground(m *types.GittiModel) rgb { return rgbOf(m.Motion.Foreground, usualForeground) }

// ------------------------------------
//
//	Return a number from 0 to 1 that looks random, and is the same in every frame for the same keys
//
// ------------------------------------
func (picture *scene) random(keys ...int) float64 {
	hash := picture.seed
	for _, key := range keys {
		hash += uint64(int64(key)) + 0x9e3779b97f4a7c15
		hash = (hash ^ (hash >> 30)) * 0xbf58476d1ce4e5b9
		hash = (hash ^ (hash >> 27)) * 0x94d049bb133111eb
		hash ^= hash >> 31
	}
	return float64(hash>>11) / (1 << 53)
}

// noise is like random, but close places and times have close numbers.
func (picture *scene) noise(x float64, y float64, time float64) float64 {
	x0, y0, t0 := math.Floor(x), math.Floor(y), math.Floor(time)
	fx, fy, ft := smooth(x-x0), smooth(y-y0), smooth(time-t0)
	sum := 0.0
	for corner := range 8 {
		cx, cy, ct := corner&1, corner>>1&1, corner>>2
		weight := lerp(1-fx, fx, float64(cx)) * lerp(1-fy, fy, float64(cy)) * lerp(1-ft, ft, float64(ct))
		sum += weight * picture.random(int(x0)+cx, int(y0)+cy, int(t0)+ct)
	}
	return sum
}

// ------------------------------------
//
//	Return the part of the way from start to end that t has gone, from 0 to 1
//
// ------------------------------------
func progress(t float64, start float64, end float64) float64 {
	return clamp((t - start) / (end - start))
}

func clamp(t float64) float64 { return max(0, min(1, t)) }

func lerp(from float64, to float64, t float64) float64 { return from + (to-from)*t }

// smooth starts and ends slowly.
func smooth(t float64) float64 { t = clamp(t); return t * t * (3 - 2*t) }

func easeOut(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

// pop goes a little too far, and comes back.
func pop(t float64) float64 { t--; return 1 + 2.7*t*t*t + 1.7*t*t }
