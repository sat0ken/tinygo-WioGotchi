package gopher

// The letter-catch game's screens (CatchArt.h).

const (
	catchCounterY = 202
)

var (
	catchMint  = rgb(185, 235, 219)
	catchTrace = rgb(147, 205, 195)
)

var catchLetters = [26][7]uint8{
	{14, 17, 17, 31, 17, 17, 17}, {30, 17, 17, 30, 17, 17, 30}, {14, 17, 16, 16, 16, 17, 14},
	{30, 17, 17, 17, 17, 17, 30}, {31, 16, 16, 30, 16, 16, 31}, {31, 16, 16, 30, 16, 16, 16},
	{14, 17, 16, 23, 17, 17, 14}, {17, 17, 17, 31, 17, 17, 17}, {14, 4, 4, 4, 4, 4, 14},
	{7, 2, 2, 2, 18, 18, 12}, {17, 18, 20, 24, 20, 18, 17}, {16, 16, 16, 16, 16, 16, 31},
	{17, 27, 21, 21, 17, 17, 17}, {17, 25, 21, 19, 17, 17, 17}, {14, 17, 17, 17, 17, 17, 14},
	{30, 17, 17, 30, 16, 16, 16}, {14, 17, 17, 17, 21, 18, 13}, {30, 17, 17, 30, 20, 18, 17},
	{15, 16, 16, 14, 1, 1, 30}, {31, 4, 4, 4, 4, 4, 4}, {17, 17, 17, 17, 17, 17, 14},
	{17, 17, 17, 17, 17, 10, 4}, {17, 17, 17, 21, 21, 27, 17}, {17, 17, 10, 4, 10, 17, 17},
	{17, 17, 10, 4, 4, 4, 4}, {31, 1, 2, 4, 8, 16, 31}}

func catchLetter(c Rect, value byte, x, y int, color uint16, scale int) {
	if value < 'A' || value > 'Z' {
		return
	}
	for yy := 0; yy < 7; yy++ {
		for xx := 0; xx < 5; xx++ {
			if catchLetters[value-'A'][yy]&(1<<(4-xx)) != 0 {
				c.FillRect(x+xx*scale, y+yy*scale, scale, scale, color)
			}
		}
	}
}

func fallingLetter(c Rect, value byte, x, y int) {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				catchLetter(c, value, x+dx, y+dy, Ink, 2)
			}
		}
	}
	catchLetter(c, value, x, y, White, 2)
}

func star(c Rect, x, y int, color uint16, scale int) {
	c.FillRect(x+2*scale, y, scale, 5*scale, color)
	c.FillRect(x, y+2*scale, 5*scale, scale, color)
	c.FillRect(x+scale, y+scale, 3*scale, 3*scale, color)
}

func catchBackdrop(c Canvas, frame uint32) {
	c.FillRect(0, 0, 320, 212, catchMint)
	// Subtle traces frame the keyboard without using sky or clouds.
	for side := 0; side < 2; side++ {
		x := 17
		if side != 0 {
			x = 302
		}
		c.FillRect(x, 69, 2, 102, catchTrace)
		for i := 0; i < 3; i++ {
			y := 84 + i*37
			if side != 0 {
				c.FillRect(x-10, y, 12, 2, catchTrace)
				c.FillRect(x-10, y, 2, 12, catchTrace)
				c.FillCircle(x-9, y+13, 3, White)
				c.FillCircle(x-9, y+13, 1, catchTrace)
			} else {
				c.FillRect(x, y, 12, 2, catchTrace)
				c.FillRect(x+10, y, 2, 12, catchTrace)
				c.FillCircle(x+11, y+13, 3, White)
				c.FillCircle(x+11, y+13, 1, catchTrace)
			}
		}
	}
	if frame%34 < 13 {
		c.FillRect(16, 77, 3, 4, Gold)
		c.FillRect(301, 145, 3, 4, White)
	}
	c.FillRect(0, catchCounterY, 320, 10, rgb(151, 174, 211))
	c.FillRect(0, catchCounterY, 320, 3, Gold)
	c.FillRect(0, catchCounterY+3, 320, 2, White)
	for x := 8; x < 320; x += 39 {
		c.FillRect(x, catchCounterY+7, 23, 2, Paper)
	}
}

