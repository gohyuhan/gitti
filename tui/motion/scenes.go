package motion

import "math"

var (
	fire    = newPalette("#FFFBE6", "#FFE066", "#FF9F43", "#FF6B6B", "#8A5A83", "#4A5272")
	ice     = newPalette("#F2FBFF", "#7DD3FC", "#82AAFF", "#5B6FB5", "#3E4766")
	orchid  = newPalette("#FFFFFF", "#D9C7FF", "#B496FF", "#9F7AEA", "#4F4A78")
	leaf    = newPalette("#F3FFE8", "#98FB98", "#5FD38D", "#3F8F6B", "#3A4A5A")
	bark    = newPalette("#A9745B", "#8FA06A", "#5FD38D", "#98FB98")
	gold    = newPalette("#FFFDF0", "#F5E6A3", "#F0D278", "#B08D4A", "#4F4A52")
	smoke   = newPalette("#C9D1EA", "#8B97BC", "#6B7A9E", "#3E4766")
	blossom = newPalette("#FFFFFF", "#FFD1E8", "#FF9EC7", "#C76B98", "#57466A")

	sparkGlyphs = []string{"✦", "*", "•", "·"}
	fireGlyphs  = []string{"█", "▓", "▒", "*", "·"}
	smokeGlyphs = []string{"▒", "░", "·"}
)

// ------------------------------------
//
//	Delete: an explosion that starts at the deleted row, with burning pieces that fall
//
// ------------------------------------
func drawExplosion(s *scene, t float64) {
	s.blast(t, s.reach(), 1)
	s.pieces(t, 34, s.reach()*1.7, fire)
}

// blast draws a burning ring that grows to the given distance. flat < 1 makes it lower than wide.
func (s *scene) blast(t float64, reach float64, flat float64) {
	outer, inner := reach*easeOut(t), reach*1.05*math.Pow(t, 1.6)
	step := int(t * 14)
	for row := -int(outer) - 1; row <= int(outer)+1; row++ {
		for column := -2*int(outer) - 2; column <= 2*int(outer)+2; column++ {
			dx, dy := float64(column)/2, float64(row)/flat
			distance := math.Hypot(dx, dy)
			spoke := int(math.Floor(math.Atan2(dy, dx) * 5))
			if distance > outer*(0.8+0.3*s.random(spoke, 1)) || distance < inner*(0.7+0.4*s.random(spoke, 2)) {
				continue
			}
			if s.random(column, row, step) > 1.1-t {
				continue
			}
			cold := t*0.85 + 0.25*distance/(reach+1) + 0.15*(s.random(column, row, step, 1)-0.5)
			s.put(s.x+float64(column), s.y+float64(row), glyphAt(fireGlyphs, cold), fire.at(cold))
		}
	}
}

// pieces throws count sparks in all directions. They slow down and fall.
func (s *scene) pieces(t float64, count int, reach float64, colors palette) {
	for i := range count {
		angle := 2 * math.Pi * (float64(i) + s.random(i, 3)) / float64(count)
		distance := reach * (0.45 + 0.55*s.random(i, 4)) * easeOut(t)
		x, y := s.x+2*distance*math.Cos(angle), s.y+distance*math.Sin(angle)+reach*0.45*t*t
		s.put(x, y, glyphAt(sparkGlyphs, t), colors.at(t*0.9))
	}
}

// ------------------------------------
//
//	Commit: sparks gather in one point, which becomes the new commit and sends out a ring
//
// ------------------------------------
func drawCommit(s *scene, t float64) {
	const born = 0.5
	if t < born {
		gather := progress(t, 0, born)
		for i := range 110 {
			from := s.reach() * (0.45 + 0.75*s.random(i, 1))
			start := 0.3 * s.random(i, 2)
			way := progress(gather, start, 1)
			if way == 0 {
				continue
			}
			for tail := 3; tail >= 0; tail-- {
				gone := max(0, way-0.04*float64(tail))
				angle := 2*math.Pi*s.random(i, 3) + 1.6*easeSoft(gone)
				s.putAround(angle, from*(1-easeSoft(gone)), glyphAt([]string{"●", "•", "•", "·"}, float64(tail)/4), orchid.at(0.6*(1-gone)+0.18*float64(tail)))
			}
		}
	}
	if t > born-0.08 {
		ring := progress(t, born-0.08, 1)
		s.ring(s.reach()*0.85*easeOut(ring), ring, leaf)
		s.ring(s.reach()*0.45*easeOut(ring), min(1, ring*1.25), ice)
		if ring < 0.85 {
			s.put(s.x, s.y, "●", leaf.at(ring*0.6))
		}
	}
}

