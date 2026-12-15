package gopher

// The room: furniture and the PC's animated states (RoomArt.h).

type roomPalette struct {
	night, sunset                                                      bool
	wall, floor, seam, ink, blue, light, cream, rose, mint, wood, glow uint16
}

func newRoomPalette(hour uint32) roomPalette {
	p := roomPalette{night: skyPeriod(hour) == SkyNight, sunset: skyPeriod(hour) == SkySunset}
	switch {
	case p.night:
		p.wall = rgb(69, 96, 151)
		p.floor = rgb(104, 121, 151)
	case p.sunset:
		p.wall = rgb(250, 205, 169)
		p.floor = rgb(235, 193, 140)
	default:
		p.wall = Paper
		p.floor = rgb(246, 221, 177)
	}
	if p.night {
		p.seam, p.ink, p.blue, p.light = rgb(88, 105, 140), rgb(36, 69, 111), rgb(92, 145, 186), rgb(126, 170, 204)
		p.cream, p.rose, p.mint, p.wood = rgb(221, 201, 139), rgb(185, 146, 161), rgb(112, 158, 151), rgb(151, 159, 169)
	} else {
		p.seam, p.ink, p.blue, p.light = rgb(215, 188, 153), rgb(63, 105, 148), rgb(146, 194, 231), rgb(189, 222, 246)
		p.cream, p.rose, p.mint, p.wood = rgb(255, 240, 180), rgb(247, 185, 170), rgb(167, 220, 190), rgb(255, 236, 183)
	}
	p.glow = rgb(112, 139, 167)
	return p
}

type PcMode uint8

const (
	PcCoding PcMode = iota
	PcSleeping
	PcAway
)

type pcCaseCanvas struct {
	canvas  Rect
	outline uint16
}

func (p *pcCaseCanvas) FillRect(x, y, w, h int, color uint16) {
	if color == Ink {
		color = p.outline
	}
	p.canvas.FillRect(x, y, w, h, color)
}

type pcScreenCanvas struct{ canvas Rect }

func (p *pcScreenCanvas) FillRect(x, y, width, height int, color uint16) {
	left, top := max(x, 0), max(y, 0)
	right, bottom := min(x+width, 20), min(y+height, 11)
	if right > left && bottom > top {
		p.canvas.FillRect(238+(6+left)*68/32, 64+(6+top)*68/32,
			(6+right)*68/32-(6+left)*68/32, (6+bottom)*68/32-(6+top)*68/32, color)
	}
}

var codeColors = [3]uint16{rgb(153, 218, 187), Paper, Gold}