// Pixel is a canvas that can also set single pixels.
type Pixel interface {
	Rect
	DrawPixel(x, y int, color uint16)
}

func catchCharacter(c Pixel, center float32, stage Stage, form Form, frame uint32, pleased, weak bool, color uint32) {
	tile := &balanceTile
	tile.pixels = [50 * 50]uint8{}
	pose := 0
	if pleased {
		pose = 2
	}
	sprite := &gopherSprites[gopherRow(stage, form)*4]
	first, _ := sprite.run(0)
	top := int(first / 50)
	st := DefaultGopher
	st.Happy, st.Weak, st.PoseOverride = pleased, weak, pose
	gopherArt(tile, 0, 0, 1, stage, form, color, frame, st)
	// Uniform scaling preserves the round eyes. Both ages peek over the counter.
	size := 85
	if stage == StageBaby {
		size = 120
	}
	left := lroundf(center) - size/2
	for y := CatchHeadY; y < catchCounterY; y++ {
		for x := 0; x < size; x++ {
			sx, sy := x*50/size, top+(y-CatchHeadY)*50/size
			if sy >= 50 {
				continue
			}
			if px := tile.pixels[sy*50+sx]; px != 0 {
				c.DrawPixel(left+x, y, Color8to16(px))
			}
		}
	}
	if pleased {
		star(c, int(center)-41, 151, Gold, 1)
		star(c, int(center)+37, 159, White, 1)
	}
}

var catchDigits = [10][7]uint8{
	{14, 17, 19, 21, 25, 17, 14}, {4, 12, 4, 4, 4, 4, 14}, {14, 17, 1, 2, 4, 8, 31},
	{30, 1, 1, 14, 1, 1, 30}, {2, 6, 10, 18, 31, 2, 2}, {31, 16, 16, 30, 1, 1, 30},
	{14, 16, 16, 30, 17, 17, 14}, {31, 1, 2, 4, 8, 8, 8}, {14, 17, 17, 14, 17, 17, 14},
	{14, 17, 17, 15, 1, 1, 14}}

func catchNumber(c Rect, value uint32, x, y, scale int, color uint16) {
	var chars [10]byte
	n := len(chars)
	for {
		n--
		chars[n] = byte(value % 10)
		value /= 10
		if value == 0 {
			break
		}
	}
	for i, d := range chars[n:] {
		for yy := 0; yy < 7; yy++ {
			for xx := 0; xx < 5; xx++ {
				if catchDigits[d][yy]&(1<<(4-xx)) != 0 {
					c.FillRect(x+(i*6+xx)*scale, y+yy*scale, scale, scale, color)
				}
			}
		}
	}
}

func numberWidth(value uint32, scale int) int {
	digits := 1
	for value >= 10 {
		value /= 10
		digits++
	}
	return (digits*6 - 1) * scale
}

func (r *renderer) scoreHud(c Canvas, score, best uint32, age float32, frame uint32) {
	jump := 0
	if age >= 0 && age < .35 {
		jump = int(sinf(age/.35*3.14159) * 3)
	}
	c.FillRoundRect(12, 3, 146, 27, 5, Blue)
	c.FillRoundRect(14, 5, 142, 23, 4, White)
	star(c, 19, 10, Gold, 2)
	textInk(c, "SCORE", 34, 8)
	x, y := 145-numberWidth(score, 3), 7-jump
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				catchNumber(c, score, x+dx, y+dy, 3, Ink)
			}
		}
	}
	catchNumber(c, score, x, y, 3, pick(age < .35, Pink, Gold))
	if age >= 0 && age < .4 {
		star(c, 153, 2+int(age*14), Pink, 1)
		star(c, x-8, 20, Blue, 1)
	}
	textInk(c, r.f().s("BEST ").u(best).str(), 238, 9)
	if frame%70 < 20 {
		c.FillRect(230, 14, 2, 2, Gold)
	}
}

type narrowLabel struct {
	canvas Pixel
	left   int
}

func (n *narrowLabel) DrawPixel(x, y int, color uint16) { n.canvas.DrawPixel(n.left+x*11/14, y, color) }
func (n *narrowLabel) FillRect(x, y, w, h int, color uint16) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			n.DrawPixel(xx, yy, color)
		}
	}
}

