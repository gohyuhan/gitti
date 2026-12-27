package motion

import "math"

var (
	fire    = newPalette("#FFFDF0", "#FFE680", "#FFB03A", "#FF6B4A", "#B0425A", "#4A3450")
	ice     = newPalette("#FFFFFF", "#BFEBFF", "#7CC4FF", "#6E8BFF", "#5560C8")
	orchid  = newPalette("#FFFFFF", "#E6D6FF", "#BE9CFF", "#8F6BF0", "#5B47B0")
	leaf    = newPalette("#F4FFEA", "#B8F7B0", "#6FE39A", "#38B98A", "#1F7F78")
	gold    = newPalette("#FFFFFF", "#FFF0B0", "#FFD35C", "#E8A23A", "#A06A30")
	smoke   = newPalette("#FFE3A8", "#B9BFD6", "#8289A8", "#5A6080")
	bark    = newPalette("#B27A58", "#A98A5C", "#7FB56C", "#7FD98A")
	blossom = newPalette("#FFFFFF", "#FFD6EA", "#FF9FCB", "#F06FA8")
)

// ------------------------------------
//
//	Return the size of a scene around its origin, and how much wider than high it can be
//
// ------------------------------------
func (picture *scene) reach() (radius float64, stretch float64) {
	return min(picture.height/2, picture.width/2, 40), max(1, min(2.2, 0.55*picture.width/picture.height))
}

// ------------------------------------
//
//	Delete: an explosion
//
// ------------------------------------
func drawExplosion(s *scene, t float64) {
	radius, stretch := s.reach()
	s.ring(s.x, s.y, 2.4*radius*easeOut(t), 1+2.5*(1-t), fire.at(0.25+0.4*t), 0.7*square(1-t))
	s.fireball(t, 1.15*radius, stretch)
	s.sparks(t, 46, 1.5*radius, stretch)
	s.glow(s.x, s.y, radius*(0.6+1.6*easeOut(t)), fire[0], 0.95*square(1-progress(t, 0.02, 0.4)))
}

// fireball grows, cools down and falls apart. t goes from 0 to 1.
func (picture *scene) fireball(t float64, radius float64, stretch float64) {
	size := 1 + radius*easeOut(t)
	edge := 1.5 * size
	picture.shade(picture.x-edge*stretch, picture.y-edge, picture.x+edge*stretch, picture.y+edge, func(x, y float64) (rgb, float64) {
		away := math.Hypot((x-picture.x)/stretch, y-picture.y) / size
		if away > 1.5 {
			return rgb{}, 0
		}
		cloud := 0.65*picture.noise(x*0.17, y*0.21+2*t, 3*t) + 0.35*picture.noise(x*0.4, y*0.45+4*t, 5*t+9)
		dense := smooth((1.02-away+1.1*(cloud-0.5))/0.4) * smooth((cloud+0.85-1.45*t)/0.4)
		return fire.at(0.85*t + 0.4*away - 0.9*(cloud-0.5)), dense * (1 - smooth(progress(t, 0.55, 1)))
	})
}

// sparks fly away and fall down, with a tail.
func (picture *scene) sparks(t float64, count int, far float64, stretch float64) {
	for i := range count {
		life := 0.55 + 0.45*picture.random(i, 1)
		if t >= life {
			continue
		}
		angle, speed := 2*math.Pi*picture.random(i, 2), far*(0.45+0.75*picture.random(i, 3))
		at := func(t float64) (float64, float64) {
			way := easeOut(clamp(t) / life)
			return picture.x + stretch*speed*way*math.Cos(angle), picture.y + speed*way*math.Sin(angle) + 0.45*far*t*t
		}
		x1, y1 := at(t - 0.07)
		x2, y2 := at(t)
		old := t / life
		picture.line(x1, y1, x2, y2, 0.1, 0.65, light{fire.at(old + 0.3), 0}, light{fire.at(0.75 * old), 1 - old*old})
	}
}

