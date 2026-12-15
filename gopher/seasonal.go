package gopher

// Seasonal decorations, petals, rain and the full moon (SeasonalRoom.h).
// Seasonal changes stay on the existing shelf or beside the window.

type pixels struct {
	canvas Rect
	x, y   int
}

func (p *pixels) FillRect(xx, yy, w, h int, color uint16) {
	p.canvas.FillRect(p.x+xx, p.y+yy, w, h, color)
}

func (p *pixels) circle(xx, yy, radius int, color uint16) {
	for row := -radius; row <= radius; row++ {
		for col := -radius; col <= radius; col++ {
			if col*col+row*row <= radius*radius {
				p.FillRect(xx+col, yy+row, 1, 1, color)
			}
		}
	}
}

func (p *pixels) triangle(ax, ay, bx, by, cx, cy int, color uint16) {
	edge := func(x, y, a, b, d, e int) int { return (x-d)*(b-e) - (a-d)*(y-e) }
	for row := min(ay, by, cy); row <= max(ay, by, cy); row++ {
		for col := min(ax, bx, cx); col <= max(ax, bx, cx); col++ {
			a, b, d := edge(col, row, ax, ay, bx, by), edge(col, row, bx, by, cx, cy), edge(col, row, cx, cy, ax, ay)
			if (a >= 0 && b >= 0 && d >= 0) || (a <= 0 && b <= 0 && d <= 0) {
				p.FillRect(col, row, 1, 1, color)
			}
		}
	}
}

var (
	seasonGreen     = rgb(111, 174, 86)
	seasonDarkGreen = rgb(65, 116, 72)
	seasonLeaf      = rgb(168, 193, 107)
	seasonSakura    = rgb(246, 207, 220)
	seasonRed       = rgb(220, 78, 91)
	seasonOrange    = rgb(247, 150, 86)
	seasonBrown     = rgb(139, 101, 80)
)

func seasonHash(n uint32) uint32 {
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	return n
}

// clearShelf keeps the standing books, shelf board, brackets and all other
// furniture intact.
func clearShelf(c Rect, p *roomPalette, books bool) {
	if books {
		c.FillRect(150, 46, 48, 31, p.wall)
	} else {
		c.FillRect(171, 46, 27, 31, p.wall)
	}
}

func blossom(c Rect, x, y int) {
	c.FillRect(x-1, y-2, 3, 5, seasonSakura)
	c.FillRect(x-2, y-1, 5, 3, seasonSakura)
	c.FillRect(x, y, 1, 1, Gold)
}

func weather(c Rect, month, frame, hour uint32) {
	if month == 9 && skyPeriod(hour) == SkyNight {
		glass := &weatherGlass
		*glass = windowClip{c, 23, 32, 62, 74}
		glass.FillRect(57, 41, 25, 25, rgb(22, 46, 97))
		moon := pixels{glass, 69, 53}
		moon.circle(0, 0, 11, rgb(255, 224, 130))
		moon.circle(0, 0, 9, rgb(255, 244, 188))
		return
	}
	if month != 4 && month != 6 {
		return
	}
	glass := &weatherGlass
	*glass = windowClip{c, 23, 32, 62, 74}
	if month == 6 {
		// An overcast sky, without outlined clouds or RGB332 gradient bands.
		glass.FillRect(23, 32, 62, 74, pick(skyPeriod(hour) == SkyNight, rgb(65, 78, 88), rgb(186, 190, 184)))
		picture(glass, IllCloud, 26, 77, 27, true)
		picture(glass, IllCloud, 57, 64, 26, true)
		// Short, translucent-looking drops at independent speeds, with quiet gaps.
		for i := uint32(0); i < 16; i++ {
			seed := seasonHash(17 + i*93)
			period := 71 + seed%47
			age := (frame + (seed>>8)%period) % period
			if age > 55+(seed>>16)%13 {
				continue
			}
			x := 25 + int((seed>>12)%57) + int(sinf(float32(frame)*.035+float32(i))*1.5)
			y := 32 + int((age*(2+seed%2)+(seed>>20))%77)
			length := 0
			if i%3 == 0 {
				length = 2
			}
			trail, tip := rgb(131, 159, 185), pick(i%4 == 0, rgb(177, 205, 224), rgb(151, 186, 211))
			glass.FillRect(x, y, 1, length, trail)
			glass.FillRect(x, y+length, 1, 1, tip)
		}
		// Two slow beads on the glass, much quieter than a white rain pattern.
		for i := uint32(0); i < 2; i++ {
			y := 48 + int((frame/5+i*23)%49)
			glass.FillRect(39+int(i)*32, y, 1, 2, rgb(172, 199, 216))
		}
	} else {
		// Five independent trajectories, with different speeds and pauses between petals.
		for i := uint32(0); i < 5; i++ {
			seed := seasonHash(31 + i*187)
			lifetime := 82 + seed%47
			period := lifetime + 43 + (seed>>10)%39
			age := (frame + (seed>>16)%period) % period
			if age >= lifetime {
				continue
			}
			drift := sinf(float32(age)*.066+float32(i)*1.7)*3 + sinf(float32(frame)*.027+float32(i))*2
			x := 27 + int((seed>>8)%44) + int(age*7/lifetime) + lroundf(drift)
			y := 32 + int(age*74/lifetime)
			color := pick(i%3 == 0, rgb(244, 184, 193), seasonSakura)
			switch (age/13 + i) % 4 {
			case 0:
				glass.FillRect(x, y, 3, 1, color)
				glass.FillRect(x+1, y+1, 1, 1, color)
			case 1:
				glass.FillRect(x, y, 1, 3, color)
				glass.FillRect(x+1, y+1, 1, 1, color)
			default:
				glass.FillRect(x, y, 1, 1, color)
				glass.FillRect(x+1, y+1, 1, 1, color)
				glass.FillRect(x+2, y+1, 1, 1, color)
			}
		}
	}
	glass.FillRect(53, 32, 3, 74, White)
	glass.FillRect(23, 77, 62, 3, White)
}