func catchButtons(c *SceneCanvas, again bool) {
	controls(c, "もどる", "", "", -1)
	if !again {
		return
	}
	// Keep the guide under the physical button while fitting all five kana.
	raw := c.Canvas
	raw.FillRoundRect(69, 2, 63, 23, 4, Ink)
	raw.FillRoundRect(70, 3, 61, 19, 3, Panel)
	raw.FillRect(75, 4, 51, 1, White)
	label := &againLabel
	*label = narrowLabel{raw, 73}
	text(label, "もういちど", 0, 5, Ink, 320, 1)
}

func popper(c Canvas, x, y int, right bool, age float32) {
	p := popperX{x, right}
	c.FillTriangle(p.at(-13), y+26, p.at(-6), y, p.at(10), y+11, Ink)
	c.FillTriangle(p.at(-10), y+22, p.at(-5), y+3, p.at(7), y+11, pick(right, Blue, Pink))
	c.FillTriangle(p.at(-8), y+13, p.at(-6), y+7, p.at(3), y+13, Gold)
	c.FillTriangle(p.at(-11), y+22, p.at(-9), y+17, p.at(-3), y+18, White)
	c.FillRect(p.at(-5), y-1, 4, 3, White)
	if age >= 0 && age < .18 {
		star(c, p.at(5), y-8, Gold, 2)
		star(c, p.at(15), y-1, White, 1)
	}
}

type popperX struct {
	x     int
	right bool
}

func (p popperX) at(value int) int {
	if p.right {
		return p.x - value
	}
	return p.x + value
}

var partyColors = [6]uint16{Pink, Gold, Blue, White, rgb(167, 149, 215), rgb(244, 151, 76)}

func recordParty(c Canvas, age float32) {
	popper(c, 35, 175, false, age-.1)
	popper(c, 285, 175, true, age-.2)
	// Two bursts, with gravity and fluttering strips rather than static confetti.
	for burst := uint32(0); burst < 2; burst++ {
		for i := uint32(0); i < 36; i++ {
			t := age - (.1 + float32(burst)*1.15 + float32(i%3)*.045)
			if t < 0 || t > 2.8 {
				continue
			}
			right := i%2 != 0
			vx, vy := 28+float32(i*43%83), 65+float32(i*29%83)
			var base, sign float32 = 35, 1
			if right {
				base, sign = 285, -1
			}
			x := int(base + sign*vx*t + 3*sinf(t*7+float32(i)))
			y := int(175 - vy*t + 44*t*t)
			if x < 1 || x > 315 || y < 66 || y > 200 {
				continue
			}
			turned := (uint32(t*12)+i)%3 == 0
			w, h := 2, 5
			if turned {
				w, h = 4, 2
			}
			c.FillRect(x, y, w, h, partyColors[(i+burst)%6])
			if i%7 == 0 {
				c.FillRect(x+2, y+4, 3, 1, partyColors[i%6])
				c.FillRect(x+4, y+5, 1, 4, partyColors[i%6])
			}
		}
	}
}

func catchResult(c Canvas, score uint32, age float32, record bool) {
	c.FillRoundRect(65, 71, 190, 68, 5, Ink)
	c.FillRoundRect(67, 73, 186, 64, 4, White)
	label := "おしまい"
	textInk(c, label, (320-textWidth(label))/2, 77)
	shown := uint32(float32(score) * fminf(1, age/.65))
	hop := 0
	if age > .65 && age < 1.05 {
		hop = int(sinf((age-.65)/.4*3.14159) * 3)
	}
	x, y := (320-numberWidth(shown, 3))/2, 96-hop
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				catchNumber(c, shown, x+dx, y+dy, 3, Ink)
			}
		}
	}
	catchNumber(c, shown, x, y, 3, Gold)
	if record {
		sub := "しんきろく"
		text(c, sub, (320-textWidth(sub))/2, 119, rgb(222, 107, 132), 320, 1)
		star(c, 88, 100, Gold, 2)
		star(c, 221, 100, Pink, 2)
		recordParty(c, age)
	}
}

type portraitCanvas struct{ canvas Pixel }

func (p *portraitCanvas) DrawPixel(x, y int, color uint16) { p.canvas.DrawPixel(x, y-48, color) }
func (p *portraitCanvas) FillRect(x, y, w, h int, color uint16) {
	p.canvas.FillRect(x, y-48, w, h, color)
}