// ------------------------------------
//
//	Commit: sparks come together and become the new commit
//
// ------------------------------------
func drawCommit(s *scene, t float64) {
	const born = 0.5
	radius, stretch := s.reach()
	for i := range 110 {
		start := 0.17 * s.random(i, 1)
		way := (t - start) / (born - 0.17)
		if way <= 0 || way >= 1.12 {
			continue
		}
		from, angle := radius*(0.55+0.8*s.random(i, 2)), 2*math.Pi*s.random(i, 3)
		at := func(way float64) (float64, float64) {
			way = clamp(way)
			away, turned := from*(1-way*way), angle+1.2*way*way
			return s.x + stretch*away*math.Cos(turned), s.y + away*math.Sin(turned)
		}
		x1, y1 := at(way - 0.17)
		x2, y2 := at(way)
		s.line(x1, y1, x2, y2, 0.1, 0.75, light{orchid[3], 0}, light{orchid.at(0.7 - 0.6*way), smooth(4*way) * clamp((1.12-way)/0.12)})
	}
	s.glow(s.x, s.y, 2+0.9*radius*smooth(progress(t, 0.15, born)), orchid[1], smooth(progress(t, 0.12, born))*(1-smooth(progress(t, born, 0.8))))
	if t < born-0.04 {
		return
	}
	since := progress(t, born-0.04, 1)
	s.ring(s.x, s.y, 2.6*radius*easeOut(since), 1.2+2*(1-since), leaf[1], 0.85*square(1-since))
	s.ring(s.x, s.y, 1.5*radius*easeOut(clamp(since*0.9)), 1.2, ice[2], 0.6*square(1-since))
	// the commit on its line
	branch, on := 0.42*s.width*easeOut(progress(t, born, 0.85)), light{leaf[2], 0.9}
	s.line(s.x-branch, s.y, s.x, s.y, 0.2, 0.5, light{leaf[3], 0}, on)
	s.line(s.x, s.y, s.x+branch, s.y, 0.5, 0.2, on, light{leaf[3], 0})
	size := min(3.6, radius/3) * pop(progress(t, born-0.04, 0.74))
	s.disc(s.x, s.y, size, leaf[2], 1)
	s.disc(s.x, s.y, 0.45*size, leaf[0], 1)
}

// ------------------------------------
//
//	Push: a rocket takes off
//
// ------------------------------------
func drawRocket(s *scene, t float64) {
	length := min(0.62*s.height, 0.45*s.width, 17)
	at := func(t float64) (float64, float64) {
		way := 0.38*t + 0.62*t*t*t
		return s.width * (0.24 + 0.5*way*way), s.height + 0.45*length - (s.height+2.3*length)*way
	}
	heading := func(t float64) (float64, float64) {
		x1, y1 := at(t - 0.01)
		x2, y2 := at(t + 0.01)
		size := math.Hypot(x2-x1, y2-y1)
		return (x2 - x1) / size, (y2 - y1) / size
	}
	const puffs = 90
	for i := range puffs {
		left := float64(i) / puffs
		age := (t - left) / 0.42
		if age <= 0 || age >= 1 {
			continue
		}
		x, y := at(left)
		ux, uy := heading(left)
		aside := (s.random(i, 1) - 0.5) * (1 + 5*easeOut(age))
		back := 0.55*length + 5*easeOut(age)*s.random(i, 2)
		s.disc(x-ux*back-uy*aside, y-uy*back+ux*aside, 0.8+0.2*length*easeOut(age)*(0.5+s.random(i, 3)), smoke.at(1.6*age), 0.5*square(1-age)*smooth(8*age))
	}

	x, y := at(t)
	ux, uy := heading(t)
	flame := length * (0.55 + 0.25*s.noise(26*t, 1, 0) + 0.35*t)
	tail := func(along float64) (float64, float64) { return x - ux*(length/2+along), y - uy*(length/2+along) }
	x1, y1 := tail(-1)
	x2, y2 := tail(flame)
	s.line(x1, y1, x2, y2, 0.13*length, 0.2, light{fire[2], 0.95}, light{fire[3], 0})
	x2, y2 = tail(0.5 * flame)
	s.line(x1, y1, x2, y2, 0.07*length, 0.2, light{fire[0], 1}, light{fire[1], 0})
	s.glow(x1, y1, 0.8*length, fire[2], 0.35)

	s.shade(x-length, y-length, x+length, y+length, func(px, py float64) (rgb, float64) {
		dx, dy := px-x, py-y
		along, across := (dx*ux+dy*uy)/length+0.5, dy*ux-dx*uy // the tail is at 0, the nose at 1
		wide := 0.17 * length
		half := wide * (0.82 + 0.18*along/0.35)
		if along > 0.35 {
			half = wide * math.Sqrt(max(0, 1-square((along-0.35)/0.65)))
		}
		ends := clamp(along*length+0.5) * clamp((1-along)*length+0.5)
		fin := half + 0.2*length*clamp(1-along/0.36)
		body, fins := clamp(half+0.5-math.Abs(across)), clamp(fin+0.5-math.Abs(across))
		c := ice[1].mix(ice[3], clamp(0.5+across/(2.2*wide)))
		if along > 0.74 {
			c = c.mix(fire[3], clamp((along-0.74)*length))
		}
		window := math.Hypot((along-0.56)*length, across)
		c = c.mix(hex("#243056"), clamp(0.085*length+0.5-window))
		return fire[3].mix(c, body), ends * max(body, fins)
	})
}