var mochiBottom = [7]int{5, 2, 1, 0, 0, 1, 3}
var mochiTop = [6]int{3, 1, 0, 0, 1, 2}

func mochi(c Rect, x, y int, p *roomPalette) {
	art := pixels{c, x, y}
	art.FillRect(0, 18, 18, 2, seasonRed)
	art.FillRect(1, 18, 16, 1, p.cream)
	for row := 0; row < 7; row++ {
		art.FillRect(2+mochiBottom[row], 11+row, 14-mochiBottom[row]*2, 1, pick(row >= 5, Paper, White))
	}
	for row := 0; row < 6; row++ {
		art.FillRect(5+mochiTop[row], 6+row, 8-mochiTop[row]*2, 1, pick(row >= 4, Paper, White))
	}
	art.circle(9, 4, 2, seasonOrange)
	art.FillRect(10, 1, 3, 1, seasonGreen)
}

var frogRows = [11]string{
	"            gg      ",
	"      gggggggeg     ",
	"    gghhhgggg.gg    ",
	"   gghggggggggggg   ",
	"  gghggggggbbbgg    ",
	"  ggGGgggggbbbbg    ",
	"  gGDDGgggbbbbb     ",
	"   DDDDGgggDgb      ",
	"  DDDDDggg  Dg      ",
	" DDDgggg    Dgg     ",
	"gggg        gggg    ",
}

func frog(c Rect, frame uint32, p *roomPalette) {
	phase := frame % 96
	reverse := (frame/96)%2 != 0
	var progress float32
	switch {
	case phase < 48:
		progress = 0
	case phase >= 72:
		progress = 1
	default:
		progress = float32(phase-48) / 24
	}
	hop := lroundf(5 * sinf(progress*3.14159265))
	x := 176
	if reverse {
		x += 6 - lroundf(progress*6)
	} else {
		x += lroundf(progress * 6)
	}
	y := 66 - hop
	for row := 0; row < 11; row++ {
		for col := 0; col < len(frogRows[row]); col++ {
			px := frogRows[row][col]
			if px == ' ' {
				continue
			}
			var color uint16
			switch px {
			case 'h':
				color = seasonLeaf
			case 'G':
				color = seasonDarkGreen
			case 'D':
				color = rgb(68, 100, 70)
			case 'b':
				color = rgb(177, 188, 125)
			case 'e':
				color = Gold
			case '.':
				color = p.ink
			default:
				color = seasonGreen
			}
			c.FillRect(x+col, y+row, 1, 1, color)
		}
	}
	if hop > 0 {
		drawLine(c, x+3, y+8, x, y+11, seasonDarkGreen, 1)
		c.FillRect(x-1, y+11, 3, 1, seasonGreen)
	}
}

var chimeInset = [7]int{4, 2, 1, 0, 0, 0, 1}

func windChime(c Rect, p *roomPalette, frame uint32) {
	sway := lroundf(sinf(float32(frame)*6.2831853/64) * 1.5)
	c.FillRect(97, 41, 2, 2, p.ink)
	drawLine(c, 98, 43, 98+sway, 53, p.ink, 1)
	bell := pixels{c, 92 + sway, 52}
	for row := 0; row < 7; row++ {
		n := chimeInset[row]
		bell.FillRect(n, row, 13-2*n, 1, pick(row == 6, p.ink, p.light))
	}
	bell.FillRect(3, 2, 1, 3, White)
	bell.FillRect(8, 3, 2, 2, p.rose)
	c.FillRect(98+sway, 59, 1, 5, p.ink)
	c.FillRect(96+sway, 64, 5, 12, p.rose)
	c.FillRect(97+sway, 66, 1, 7, White)
}