// ring draws a circle that gets thinner while it fades.
func (s *scene) ring(radius float64, faded float64, colors palette) {
	points := int(radius*10) + 8
	for i := range points {
		if s.random(i, points, 7) > 1.05-0.9*faded {
			continue
		}
		s.putAround(2*math.Pi*float64(i)/float64(points), radius, glyphAt([]string{"●", "•", "·", "·"}, faded), colors.at(faded))
	}
}

// ------------------------------------
//
//	Push: a rocket takes off
//
// ------------------------------------
func drawRocket(s *scene, t float64) {
	ground := s.height - 1
	heightAt := func(t float64) float64 {
		return ground - 7 - (s.height+12)*math.Pow(progress(t, 0.12, 0.9), 2)
	}
	// the smoke stays where the rocket was
	for i := range 170 {
		left := 0.02 + 0.8*float64(i)/170
		age := (t - left) / 0.42
		if age < 0 || age >= 1 {
			continue
		}
		drift := (s.random(i, 1) - 0.5) * (4 + 14*age)
		y := heightAt(left) + 8 + 2*age*s.random(i, 2)
		if y > ground-1 { // the start blows the smoke to the sides
			drift *= 2.4
			y = ground - 3*age*s.random(i, 3)
		}
		s.put(s.x+drift, y, glyphAt(smokeGlyphs, age), smoke.at(age))
	}
	top := heightAt(t)
	if t < 0.12 { // it shakes before it starts
		s.x += math.Round(s.random(int(t*200)) - 0.5)
	}
	for row := range 7 {
		for column := -3; column <= 3; column++ {
			hot := float64(row)/7 + 0.17*math.Abs(float64(column))
			if s.random(row, column, int(t*40)) > hot*0.9 {
				s.put(s.x+float64(column), top+6+float64(row), glyphAt(fireGlyphs, hot), fire.at(hot*0.8))
			}
		}
	}
	for row, line := range []string{"   ▲   ", "  /█\\  ", " /███\\ ", " |█●█| ", " |███| ", "/█████\\"} {
		column := -3.0
		for _, glyph := range line {
			if glyph != ' ' {
				colors := ice.at(0.1 + 0.09*float64(row))
				if glyph == '●' || glyph == '▲' {
					colors = blossom.at(0.5)
				}
				s.put(s.x+column, top+float64(row), string(glyph), colors)
			}
			column++
		}
	}
}

// ------------------------------------
//
//	Force push: a meteor falls and hits
//
// ------------------------------------
func drawMeteor(s *scene, t float64) {
	const hit = 0.42
	if t < hit {
		way := progress(t, 0, hit)
		fall := 0.1 + 0.45*way + 0.45*way*way
		fromX, fromY := s.x+s.height*2.2, -4.0
		fromX = min(fromX, s.width+8)
		for i := 45; i >= 0; i-- {
			behind := float64(i) / 45
			at := fall - 0.42*behind
			spread := (s.random(i, int(t*40)) - 0.5) * 3 * behind
			s.put(fromX+(s.x-fromX)*at+2*spread, fromY+(s.y-fromY)*at+spread, glyphAt(fireGlyphs, behind), fire.at(behind*0.9))
		}
		x, y := fromX+(s.x-fromX)*fall, fromY+(s.y-fromY)*fall
		for column := -2.0; column <= 2; column++ {
			s.put(x+column, y, "█", fire.at(0.05))
			if math.Abs(column) < 2 {
				s.put(x+column, y-1, "▓", fire.at(0.15))
				s.put(x+column, y+1, "▓", fire.at(0.15))
			}
		}
		return
	}
	burst := progress(t, hit, 1)
	s.ring(s.reach()*1.9*easeOut(burst), min(1, burst*1.1), gold)
	s.blast(burst, s.reach()*1.15, 0.55)
	for i := range 40 { // the ground is thrown up and falls back
		side := (s.random(i, 1) - 0.5) * 2
		up := s.reach() * (0.6 + s.random(i, 2))
		x := s.x + side*s.reach()*3.2*easeOut(burst)
		y := s.y - 4*up*burst*(0.85-burst)
		s.put(x, y, glyphAt(sparkGlyphs, burst), fire.at(0.2+0.7*burst))
	}
}

