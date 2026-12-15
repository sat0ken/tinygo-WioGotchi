package gopher

// Canvas is what the drawing code draws on: the five primitives the original
// used on its TFT_eSprite. Colors are RGB565.
type Canvas interface {
	DrawPixel(x, y int, color uint16)
	FillRect(x, y, w, h int, color uint16)
	FillCircle(x, y, r int, color uint16)
	FillRoundRect(x, y, w, h, r int, color uint16)
	FillTriangle(ax, ay, bx, by, cx, cy int, color uint16)
}

const ScreenWidth, ScreenHeight = 320, 240

// Frame is the 8-bit (RGB332) 320×240 frame buffer the original kept in a
// TFT_eSprite with setColorDepth(8): 76,800 bytes instead of 153,600.
//
// The fill algorithms are ported from TFT_eSPI (Seeed_Arduino_LCD), which
// derives them from Adafruit_GFX, so every pixel lands where it did on the
// original firmware. TFT_eSPI is FreeBSD/MIT licensed; see THIRD-PARTY.md.
type Frame struct {
	Pix [ScreenWidth * ScreenHeight]uint8
}

// Color16to8 converts RGB565 to RGB332 like TFT_eSprite.
func Color16to8(c uint16) uint8 {
	return uint8((c&0xE000)>>8 | (c&0x0700)>>6 | (c&0x0018)>>3)
}

var blue2to5 = [4]uint16{0, 11, 21, 31}

// Color8to16 expands RGB332 back to RGB565 like TFT_eSprite.
func Color8to16(c uint8) uint16 {
	v := uint16(c)
	return (v&0x1C)<<6 | (v&0xC0)<<5 | (v&0xE0)<<8 | (v&0x1C)<<3 | blue2to5[v&3]
}

func (f *Frame) DrawPixel(x, y int, color uint16) {
	if x < 0 || y < 0 || x >= ScreenWidth || y >= ScreenHeight {
		return
	}
	f.Pix[x+y*ScreenWidth] = Color16to8(color)
}

func (f *Frame) FillRect(x, y, w, h int, color uint16) {
	if x >= ScreenWidth || y >= ScreenHeight {
		return
	}
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	if x+w > ScreenWidth {
		w = ScreenWidth - x
	}
	if y+h > ScreenHeight {
		h = ScreenHeight - y
	}
	if w < 1 || h < 1 {
		return
	}
	c := Color16to8(color)
	for yy := y; yy < y+h; yy++ {
		row := f.Pix[yy*ScreenWidth+x : yy*ScreenWidth+x+w]
		for i := range row {
			row[i] = c
		}
	}
}

func (f *Frame) hline(x, y, w int, color uint16) {
	if y < 0 || x >= ScreenWidth || y >= ScreenHeight {
		return
	}
	if x < 0 {
		w += x
		x = 0
	}
	if x+w > ScreenWidth {
		w = ScreenWidth - x
	}
	if w < 1 {
		return
	}
	c := Color16to8(color)
	row := f.Pix[y*ScreenWidth+x : y*ScreenWidth+x+w]
	for i := range row {
		row[i] = c
	}
}

func (f *Frame) FillCircle(x0, y0, r int, color uint16) {
	x, dx, dy, p := 0, 1, r+r, -(r >> 1)
	f.hline(x0-r, y0, dy+1, color)
	for x < r {
		if p >= 0 {
			f.hline(x0-x, y0+r, dx, color)
			f.hline(x0-x, y0-r, dx, color)
			dy -= 2
			p -= dy
			r--
		}
		dx += 2
		p += dx
		x++
		f.hline(x0-r, y0+x, dy+1, color)
		f.hline(x0-r, y0-x, dy+1, color)
	}
}

func (f *Frame) fillCircleHelper(x0, y0, r int, corner uint8, delta int, color uint16) {
	ff, ddx, ddy, y := 1-r, 1, -r-r, 0
	delta++
	for y < r {
		if ff >= 0 {
			if corner&1 != 0 {
				f.hline(x0-y, y0+r, y+y+delta, color)
			}
			if corner&2 != 0 {
				f.hline(x0-y, y0-r, y+y+delta, color)
			}
			r--
			ddy += 2
			ff += ddy
		}
		y++
		ddx += 2
		ff += ddx
		if corner&1 != 0 {
			f.hline(x0-r, y0+y, r+r+delta, color)
		}
		if corner&2 != 0 {
			f.hline(x0-r, y0-y, r+r+delta, color)
		}
	}
}

func (f *Frame) FillRoundRect(x, y, w, h, r int, color uint16) {
	f.FillRect(x, y+r, w, h-r-r, color)
	f.fillCircleHelper(x+r, y+h-r-1, r, 1, w-r-r-1, color)
	f.fillCircleHelper(x+r, y+r, r, 2, w-r-r-1, color)
}

func (f *Frame) FillTriangle(x0, y0, x1, y1, x2, y2 int, color uint16) {
	// Sort coordinates by Y order (y2 >= y1 >= y0).
	if y0 > y1 {
		y0, y1, x0, x1 = y1, y0, x1, x0
	}
	if y1 > y2 {
		y2, y1, x2, x1 = y1, y2, x1, x2
	}
	if y0 > y1 {
		y0, y1, x0, x1 = y1, y0, x1, x0
	}
	if y0 == y2 {
		a, b := x0, x0
		if x1 < a {
			a = x1
		} else if x1 > b {
			b = x1
		}
		if x2 < a {
			a = x2
		} else if x2 > b {
			b = x2
		}
		f.hline(a, y0, b-a+1, color)
		return
	}
	dx01, dy01 := x1-x0, y1-y0
	dx02, dy02 := x2-x0, y2-y0
	dx12, dy12 := x2-x1, y2-y1
	sa, sb := 0, 0
	last := y1 - 1
	if y1 == y2 {
		last = y1
	}
	y := y0
	for ; y <= last; y++ {
		a := x0 + sa/dy01
		b := x0 + sb/dy02
		sa += dx01
		sb += dx02
		if a > b {
			a, b = b, a
		}
		f.hline(a, y, b-a+1, color)
	}
	sa = dx12 * (y - y1)
	sb = dx02 * (y - y0)
	for ; y <= y2; y++ {
		a := x1 + sa/dy12
		b := x0 + sb/dy02
		sa += dx12
		sb += dx02
		if a > b {
			a, b = b, a
		}
		f.hline(a, y, b-a+1, color)
	}
}

// ReadPixel returns the RGB565 value the original's readPixel gave.
func (f *Frame) ReadPixel(x, y int) uint16 { return Color8to16(f.Pix[x+y*ScreenWidth]) }