func christmasWindow(c Rect, frame uint32) {
	lastX, lastY := 90, 63
	for i := uint32(1); i <= 12; i++ {
		angle := float32(i) * 3.14159265 / 12
		x, y := 54+lroundf(cosf(angle)*36), 63-lroundf(sinf(angle)*36)
		drawLine(c, lastX, lastY, x, y, rgb(185, 207, 169), 1)
		if i%2 == 1 {
			bright := (frame+i*7)%48 < 17
			color := pick(i%3 == 0, seasonRed, Gold)
			if bright {
				c.FillRect(x-2, y, 5, 1, rgb(255, 238, 185))
				c.FillRect(x, y-2, 1, 5, rgb(255, 238, 185))
				color = White
			}
			c.FillRect(x, y, 2, 2, color)
		}
		lastX, lastY = x, y
	}
	for _, side := range [2]int{18, 90} {
		c.FillRect(side, 64, 1, 42, rgb(185, 207, 169))
		for y := 73; y < 108; y += 16 {
			bright := (frame+uint32(y))%57 < 18
			if bright {
				c.FillRect(side-1, y, 4, 1, Gold)
				c.FillRect(side, y-1, 1, 4, Gold)
			}
			c.FillRect(side, y, 2, 2, pick(bright, White, rgb(241, 151, 164)))
		}
	}
	ribbon := pixels{c, 50, 23}
	ribbon.FillRect(0, 0, 2, 3, seasonRed)
	ribbon.FillRect(6, 0, 2, 3, seasonRed)
	ribbon.FillRect(1, 1, 6, 3, rgb(241, 151, 164))
	ribbon.FillRect(3, 2, 2, 2, Gold)
	ribbon.FillRect(2, 4, 1, 3, seasonRed)
	ribbon.FillRect(5, 4, 1, 3, seasonRed)
	// A single red stocking hangs below the sill, with a white fluffy cuff.
	c.FillRect(56, 115, 1, 5, seasonBrown)
	sock := pixels{c, 47, 119}
	sock.FillRect(5, 1, 9, 4, White)
	sock.FillRect(4, 2, 11, 2, White)
	sock.FillRect(6, 5, 7, 10, seasonRed)
	sock.FillRect(5, 13, 8, 4, seasonRed)
	sock.FillRect(2, 15, 10, 4, seasonRed)
	sock.FillRect(1, 16, 10, 2, seasonRed)
	sock.FillRect(7, 6, 1, 6, rgb(241, 151, 164))
	sock.FillRect(3, 16, 2, 1, rgb(241, 151, 164))
}

type point struct{ x, y int }

var (
	aprilBlossoms  = [5]point{{175, 52}, {181, 55}, {190, 49}, {194, 55}, {188, 60}}
	septemberMochi = [6]point{{14, 4}, {10, 11}, {18, 11}, {6, 18}, {14, 18}, {22, 18}}
	pumpkinInset   = [15]int{7, 4, 2, 1, 0, 0, 0, 0, 0, 0, 0, 1, 2, 4, 7}
	treeLights     = [5]point{{10, 12}, {18, 18}, {7, 23}, {21, 25}, {14, 8}}
)