// ------------------------------------
//
//	Pull: commit hashes rain down
//
// ------------------------------------
func drawRain(s *scene, t float64) {
	const digits = "0123456789abcdef"
	for column := 0; column < int(s.width); column += 2 {
		if s.random(column, 1) > 0.6 {
			continue
		}
		start := 0.42 * s.random(column, 2)
		fall := (t - start) / 0.55
		if fall < 0 || fall > 1.05 {
			continue
		}
		length := 5 + int(9*s.random(column, 3))
		head := fall * (s.height + float64(length))
		for tail := range length {
			row := int(head) - tail
			digit := digits[int(16*s.random(column, row, int(t*9)))]
			s.put(float64(column), float64(row), string(digit), leaf.at(float64(tail)/float64(length)))
		}
	}
}

// ------------------------------------
//
//	Merge: two strands twist around each other and become one
//
// ------------------------------------
func drawBraid(s *scene, t float64) {
	head := (s.width + 6) * easeOutSoft(progress(t, 0, 0.72))
	end := s.width * 0.8
	fade := progress(t, 0.6, 1)
	height := s.reach() * 0.62
	for x := 0.0; x < min(s.width, head); x += 0.5 {
		if s.random(int(x*2), 5) < fade*1.1 {
			continue
		}
		apart := height * (1 - progress(x, s.width*0.1, end))
		turn := x*0.16 - t*5
		old := min(1, (head-x)/s.width*0.55+fade*0.5)
		if apart < 0.5 {
			s.put(x, s.y, "━", leaf.at(old))
			continue
		}
		if int(x*2)%12 == 0 {
			for y := -apart * math.Abs(math.Sin(turn)); y <= apart*math.Abs(math.Sin(turn)); y++ {
				s.put(x, s.y+y, "·", smoke.at(0.3+old))
			}
		}
		s.put(x, s.y+apart*math.Sin(turn), "●", ice.at(0.1+old))
		s.put(x, s.y-apart*math.Sin(turn), "●", blossom.at(0.2+old))
	}
	if head > end {
		s.x = end
		joined := progress(t, 0.42, 1)
		s.ring(s.reach()*0.6*easeOut(joined), joined, leaf)
		s.put(s.x, s.y, "◉", leaf.at(joined*0.7))
	}
}

func easeOutSoft(t float64) float64 { return 1 - (1-t)*(1-t) }

// ------------------------------------
//
//	Rebase: a wave lifts everything from the left to the right
//
// ------------------------------------
func drawWave(s *scene, t float64) {
	const thickness = 16
	front := -8 + (s.width+thickness+16)*(0.35*t+0.65*easeOutSoft(t))
	for row := 0; row < int(s.height); row++ {
		crest := front + 5*math.Sin(float64(row)*0.42+t*7) + 2.5*math.Sin(float64(row)*0.9-t*11)
		for behind := range thickness {
			age := float64(behind) / thickness
			if s.random(row, int(crest)-behind, 2) < age*1.05 {
				continue
			}
			s.put(crest-float64(behind), float64(row), glyphAt([]string{"▓", "▒", "▒", "░", "~", "·"}, age), orchid.at(0.25+0.75*age))
		}
	}
}

// ------------------------------------
//
//	Reset: time runs back, from the right to the left
//
// ------------------------------------
func drawRewind(s *scene, t float64) {
	for row := 0; row < int(s.height); row++ {
		for streak := range 2 {
			if s.random(row, streak, 1) > 0.55 {
				continue
			}
			start := 0.35 * s.random(row, streak, 2)
			way := (t - start) / 0.62
			if way < 0 || way > 1 {
				continue
			}
			length := 10 + int(26*s.random(row, streak, 3))
			head := s.width - (s.width+float64(length))*(0.5*way+0.5*way*way)
			for tail := length; tail >= 0; tail-- {
				age := float64(tail) / float64(length+1)
				glyph := glyphAt([]string{"━", "─", "╌", "·"}, age)
				if tail < 2 {
					glyph = "«"
				}
				s.put(head+float64(tail), float64(row), glyph, gold.at(age))
			}
		}
	}
}