// ------------------------------------
//
//	Force push: a meteor hits
//
// ------------------------------------
func drawMeteor(s *scene, t float64) {
	const hit = 0.38
	radius, stretch := s.reach()
	at := func(t float64) (float64, float64) {
		way := t / hit
		way = 0.35*way + 0.65*way*way
		fromX, fromY := min(s.x+3*s.height, s.width+4), -4.0
		return lerp(fromX, s.x, way), lerp(fromY, s.y, way)
	}
	const pieces = 34
	for i := pieces; i > 0; i-- { // the tail
		left := t - 0.0065*float64(i)
		if left < 0 || left > hit {
			continue
		}
		old := float64(i) / pieces
		x, y := at(left)
		x += 2.4 * old * (s.noise(float64(i)*0.7, 30*t, 1) - 0.5)
		y += 2.4 * old * (s.noise(float64(i)*0.7, 30*t, 7) - 0.5)
		s.disc(x, y, 0.5+2.1*(1-old), fire.at(0.1+0.75*old), 0.7*square(1-old))
	}
	if t < hit {
		x, y := at(t)
		s.glow(x, y, 9, fire[1], 0.6)
		s.disc(x, y, 2.4, fire[0], 1)
	}
	if t < hit-0.02 {
		return
	}
	burst := progress(t, hit-0.02, 1)
	s.shade(0, 0, s.width, s.height, func(x, y float64) (rgb, float64) { // the flash
		return fire[1], 0.22 * smooth(burst/0.1) * square(1-progress(burst, 0.1, 0.5))
	})
	s.fireball(burst, 1.2*radius, stretch*1.15)
	s.ring(s.x, s.y, 3.2*radius*easeOut(burst), 1.5+3*(1-burst), fire[1], 0.9*square(1-burst))
	s.ring(s.x, s.y, 2*radius*easeOut(clamp(burst*0.85)), 1.4, fire[2], 0.6*square(1-burst))
	s.sparks(burst, 60, 1.7*radius, stretch*1.2)
	s.glow(s.x, s.y, radius*(1+1.5*easeOut(burst)), fire[0], smooth(burst/0.08)*square(1-progress(burst, 0.08, 0.45)))
}