func decoration(c Rect, p *roomPalette, month, day, frame uint32) {
	if month == 2 || month == 7 || (month == 12 && day > 25) {
		return
	}
	if month == 8 {
		windChime(c, p, frame)
		return
	}
	if month == 11 {
		c.FillRect(177, 56, 6, 5, seasonRed)
		c.FillRect(184, 53, 5, 7, seasonOrange)
		c.FillRect(174, 60, 7, 4, seasonOrange)
		c.FillRect(183, 58, 8, 5, Gold)
		c.FillRect(179, 56, 2, 3, White)
		return
	}
	if month == 12 {
		christmasWindow(c, frame)
	}
	clearShelf(c, p, month == 3 || month == 5)
	switch month {
	case 1:
		mochi(c, 175, 57, p)
	case 3:
		art := pixels{c, 158, 56}
		art.FillRect(0, 6, 37, 14, p.cream)
		art.FillRect(1, 6, 35, 1, Gold)
		for x := 7; x < 37; x += 7 {
			art.FillRect(x, 7, 1, 12, Gold)
		}
		art.FillRect(0, 19, 37, 2, seasonRed)
		art.triangle(10, 10, 4, 18, 16, 18, p.blue)
		art.triangle(27, 10, 21, 18, 33, 18, p.rose)
		art.circle(10, 8, 3, p.ink)
		art.circle(27, 8, 3, p.ink)
		art.FillRect(8, 7, 5, 4, rgb(246, 221, 180))
		art.FillRect(25, 7, 5, 4, rgb(246, 221, 180))
		art.FillRect(9, 2, 3, 4, p.ink)
		art.FillRect(9, 0, 2, 2, p.ink)
		art.FillRect(26, 3, 3, 2, Gold)
		art.FillRect(10, 9, 1, 1, p.ink)
		art.FillRect(27, 9, 1, 1, p.ink)
		art.FillRect(9, 14, 3, 2, White)
		art.FillRect(26, 14, 3, 2, Gold)
	case 4:
		c.FillRect(177, 66, 13, 11, p.ink)
		c.FillRect(178, 67, 11, 8, p.rose)
		drawLine(c, 183, 66, 183, 51, seasonBrown, 1)
		drawLine(c, 183, 59, 175, 52, seasonBrown, 1)
		drawLine(c, 183, 61, 194, 55, seasonBrown, 1)
		drawLine(c, 183, 55, 190, 49, seasonBrown, 1)
		for _, pt := range aprilBlossoms {
			blossom(c, pt.x, pt.y)
		}
	case 5:
		art := pixels{c, 157, 53}
		art.FillRect(1, 21, 38, 3, p.ink)
		art.FillRect(3, 21, 34, 1, p.rose)
		art.triangle(20, 7, 9, 20, 31, 20, p.ink)
		art.triangle(20, 9, 12, 19, 28, 19, p.blue)
		art.FillRect(8, 19, 24, 2, Gold)
		art.FillRect(19, 10, 3, 9, Gold)
		art.triangle(19, 11, 8, 1, 13, 12, Gold)
		art.triangle(21, 11, 32, 1, 27, 12, Gold)
		art.FillRect(7, 20, 3, 1, p.ink)
		art.FillRect(30, 20, 3, 1, p.ink)
	case 6:
		frog(c, frame, p)
	case 9:
		art := pixels{c, 171, 52}
		art.FillRect(0, 22, 28, 3, seasonBrown)
		art.FillRect(1, 22, 26, 1, rgb(220, 181, 126))
		for _, pt := range septemberMochi {
			art.circle(pt.x, pt.y+1, 3, rgb(103, 146, 181))
			art.circle(pt.x, pt.y, 3, rgb(151, 190, 219))
			art.FillRect(pt.x-2, pt.y-2, 5, 5, White)
		}
	case 10:
		art := pixels{c, 173, 57}
		art.FillRect(10, 0, 3, 4, seasonBrown)
		art.FillRect(12, 1, 3, 1, seasonDarkGreen)
		for row := 0; row < 15; row++ {
			n := pumpkinInset[row]
			art.FillRect(n, 4+row, 22-2*n, 1, pick(row > 11, rgb(217, 121, 72), seasonOrange))
		}
		art.FillRect(4, 8, 1, 7, rgb(215, 123, 79))
		art.FillRect(17, 8, 1, 7, rgb(215, 123, 79))
		art.FillRect(6, 6, 2, 1, rgb(255, 187, 104))
		art.FillRect(14, 6, 2, 1, rgb(255, 187, 104))
		glowing := seasonHash(frame/5+763)%9 < 2
		eyes := pick(glowing, p.cream, p.ink)
		art.triangle(7, 9, 5, 11, 8, 11, eyes)
		art.triangle(15, 9, 13, 11, 16, 11, eyes)
		art.FillRect(8, 14, 7, 2, p.ink)
		art.FillRect(10, 14, 1, 1, Gold)
	case 12:
		art := pixels{c, 167, 46}
		art.FillRect(11, 26, 5, 5, seasonBrown)
		art.FillRect(9, 30, 9, 1, p.rose)
		art.triangle(13, 4, 7, 14, 19, 14, seasonGreen)
		art.triangle(13, 10, 4, 21, 22, 21, seasonDarkGreen)
		art.triangle(13, 16, 1, 26, 25, 26, seasonGreen)
		drawLine(&art, 8, 13, 18, 16, Gold, 1)
		drawLine(&art, 5, 22, 22, 24, p.cream, 1)
		for _, pt := range treeLights {
			art.FillRect(pt.x, pt.y, 1, 1, pick((frame/12+uint32(pt.x))%3 == 0, White, seasonRed))
		}
		art.FillRect(12, 0, 3, 4, Gold)
		art.FillRect(10, 1, 7, 2, Gold)
	}
}

func drawSeasonalRoom(c Canvas, month, day, hour, minute uint32, mode PcMode, frame uint32) {
	palette := newRoomPalette(hour)
	drawRoomBase(c, hour, minute, mode, frame)
	weather(c, month, frame, hour)
	decoration(c, &palette, month, day, frame)
}