func desktop(c Rect, p *roomPalette, mode PcMode, frame uint32) {
	pcShell = pcCaseCanvas{c, p.ink}
	picture(&pcShell, IllPc, 238, 64, 68, true)
	screen := pcScreenCanvas{c}
	switch mode {
	case PcSleeping:
		screen.FillRect(0, 0, 20, 11, rgb(8, 16, 32))
		c.FillRect(238+25*68/32, 64+19*68/32, 26*68/32-25*68/32, 20*68/32-19*68/32, rgb(72, 110, 100))
	case PcAway:
		screen.FillRect(0, 0, 20, 11, rgb(92, 153, 211))
		cloud := func(x, y int) {
			screen.FillRect(x+2, y, 3, 1, White)
			screen.FillRect(x+1, y+1, 5, 1, White)
			screen.FillRect(x, y+2, 8, 1, White)
			screen.FillRect(x+1, y+3, 6, 1, Paper)
		}
		cloud(20-int((frame%144)*32/144), 1)
		cloud(20-int(((frame+72)%144)*32/144), 6)
	default:
		screen.FillRect(0, 0, 20, 11, rgb(24, 58, 91))
		step := (frame / 4) % 36
		row := step / 12
		for line := uint32(0); line <= row; line++ {
			visible := step % 12
			if line < row {
				visible = 12
			}
			indent := 1
			if line == 1 {
				indent = 3
			}
			for col := uint32(0); col < visible; col++ {
				if col != 3 && col != 8 {
					screen.FillRect(indent+int(col), 1+int(line)*3, 1, 1, codeColors[line])
				}
			}
		}
		if (frame/6)%2 == 0 {
			indent := 1
			if row == 1 {
				indent = 3
			}
			screen.FillRect(indent+int(step%12), 2+int(row)*3, 2, 1, White)
		}
	}
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func drawLine(c Rect, x, y, endX, endY int, color uint16, size int) {
	dx, dy := iabs(endX-x), -iabs(endY-y)
	sx, sy := -1, -1
	if x < endX {
		sx = 1
	}
	if y < endY {
		sy = 1
	}
	e := dx + dy
	for {
		c.FillRect(x, y, size, size, color)
		if x == endX && y == endY {
			break
		}
		twice := 2 * e
		if twice >= dy {
			e += dy
			x += sx
		}
		if twice <= dx {
			e += dx
			y += sy
		}
	}
}

func archInset(row, width int) int {
	radius := float32(width) * .5
	dy := radius - float32(row) - .5
	if dy > 0 {
		return int(ceilf(radius - sqrtf(fmaxf(0, radius*radius-dy*dy))))
	}
	return 0
}

func arch(c Rect, x, y, width, height int, color uint16) {
	for row := 0; row < height; row++ {
		inset := archInset(row, width)
		c.FillRect(x+inset, y+row, width-inset*2, 1, color)
	}
}

type windowClip struct {
	canvas              Rect
	x, y, width, height int
}

func (w *windowClip) FillRect(xx, yy, ww, h int, color uint16) {
	top, bottom := max(yy, w.y), min(yy+h, w.y+w.height)
	for row := top; row < bottom; row++ {
		inset := archInset(row-w.y, w.width)
		left := max(xx, w.x+inset)
		right := min(xx+ww, w.x+w.width-inset)
		if right > left {
			w.canvas.FillRect(left, row, right-left, 1, color)
		}
	}
}

func roomWindow(c Rect, p *roomPalette) {
	arch(c, 18, 27, 72, 84, p.ink)
	arch(c, 20, 29, 68, 80, White)
	glass := &windowGlass
	*glass = windowClip{c, 23, 32, 62, 74}
	glass.FillRect(23, 32, 62, 74, pick(p.night, rgb(22, 46, 97), rgb(174, 220, 246)))
	if p.sunset {
		sunsetSky(glass, 23, 32, 62, 74)
	} else if p.night {
		picture(glass, IllMoon, 57, 41, 25, true)
	} else {
		picture(glass, IllSun, 57, 41, 25, true)
	}
	if p.night {
		glass.FillRect(33, 61, 2, 2, Paper)
		glass.FillRect(68, 85, 2, 2, Paper)
		glass.FillRect(38, 95, 1, 1, White)
	} else if !p.sunset {
		picture(glass, IllCloud, 26, 77, 27, true)
		picture(glass, IllCloud, 57, 64, 26, true)
	}
	glass.FillRect(53, 32, 3, 74, White)
	glass.FillRect(23, 77, 62, 3, White)
	c.FillRect(14, 111, 80, 5, p.ink)
	c.FillRect(16, 111, 76, 3, p.wood)
}

func roomClock(c Canvas, p *roomPalette, hour, minute uint32) {
	const x, y = 152, 25
	c.FillCircle(x+1, y+2, 14, p.blue)
	c.FillCircle(x, y, 14, p.ink)
	c.FillCircle(x, y, 12, p.cream)
	c.FillCircle(x, y, 10, pick(p.night, Paper, White))
	for i := -1; i <= 1; i += 2 {
		c.FillRect(x+i*8, y, 2, 1, p.ink)
		c.FillRect(x, y+i*8, 1, 2, p.ink)
	}
	shortHand := (float32(hour%12)+float32(minute)/60)*6.2831853/12 - 1.5707963
	longHand := float32(minute)*6.2831853/60 - 1.5707963
	drawLine(c, x, y, x+lroundf(cosf(shortHand)*5), y+lroundf(sinf(shortHand)*5), p.ink, 2)
	drawLine(c, x, y, x+lroundf(cosf(longHand)*8), y+lroundf(sinf(longHand)*8), p.ink, 1)
	c.FillRect(x, y, 2, 2, p.rose)
}

func shelf(c Rect, p *roomPalette) {
	c.FillRect(109, 77, 94, 6, p.ink)
	c.FillRect(111, 78, 90, 3, p.wood)
	c.FillRect(117, 83, 4, 5, p.ink)
	c.FillRect(190, 83, 4, 5, p.ink)
	books := [4]uint16{p.rose, p.light, p.mint, p.cream}
	for i := 0; i < 4; i++ {
		x, top := 115+i*8, 55+(i%2)*4
		c.FillRect(x, top, 7, 77-top, p.ink)
		c.FillRect(x+1, top+1, 5, 76-top, books[i])
		c.FillRect(x+2, top+4, 3, 1, White)
		c.FillRect(x+2, 73, 3, 1, White)
	}
	c.FillRect(151, 71, 17, 6, p.ink)
	c.FillRect(152, 72, 15, 3, p.rose)
	c.FillRect(152, 66, 14, 5, p.ink)
	c.FillRect(153, 67, 12, 2, p.cream)
	c.FillRect(177, 66, 13, 11, p.ink)
	c.FillRect(178, 67, 11, 8, p.rose)
	c.FillRect(181, 58, 3, 9, p.ink)
	c.FillRect(177, 56, 6, 5, p.mint)
	c.FillRect(184, 53, 5, 7, p.mint)
	c.FillRect(174, 60, 7, 4, p.mint)
	c.FillRect(183, 58, 8, 5, p.mint)
	c.FillRect(179, 56, 2, 3, White)
}

func lamps(c Canvas, p *roomPalette) {
	if p.night {
		c.FillCircle(269, 29, 20, p.glow)
		c.FillCircle(137, 110, 19, p.glow)
	}
	c.FillRect(268, 0, 2, 20, p.ink)
	c.FillRect(264, 17, 10, 3, p.ink)
	c.FillTriangle(269, 19, 256, 34, 282, 34, p.ink)
	c.FillTriangle(269, 21, 259, 32, 279, 32, p.cream)
	c.FillRect(256, 34, 27, 3, p.ink)
	c.FillRect(258, 34, 23, 2, p.cream)
	c.FillRect(267, 37, 4, 2, Gold)
	c.FillRect(136, 117, 3, 57, p.ink)
	c.FillRect(137, 119, 1, 53, p.wood)
	c.FillRect(127, 173, 21, 4, p.ink)
	c.FillRect(129, 173, 17, 2, p.wood)
	c.FillTriangle(132, 99, 125, 117, 150, 117, p.ink)
	c.FillTriangle(142, 99, 125, 117, 150, 117, p.ink)
	c.FillRect(132, 99, 11, 3, p.ink)
	c.FillRect(133, 101, 9, 3, p.cream)
	c.FillTriangle(134, 102, 128, 115, 147, 115, p.cream)
	c.FillTriangle(141, 102, 128, 115, 147, 115, p.cream)
	c.FillRect(126, 116, 23, 3, p.ink)
	c.FillRect(128, 116, 19, 2, p.cream)
}

var sofaInset = [...]int{8, 5, 4, 3, 3, 3, 3, 3, 3, 3, 3, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3}
var sofaPillowLeft = [7]int{2, 1, 0, 0, 1, 1, 2}
var sofaPillowRight = [7]int{5, 7, 7, 8, 8, 7, 5}

// sofa is a single upholstered silhouette, with low arms and a continuous seat.
func sofa(c Rect, p *roomPalette) {
	const x, y, rows = 147, 126, len(sofaInset)
	inside := func(xx, yy int) bool { return yy >= 0 && yy < rows && xx >= sofaInset[yy] && xx < 40-sofaInset[yy] }
	pixel := func(xx, yy int, color uint16) { c.FillRect(x+xx*2, y+yy*2, 2, 2, color) }
	for row := 0; row < rows; row++ {
		for col := sofaInset[row]; col < 40-sofaInset[row]; col++ {
			edge := !inside(col-1, row) || !inside(col+1, row) || !inside(col, row-1) || !inside(col, row+1)
			arm := row >= 12 && row <= 19 && (col <= 5 || col >= 34)
			color := p.blue
			if row <= 2 || arm || (row >= 17 && row <= 19) {
				color = p.light
			}
			if edge {
				color = p.ink
			}
			pixel(col, row, color)
		}
	}
	for row := 4; row < 16; row++ {
		pixel(20, row, p.light)
	}
	for col := 7; col < 33; col++ {
		pixel(col, 17, p.cream)
	}
	for row := 14; row <= 18; row++ {
		pixel(6, row, p.blue)
		pixel(33, row, p.blue)
	}
	for col := 7; col < 33; col++ {
		pixel(col, 20, p.blue)
	}
	// A small tilted cushion, without a separate dark frame.
	for row := 0; row < 7; row++ {
		for col := sofaPillowLeft[row]; col <= sofaPillowRight[row]; col++ {
			pixel(8+col, 10+row, p.rose)
		}
	}
	pixel(10, 12, White)
	pixel(10, 13, White)
	pixel(11, 14, White)
	c.FillRect(158, 172, 4, 5, p.ink)
	c.FillRect(212, 172, 4, 5, p.ink)
	c.FillRect(159, 172, 2, 3, p.wood)
	c.FillRect(213, 172, 2, 3, p.wood)
}

var bedPillowInset = [16]int{6, 3, 1, 0, 0, 0, 0, 0, 0, 0, 1, 1, 2, 3, 5, 8}

func roomBed(c Canvas, p *roomPalette) {
	c.FillRect(8, 164, 8, 36, p.ink)
	c.FillRect(10, 166, 4, 30, p.wood)
	c.FillRect(16, 174, 88, 21, p.ink)
	c.FillRect(18, 176, 84, 16, p.light)
	// The raised top overlaps a shaded side, with a small cast shadow below.
	c.FillRoundRect(26, 184, 26, 5, 2, p.blue)
	for row := 0; row < 16; row++ {
		inset := bedPillowInset[row]
		color := White
		if row >= 14 {
			color = p.light
		} else if row >= 10 {
			color = Paper
		}
		c.FillRect(23+inset, 172+row, 28-inset*2, 1, color)
	}
	c.FillRect(24, 180, 2, 3, Paper)
	c.FillRect(48, 180, 2, 3, Paper)
	for x := 62; x < 95; x += 16 {
		c.FillRect(x, 181, 3, 3, White)
	}
	c.FillRect(16, 194, 88, 7, p.ink)
	c.FillRect(18, 195, 84, 3, p.wood)
	c.FillRect(104, 170, 8, 31, p.ink)
	c.FillRect(106, 173, 4, 25, p.wood)
	c.FillRect(22, 201, 6, 3, p.ink)
	c.FillRect(96, 201, 6, 3, p.ink)
}

// rug is woven and rectangular in floor perspective, with a soft blue hem.
func rug(c Rect, p *roomPalette) {
	fabric := pick(p.night, rgb(185, 190, 180), White)
	for row := 0; row < 27; row++ {
		inset := 5 - row/6
		c.FillRect(125+inset, 180+row, 136-inset*2, 1, p.light)
		if row >= 2 && row < 25 {
			c.FillRect(128+inset, 180+row, 130-inset*2, 1, fabric)
		}
		if row == 5 || row == 21 {
			c.FillRect(132+inset, 180+row, 122-inset*2, 1, p.blue)
		}
	}
	for x := 131; x < 258; x += 7 {
		c.FillRect(x, 207, 2, 2, fabric)
	}
}

func drawRoomBase(c Canvas, hour, minute uint32, mode PcMode, frame uint32) {
	p := newRoomPalette(hour)
	c.FillRect(0, 0, 320, 212, p.wall)
	c.FillRect(0, 175, 320, 37, p.floor)
	c.FillRect(0, 172, 320, 3, p.light)
	for y := 190; y < 212; y += 14 {
		c.FillRect(0, y, 320, 1, p.seam)
	}
	for x := 35; x < 320; x += 62 {
		c.FillRect(x, 177, 1, 13, p.seam)
	}
	if p.sunset {
		c.FillTriangle(23, 106, 85, 106, 219, 173, p.cream)
		c.FillTriangle(23, 106, 219, 173, 110, 173, p.cream)
		c.FillTriangle(110, 177, 219, 177, 295, 211, rgb(255, 205, 114))
	}
	rug(c, &p)
	roomWindow(c, &p)
	roomClock(c, &p, hour, minute)
	shelf(c, &p)
	lamps(c, &p)
	sofa(c, &p)
	c.FillRect(238, 123, 67, 5, p.ink)
	c.FillRect(240, 123, 63, 2, p.wood)
	c.FillRect(244, 128, 4, 46, p.ink)
	c.FillRect(294, 128, 4, 46, p.ink)
	desktop(c, &p, mode, frame)
	roomBed(c, &p)
}

func awayNote(c Canvas) {
	c.FillRect(111, 92, 100, 30, rgb(145, 183, 221))
	c.FillRect(109, 90, 100, 30, Blue)
	c.FillRect(111, 92, 96, 26, White)
	c.FillRect(151, 87, 16, 7, Gold)
	textInk(c, "いってきます", 117, 97)
}

// characterCanvas uses one uniform pixel transform for the body, accessories
// and eyes.
type characterCanvas struct {
	canvas          Rect
	x, y, numerator int
}

func newCharacterCanvas(c Rect, x, y int, adult bool) characterCanvas {
	n := 20
	if adult {
		n = 19
	}
	return characterCanvas{c, x, y, n}
}

func (cc *characterCanvas) coordinate(value int) int { return value * cc.numerator / 20 }

func (cc *characterCanvas) FillRect(xx, yy, width, height int, color uint16) {
	left, top := cc.coordinate(xx), cc.coordinate(yy)
	cc.canvas.FillRect(cc.x+left, cc.y+top, cc.coordinate(xx+width)-left, cc.coordinate(yy+height)-top, color)
}