// ------------------------------------
//
//	Pull: commit hashes rain down
//
// ------------------------------------
func drawRain(s *scene, t float64) {
	rows := s.height / 2
	for column := range s.columns {
		if s.random(column, 1) > 0.72 {
			continue
		}
		length := 4 + rows*(0.35+0.6*s.random(column, 2))
		head := (rows + length + 1) * progress(t, 0.28*s.random(column, 3), 0.74+0.26*s.random(column, 4))
		for row := range int(rows) {
			behind := head - float64(row)
			if behind <= 0 || behind >= length {
				continue
			}
			digit := "0123456789abcdef"[int(16*s.random(column, row, int(7*t+s.random(column, row))))]
			c := leaf.at(0.3+0.6*behind/length).mix(leaf[0], 1-smooth(behind/2.2))
			s.glyph(column, row, string(digit), c, smooth(behind)*(1-smooth(behind/length)))
		}
	}
}

// ------------------------------------
//
//	Merge: two strands become one
//
// ------------------------------------
func drawBraid(s *scene, t float64) {
	joint := 0.68 * s.width
	high, wave := min(0.36*s.height, 13), 2*math.Pi/max(15, min(38, 0.33*s.width))
	head := (s.width + 16) * lerp(progress(t, 0, 0.64), smooth(progress(t, 0, 0.64)), 0.6)
	tail := (s.width+16)*smooth(progress(t, 0.6, 1)) - 14

	heightAt := func(x float64) float64 { return high * (1 - smooth(progress(x, 0.04*s.width, joint))) }
	strand := func(x float64, side float64) (y float64, front float64) {
		angle := x*wave - 5*t
		return s.y + side*heightAt(x)*math.Sin(angle), side * math.Cos(angle)
	}
	for column := range s.columns {
		x := float64(column) + 0.5
		seen := smooth((head-x)/7) * smooth((x-tail)/14)
		if seen <= 0 {
			continue
		}
		joined := smooth(progress(x, joint-0.12*s.width, joint+2))
		bright := square(clamp(1 - (head-x)/16)) // the head is hot
		if column%5 == 0 {
			up, _ := strand(x, 1)
			down, _ := strand(x, -1)
			s.line(x, up, x, down, 0, 0, light{blossom[2], 0.35 * seen * (1 - joined)}, light{ice[2], 0.35 * seen * (1 - joined)})
		}
		draw := func(side float64) {
			y, front := strand(x, side)
			next, _ := strand(x+0.5, side)
			before, _ := strand(x-0.5, side)
			thick := (1.05 + 0.3*front*(1-joined)) * math.Hypot(1, next-before)
			c := ice[2]
			if side > 0 {
				c = blossom[2]
			}
			c = c.mix(leaf[2], joined).mix(rgb{255, 255, 255}, 0.8*bright)
			s.shade(x, y-thick-1, x-1, y+thick+1, func(_, py float64) (rgb, float64) {
				return c, clamp(thick+0.5-math.Abs(py-y)) * seen * (0.8 + 0.2*front)
			})
		}
		_, front := strand(x, 1)
		if front > 0 {
			draw(-1)
			draw(1)
		} else {
			draw(1)
			draw(-1)
		}
	}
	if node := progress(t, 0.42, 1); node > 0 {
		seen := 1 - smooth(progress(t, 0.72, 0.95))
		s.ring(joint, s.y, 0.9*s.height*easeOut(node), 1.2+2*(1-node), leaf[1], 0.8*square(1-node))
		size := min(3.4, s.height/6) * pop(progress(t, 0.42, 0.64))
		s.disc(joint, s.y, size, leaf[2], seen)
		s.disc(joint, s.y, 0.45*size, leaf[0], seen)
	}
}

// ------------------------------------
//
//	Rebase: a wave rolls over
//
// ------------------------------------
func drawWave(s *scene, t float64) {
	long := max(10, min(0.3*s.width, 30))
	front := -8 + (s.width+1.7*long+8)*lerp(t, smooth(t), 0.4)
	s.shade(0, 0, s.width, s.height, func(x, y float64) (rgb, float64) {
		behind := front - x + 4*math.Sin(0.24*y+7*t) + 7*(s.noise(0.12*y, 4*t, 1)-0.5)
		if behind < -3 || behind > 2.6*long {
			return rgb{}, 0
		}
		if behind < 0 {
			return orchid.at(0.2), 0.85 * smooth(1+behind/3)
		}
		old := behind / long
		foam := s.noise(0.2*x+6*t, 0.34*y, 3*t)
		return orchid.at(0.2 + 0.7*old - 0.3*(foam-0.5)), 0.85 * math.Exp(-1.5*old) * lerp(1, smooth(1.7*foam), clamp(1.6*old)) * (1 - smooth(old/2.6))
	})
}