var (
	playScene    SceneCanvas
	menuPortrait portraitCanvas
	againLabel   narrowLabel
)

func playMenu(canvas Canvas, m *Model, selected uint32) {
	canvas.FillRect(0, 0, 320, 240, Paper)
	c := &playScene
	*c = SceneCanvas{canvas}
	text(c, "あそぶ", 118, 4, Ink, 320, 2)
	for item := uint32(0); item < 2; item++ {
		x := 10 + int(item)*155
		center := x + 72
		c.FillRoundRect(x, 43, 145, 162, 5, pick(item == selected, Selected, Panel))
		if item == 0 {
			c.FillTriangle(center-58, 146, center+58, 146, center, 164, Ink)
			c.FillTriangle(center-54, 148, center+54, 148, center, 161, Gold)
			st := DefaultGopher
			st.PoseOverride = 0
			gopherArt(c, center-50, 48, 2, m.Pet.Stage, m.Pet.Form, uint32(m.Pet.Color), 0, st)
			textInk(c, "バランス", center-textWidth("バランス")/2, 178)
		} else {
			portrait := &menuPortrait
			*portrait = portraitCanvas{c}
			catchCharacter(portrait, float32(center), m.Pet.Stage, m.Pet.Form, 0, false, false, uint32(m.Pet.Color))
			c.FillRect(center-49, 154, 98, 3, Gold)
			c.FillRect(center-49, 157, 98, 3, Blue)
			fallingLetter(c, 'G', center-36, 75)
			fallingLetter(c, 'O', center+23, 66)
			fallingLetter(c, 'P', center-5, 55)
			textInk(c, "GOPHER", center-textWidth("GOPHER")/2, 168)
			textInk(c, "もじあつめ", center-textWidth("もじあつめ")/2, 186)
		}
	}
	controls(c, "もどる", "きめる", "", -1)
}

func (r *renderer) catchGame(c *SceneCanvas, m *Model, activity *Activity, frame, ms uint32) {
	state := &activity.Letters
	counting := activity.Round == RoundCatchCountdown
	ended := activity.Round == RoundCatchResult
	age := float32(ms-activity.Started) / 1000
	catchBackdrop(c, frame)
	c.FillRect(0, 0, 320, 64, Paper)
	hudAge := state.Seconds - state.LastPoint
	if ended {
		hudAge += age
	}
	r.scoreHud(c, state.Score, m.CatchBest, hudAge, frame)
	completed := !ended && state.Seconds-state.CompletedAt < .65
	for i := 0; i < 6; i++ {
		x := 50 + i*38
		hop := 0
		if state.Caught == CatchWord[i] && state.Seconds-state.LastPoint < .3 {
			hop = 2
		}
		filled := completed || state.Mask&(1<<i) != 0
		c.FillRoundRect(x, 34-hop, 30, 25, 3, pick(filled, Blue, Panel))
		catchLetter(c, CatchWord[i], x+10, 39-hop, pick(filled, White, rgb(115, 155, 188)), 2)
	}
	if !counting {
		for i := range state.Drops {
			drop := &state.Drops[i]
			if drop.Active && drop.Y >= 79 {
				fallingLetter(c, drop.Letter, lroundf(drop.X)-5, lroundf(drop.Y)-14)
			}
		}
	}
	pleased := (!ended && state.Seconds-state.LastCatch < .28) || (ended && activity.CatchRecord)
	catchCharacter(c, state.Player, m.Pet.Stage, m.Pet.Form, frame, pleased, ended && !activity.CatchRecord, uint32(m.Pet.Color))
	if completed {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx != 0 || dy != 0 {
					text(c, "GOPHER!", 104+dx, 106+dy, Ink, 320, 2)
				}
			}
		}
		text(c, "GOPHER!", 104, 106, White, 320, 2)
		for i := uint32(0); i < 10; i++ {
			c.FillRect(55+int(i)*23, 83+int((i*17+uint32((state.Seconds-state.CompletedAt)*90))%44), 2, 3, pick(i%2 != 0, Pink, Gold))
		}
	}
	if counting {
		text(c, r.f().d(clamp(3-int(age), 1, 3)).str(), 148, 95, Ink, 320, 3)
	}
	if ended {
		catchResult(c, state.Score, age, activity.CatchRecord)
	}
	catchButtons(c, ended)
}