// ------------------------------------
//
//	Switch branch: the stars fly past
//
// ------------------------------------
func drawWarp(s *scene, t float64) {
	far := math.Hypot(s.width/2, s.height) * 1.1
	for i := range 130 {
		angle := 2 * math.Pi * s.random(i, 1)
		start := 0.25*s.random(i, 2) - 0.08
		way := (t - start) / 0.75
		if way < 0 || way > 1 {
			continue
		}
		glyph := "━"
		switch slope := math.Abs(math.Tan(angle)) / 2; {
		case slope > 1.2:
			glyph = "┃"
		case slope > 0.2 && math.Sin(angle)*math.Cos(angle) > 0:
			glyph = "╲"
		case slope > 0.2:
			glyph = "╱"
		}
		distance := 1.5 + far*(0.12*way+0.88*way*way)
		length := 0.6 + far*0.3*way*way
		if way < 0.2 {
			glyph = "•"
		}
		for behind := length; behind > 0; behind -= 0.5 {
			s.putAround(angle, distance-behind, glyph, ice.at(0.75*behind/length))
		}
		s.putAround(angle, distance, "●", ice.at(0))
	}
}

// ------------------------------------
//
//	Create: a branch grows, and it blooms
//
// ------------------------------------
func drawTree(s *scene, t float64) {
	const grown, wither = 0.6, 0.82
	fade := progress(t, wither, 1)
	size := min(s.height*0.8, s.width*0.4, 26)
	grow := size * 1.25 * easeOutSoft(progress(t, 0, grown))

	type tip struct{ x, y float64 }
	var tips []tip
	var branch func(x, y, angle, length, from float64, depth int, key int)
	branch = func(x, y, angle, length, from float64, depth int, key int) {
		glyph := []string{"█", "█", "▓", "▓", "▒"}[depth]
		for way := 0.0; way < length; way += 0.5 {
			if from+way > grow {
				return
			}
			px, py := x+2*way*math.Cos(angle), y-way*math.Sin(angle)
			for wide := range max(1, 3-depth) {
				if s.random(int(px)+wide, int(py), 9) >= fade {
					s.put(px+float64(wide), py, glyph, bark.at(0.22*float64(depth)))
				}
			}
		}
		x, y = x+2*length*math.Cos(angle), y-length*math.Sin(angle)
		if depth == 4 {
			tips = append(tips, tip{x, y})
			return
		}
		turn := 0.42 + 0.22*s.random(key, 1)
		branch(x, y, angle+turn, length*0.72, from+length, depth+1, key*2)
		branch(x, y, angle-turn*(0.8+0.4*s.random(key, 2)), length*0.72, from+length, depth+1, key*2+1)
	}
	branch(s.x, min(s.height-1, s.y+size/2), math.Pi/2, size*0.3, 0, 0, 1)

	for i, tip := range tips {
		bloom := progress(t, 0.5+0.15*s.random(i, 3), 0.75)
		if bloom == 0 {
			continue
		}
		for petal := range 9 {
			key := 9*i + petal
			x := tip.x + 5*(s.random(key, 4)-0.5)*bloom + 4*fade*math.Sin(float64(key)+6*t)
			y := tip.y + 2.6*(s.random(key, 5)-0.5)*bloom + size*0.5*fade*s.random(key, 6)
			if s.random(key, 7) < fade*0.9 {
				continue
			}
			s.put(x, y, glyphAt([]string{"●", "✦", "•", "·"}, max(1-bloom, fade)*0.99), blossom.at(0.1+0.4*s.random(key, 8)+0.45*fade))
		}
	}
}

// ------------------------------------
//
//	Stash: a vortex takes everything in. Pop and apply: it comes out again.
//
// ------------------------------------
func drawVortexIn(s *scene, t float64) { s.vortex(easeSoft(t), t, ice) }

func drawVortexOut(s *scene, t float64) { s.vortex(1-easeOutSoft(t), t, gold) }

func easeSoft(t float64) float64 { return t * t }

// vortex draws three arms that turn. The closer they are to the middle, the faster they turn.
func (s *scene) vortex(closed float64, t float64, colors palette) {
	const arms = 3
	for i := range 300 {
		out := s.random(i, 1)
		distance := s.reach() * 1.3 * out * (1 - closed)
		if distance < 0.3 {
			continue
		}
		near := distance / (s.reach() * 1.3)
		angle := 2*math.Pi*float64(i%arms)/arms + 0.5*(s.random(i, 2)-0.5) + 5.5*(1-near) + 7*t
		if s.random(i, 3) < progress(t, 0.75, 1)*0.9 {
			continue
		}
		s.putAround(angle, distance, glyphAt(sparkGlyphs, near*0.95), colors.at(near*0.85))
	}
	s.put(s.x, s.y, "●", colors.at(progress(t, 0.6, 1)))
}