// ------------------------------------
//
//	Reset: the time runs back
//
// ------------------------------------
func drawRewind(s *scene, t float64) {
	for i := range int(8 + s.height*0.9) {
		start := 0.35 * s.random(i, 1)
		way := progress(t, start, start+0.6)
		if way == 0 || way == 1 {
			continue
		}
		long := s.width * (0.15 + 0.3*s.random(i, 2))
		x, y := lerp(s.width+2, -long-2, lerp(way, way*way, 0.6)), s.height*s.random(i, 3)
		bright := 0.35 + 0.5*s.random(i, 4)
		s.line(x, y, x+long, y, 0.55, 0.1, light{gold.at(0.25 + 0.4*s.random(i, 5)), bright}, light{gold[3], 0})
	}
	// the sign of a rewind button
	high := min(0.3*s.height, 0.16*s.width, 11)
	shown := smooth(progress(t, 0.04, 0.24)) * (1 - smooth(progress(t, 0.6, 0.95)))
	middle := s.x + 1.2*high - 2.4*high*lerp(smooth(t), t, 0.5)
	s.shade(middle-2.2*high, s.y-high-1, middle+2.2*high, s.y+high+1, func(x, y float64) (rgb, float64) {
		covered := 0.0
		for _, tip := range []float64{middle - 1.6*high, middle} {
			inside := min((x-tip)*0.62-math.Abs(y-s.y)*0.78, tip+1.5*high-x)
			covered = max(covered, clamp(inside+0.5))
		}
		return gold.at(0.25 + 0.2*(x-middle)/high), covered * shown
	})
}

// ------------------------------------
//
//	Switch: the stars fly past on the way to the other branch
//
// ------------------------------------
func drawWarp(s *scene, t float64) {
	_, stretch := s.reach()
	far := 1.1 * math.Hypot(s.width/2/stretch, s.height/2)
	for i := range 170 {
		start := 0.42*s.random(i, 1) - 0.06
		way := (t - start) / 0.56
		if way <= 0 || way >= 1 {
			continue
		}
		angle := 2 * math.Pi * s.random(i, 2)
		at := func(way float64) (float64, float64) {
			away := 1.5 + far*math.Pow(clamp(way), 2.4)
			return s.x + stretch*away*math.Cos(angle), s.y + away*math.Sin(angle)
		}
		x1, y1 := at(way - 0.05 - 0.14*way)
		x2, y2 := at(way)
		c := ice.at(0.15 + 0.7*s.random(i, 3))
		s.line(x1, y1, x2, y2, 0.05, 0.3+0.55*way, light{c, 0}, light{c.mix(ice[0], way), smooth(3*way) * (0.55 + 0.45*s.random(i, 4))})
	}
	s.glow(s.x, s.y, 3+0.35*s.height*smooth(t), ice[1], 0.6*smooth(progress(t, 0, 0.35))*(1-smooth(progress(t, 0.4, 0.85))))
}

