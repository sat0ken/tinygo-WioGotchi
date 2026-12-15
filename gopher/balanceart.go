package gopher

// The balance game's board, sky and rotated gopher (BalanceArt.h).

type balancePoint struct{ x, y int }

type balanceSurface struct{ cosine, sine, player float32 }

func newBalanceSurface(tilt, control float32) balanceSurface {
	tilt = fmaxf(-1, fminf(1, tilt))
	return balanceSurface{cosf(tilt * 0.30), sinf(tilt * 0.30), fmaxf(-1, fminf(1, control)) * 50}
}

func (s *balanceSurface) point(x, y float32) balancePoint {
	return balancePoint{lroundf(160 + x*s.cosine - y*s.sine), lroundf(174 + x*s.sine + y*s.cosine)}
}

var rainbowColors = [7]uint16{rgb(255, 151, 183), rgb(255, 185, 136), rgb(255, 220, 110),
	rgb(150, 218, 166), rgb(104, 190, 235), rgb(140, 158, 230), rgb(208, 168, 230)}

type rainbowPen struct {
	c     Rect
	limit int
}

func (p *rainbowPen) strip(x, y, width int, color uint16) {
	right := min(x+width, p.limit)
	if right > x {
		p.c.FillRect(x, y, right-x, 2, color)
	}
}

func balanceRainbow(c Rect, passed uint32) {
	if passed > 800 {
		passed = 800
	}
	limit := 32 + int(passed*256/800)
	p := rainbowPen{c, limit}
	// Adjacent filled bands share their ellipse edges, with no outline.
	for y := 52; y < 146; y += 2 {
		for band := 0; band < 7; band++ {
			dy, rx, ry := float32(145-y), float32(128-band*5), float32(94-band*5)
			if dy >= ry {
				continue
			}
			outer := int(rx*sqrtf(1-dy*dy/(ry*ry))/2) * 2
			rx -= 5
			ry -= 5
			inner := 0
			if dy < ry {
				inner = int(rx*sqrtf(1-dy*dy/(ry*ry))/2) * 2
			}
			p.strip(160-outer, y, outer-inner, rainbowColors[band])
			p.strip(160+inner, y, outer-inner, rainbowColors[band])
		}
	}
}

func balanceNightSky(c Rect, frame uint32, cleared bool, passed uint32) {
	c.FillRect(0, 0, 320, 212, rgb(16, 32, 68))
	var extra uint32
	if cleared {
		extra = min(passed, 800) * 32 / 800
	}
	// Fixed positions keep stars still as they brighten, without using game RNG.
	for i := uint32(0); i < 12+extra; i++ {
		x, y := 12+int(i*73%296), 48+int((i*47+i*i*13)%110)
		phase := (frame + i*11) % 40
		var color uint16
		switch {
		case phase < 12:
			color = White
		case phase < 26:
			color = rgb(255, 224, 155)
		default:
			color = rgb(143, 182, 222)
		}
		if cleared && i%5 == 0 && phase < 26 {
			c.FillRect(x, y-4, 2, 10, color)
			c.FillRect(x-4, y, 10, 2, color)
			c.FillRect(x, y, 2, 2, White)
		} else {
			c.FillRect(x, y, 2, 2, color)
		}
	}
}

// balanceSprite is a small RGB332 tile, so nearest-neighbor rotation keeps
// the reviewed pixels without a second full-screen buffer. Zero is
// transparent.
type balanceSprite struct{ pixels [50 * 50]uint8 }

func (b *balanceSprite) FillRect(x, y, w, h int, color uint16) {
	packed := Color16to8(color)
	for yy := max(y, 0); yy < y+h && yy < 50; yy++ {
		for xx := max(x, 0); xx < x+w && xx < 50; xx++ {
			b.pixels[yy*50+xx] = packed
		}
	}
}

// balanceTile is reused every frame: a 2.5 KB local would go to the heap.
var balanceTile balanceSprite

func (s *balanceSurface) triangle(c Canvas, left, top, right, bottom float32, color uint16) {
	a, b, tip := s.point(left, top), s.point(right, top), s.point(0, bottom)
	c.FillTriangle(a.x, a.y, b.x, b.y, tip.x, tip.y, color)
}

func balanceArt(c Canvas, m *Model, tilt float32, frame, pose uint32, hop int, control float32, fallMs uint32) {
	surface := newBalanceSurface(tilt, control)
	surface.triangle(c, -110, 0, 110, 26, Ink)
	surface.triangle(c, -105, 2, 105, 22, Gold)
	tile := &balanceTile
	tile.pixels = [50 * 50]uint8{}
	// The actual last visible row defines the feet, including the happy pose.
	row := uint32(0)
	if m.Pet.Stage != StageBaby {
		row = 1 + uint32(m.Pet.Form)%8
	}
	sprite := &gopherSprites[row*4+pose%4]
	last, _ := sprite.run(int(sprite.count) - 1)
	bottom := int(last/50) + 1
	st := DefaultGopher
	st.PoseOverride = int(pose % 4)
	gopherArt(tile, 0, 0, 1, m.Pet.Stage, m.Pet.Form, uint32(m.Pet.Color), frame, st)
	// Half a pixel of overlap closes rounding gaps along a tilted support edge.
	left, top := surface.player-50, float32(-bottom*2-hop)+0.5
	fall := float32(min(fallMs, 600)) / 600
	if tilt < 0 {
		left += -90 * fall
	} else {
		left += 90 * fall
	}
	top += 180 * fall * fall
	corners := [4]balancePoint{surface.point(left, top), surface.point(left+100, top),
		surface.point(left, top+100), surface.point(left+100, top+100)}
	minX, minY, maxX, maxY := 319, 211, 0, 0
	for _, p := range corners {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
	}
	minX, minY = max(minX, 0), max(minY, 0)
	maxX, maxY = min(maxX, 319), min(maxY, 211)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx, dy := float32(x)+0.5-160, float32(y)+0.5-174
			sx := int(floorf((dx*surface.cosine + dy*surface.sine - left) / 2))
			sy := int(floorf((-dx*surface.sine + dy*surface.cosine - top) / 2))
			if sx < 0 || sx >= 50 || sy < 0 || sy >= 50 {
				continue
			}
			if px := tile.pixels[sy*50+sx]; px != 0 {
				c.DrawPixel(x, y, Color8to16(px))
			}
		}
	}
}