// ------------------------------------
//
//	Create: a branch grows, and it blooms
//
// ------------------------------------
func drawTree(s *scene, t float64) {
	const depth = 5
	size := min(1.02*s.height, 0.62*s.width, 46)
	grown := 1.4 * size * lerp(progress(t, 0, 0.72), easeOut(progress(t, 0, 0.72)), 0.35) // the way from the ground

	type tip struct{ x, y, from float64 }
	var tips []tip
	var branch func(x, y, angle, length, from float64, level int, key int)
	branch = func(x, y, angle, length, from float64, level int, key int) {
		way := clamp((grown - from) / length)
		if way == 0 {
			return
		}
		angle += 0.025 * float64(level) * math.Sin(5*t+float64(key))
		endX, endY := x+way*length*math.Cos(angle), y-way*length*math.Sin(angle)
		thick := func(level float64) float64 { return max(0.3, 0.052*size*math.Pow(0.62, level)) }
		s.line(x, y, endX, endY, thick(float64(level)), thick(float64(level)+way), light{bark.at(0.2 * float64(level)), 1}, light{bark.at(0.2 * (float64(level) + way)), 1})
		if way < 1 {
			return
		}
		if level >= depth-2 {
			tips = append(tips, tip{endX, endY, from + length})
		}
		if level == depth-1 {
			return
		}
		turn := 0.36 + 0.2*s.random(key, 1)
		branch(endX, endY, angle+turn, length*0.76, from+length, level+1, 2*key)
		branch(endX, endY, angle-turn*(0.8+0.4*s.random(key, 2)), length*0.76, from+length, level+1, 2*key+1)
	}
	branch(s.x, s.height+0.5, math.Pi/2, 0.27*size, 0, 0, 1)

	for i, tip := range tips {
		open := progress(grown, tip.from, tip.from+0.5*size)
		petal := max(0.9, 0.055*size) * pop(open) * (0.7 + 0.6*s.random(i, 3))
		c := blossom.at(0.3 + 0.6*s.random(i, 4))
		s.disc(tip.x, tip.y, petal, c, 0.92*smooth(4*open))
		s.disc(tip.x, tip.y, 0.35*petal, blossom[0], 0.8*smooth(open))
		// some petals fall
		if fall := progress(t, 0.6+0.2*s.random(i, 5), 1.05); fall > 0 && i%2 == 0 {
			s.disc(tip.x+3*math.Sin(7*fall+float64(i)), tip.y+0.55*size*fall, 0.6, c, 0.9*smooth(6*fall)*(1-fall))
		}
	}
}

// ------------------------------------
//
//	Stash: a vortex takes everything in. Pop and apply: it comes out again.
//
// ------------------------------------
func drawVortexIn(s *scene, t float64) {
	s.vortex(t, ice, func(t float64) float64 { return 1 - lerp(t, t*t, 0.7) })
	s.glow(s.x, s.y, 2+0.45*s.height*smooth(t), ice[0], smooth(progress(t, 0.1, 0.7))*(1-smooth(progress(t, 0.78, 1))))
	closed := progress(t, 0.72, 1)
	s.ring(s.x, s.y, 0.5*s.height*easeOut(closed), 1.6, ice[1], 0.7*smooth(8*closed)*square(1-closed))
}

func drawVortexOut(s *scene, t float64) {
	s.vortex(t, gold, func(t float64) float64 { return lerp(t, easeOut(clamp(t)), 0.7) })
	s.glow(s.x, s.y, 2+0.6*s.height*easeOut(t), gold[0], square(1-progress(t, 0.08, 0.7)))
	s.ring(s.x, s.y, 1.1*s.height*easeOut(t), 1.8, gold[1], 0.7*smooth(8*t)*square(1-t))
}

// vortex draws three arms that turn, faster near to the middle. sizeAt returns their size, from 0 to 1.
func (picture *scene) vortex(t float64, colors palette, sizeAt func(t float64) float64) {
	const arms = 3
	radius, stretch := picture.reach()
	for i := range 210 {
		out := picture.random(i, 1)
		at := func(t float64) (float64, float64) {
			away := 1.5 * radius * out * sizeAt(t)
			angle := 2*math.Pi*float64(i%arms)/arms + 0.55*(picture.random(i, 2)-0.5) + 4.5*out + 6.5*t
			return picture.x + stretch*away*math.Cos(angle), picture.y + away*math.Sin(angle)
		}
		x1, y1 := at(t - 0.045)
		x2, y2 := at(t)
		c := colors.at(0.1 + 0.75*out)
		picture.line(x1, y1, x2, y2, 0.1, 0.4+0.4*picture.random(i, 3), light{c, 0}, light{c, 0.95 - 0.35*out})
	}
}

func square(t float64) float64 { return t * t }
