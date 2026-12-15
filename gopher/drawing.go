package gopher

// Shared drawing (Drawing.h), the gopher and small props (Art.h) and the sky
// (Sky.h).

// Rect is the part of a canvas most pictures need. The original's helper
// canvases (clips, scalers) only provide fillRect, and so do these.
type Rect interface {
	FillRect(x, y, w, h int, color uint16)
}

func rgb(r, g, b int) uint16 { return uint16(((r >> 3) << 11) | ((g >> 2) << 5) | (b >> 3)) }

// Keep the light-blue surfaces distinct after the display's RGB332 conversion.
var (
	Ink      = rgb(39, 66, 84)
	Paper    = rgb(216, 240, 255)
	Pink     = rgb(241, 151, 164)
	Blue     = rgb(94, 169, 207)
	Gold     = rgb(250, 201, 103)
	Panel    = rgb(184, 216, 255)
	Selected = rgb(144, 184, 240)
	White    = rgb(255, 255, 255)
)

// SceneCanvas leaves the upper 28 pixels for guides beneath the three
// physical buttons.
type SceneCanvas struct{ Canvas Canvas }

func (s *SceneCanvas) DrawPixel(x, y int, color uint16) { s.Canvas.DrawPixel(x, y+28, color) }
func (s *SceneCanvas) FillRect(x, y, w, h int, color uint16) {
	s.Canvas.FillRect(x, y+28, w, h, color)
}
func (s *SceneCanvas) FillCircle(x, y, r int, color uint16) { s.Canvas.FillCircle(x, y+28, r, color) }
func (s *SceneCanvas) FillRoundRect(x, y, w, h, r int, color uint16) {
	s.Canvas.FillRoundRect(x, y+28, w, h, r, color)
}
func (s *SceneCanvas) FillTriangle(ax, ay, bx, by, cx, cy int, color uint16) {
	s.Canvas.FillTriangle(ax, ay+28, bx, by+28, cx, cy+28, color)
}

// nextCodepoint decodes one UTF-8 sequence the way the original did (two- and
// three-byte forms only).
func nextCodepoint(s string, i int) (uint32, int) {
	cp := uint32(s[i])
	i++
	if cp >= 0xe0 && cp < 0xf0 && i+1 < len(s) {
		cp = (cp&15)<<12 | uint32(s[i]&63)<<6 | uint32(s[i+1]&63)
		return cp, i + 2
	}
	if cp >= 0xc0 && cp < 0xe0 && i < len(s) {
		cp = (cp&31)<<6 | uint32(s[i]&63)
		return cp, i + 1
	}
	return cp, i
}

func textWidth(value string) int {
	width := 0
	for i := 0; i < len(value); {
		var cp uint32
		cp, i = nextCodepoint(value, i)
		if cp < 256 {
			width += 8
		} else {
			width += 14
		}
	}
	return width
}

func findGlyph(cp uint32) *glyph {
	for i := range glyphs {
		if glyphs[i].code == cp {
			return &glyphs[i]
		}
	}
	return nil
}

// text draws a string with the bitmap font. limit is the right edge; scale
// enlarges each dot.
func text(c Pixel, value string, x, y int, color uint16, limit, scale int) {
	for i := 0; i < len(value); {
		var cp uint32
		cp, i = nextCodepoint(value, i)
		advance := 14
		if cp < 256 {
			advance = 8
		}
		if x+14*scale > limit {
			break
		}
		if g := findGlyph(cp); g != nil {
			for yy := 0; yy < 16; yy++ {
				for xx := 0; xx < 14; xx++ {
					if g.rows[yy]&(1<<(13-xx)) == 0 {
						continue
					}
					if scale == 1 {
						c.DrawPixel(x+xx, y+yy, color)
					} else {
						c.FillRect(x+xx*scale, y+yy*scale, scale, scale, color)
					}
					if cp < 256 && advance < xx+2 {
						advance = xx + 2
					}
				}
			}
		}
		x += advance * scale
	}
}

// textInk is text with the original's default arguments.
func textInk(c Pixel, value string, x, y int) { text(c, value, x, y, Ink, 320, 1) }

func title(c Pixel, label string) {
	c.FillRect(0, 0, 320, 28, Blue)
	text(c, label, 12, 6, White, 320, 1)
}

// controls draws the three keycaps that follow the actual top buttons, left
// to right. An empty label hides its key.
func controls(scene *SceneCanvas, left, middle, right string, selected int) {
	c := scene.Canvas
	labels := [3]string{left, middle, right}
	c.FillRect(0, 0, 320, 28, Paper)
	for i := 0; i < 3; i++ {
		x := 3 + i*66
		if labels[i] == "" {
			continue
		}
		c.FillRoundRect(x, 2, 63, 23, 4, Ink)
		face, ink := Panel, Ink
		if i == selected {
			face, ink = Blue, White
		}
		c.FillRoundRect(x+1, 3, 61, 19, 3, face)
		c.FillRect(x+6, 4, 51, 1, White)
		text(c, labels[i], x+(63-textWidth(labels[i]))/2, 5, ink, x+62, 1)
	}
}

func controlsDefault(scene *SceneCanvas) { controls(scene, "もどる", "きめる", "へや", -1) }

func dotPicture(c Rect, ill Illustration, x, y, size int, filled bool) {
	if int(ill) >= len(dotIcons) {
		return
	}
	image := dotIcons[ill]
	for i := 0; i < int(image.count); i++ {
		at := (int(image.offset) + i) * 3
		r0, r1, r2 := int(dotIconRuns[at]), int(dotIconRuns[at+1]), dotIconRuns[at+2]
		px, py := r0&31, r0>>5
		left, top := px*size/32, py*size/32
		width, height := (px+r1)*size/32-left, (py+1)*size/32-top
		color := r2
		if ill == IllCloud {
			color = White
		}
		if !filled {
			color = rgb(205, 202, 187)
		}
		if width != 0 && height != 0 {
			c.FillRect(x+left, y+top, width, height, color)
		}
	}
}

func picture(c Rect, ill Illustration, x, y, size int, filled bool) {
	switch ill {
	case IllClean:
		mopArt(c, x, y, size, filled)
	case IllHeal:
		flySwatter(c, x, y, size, filled)
	case IllPc:
		desktopPc(c, x, y, size, filled)
	default:
		dotPicture(c, ill, x, y, size, filled)
	}
}

func icon(c Canvas, kind uint32, x, y int, filled bool, size int) {
	switch kind {
	case CreditsItem:
		copyrightIcon(c, x, y, size, filled)
	case AdminItem:
		picture(c, IllPc, x, y, size, filled)
	case SouvenirItem:
		souvenirItemArt(c, 0, x, y, size, 0)
	default:
		picture(c, Illustration(kind%MenuCount), x, y, size, filled)
	}
}

type iconHalfCanvas struct {
	canvas Rect
	right  int
}

func (h *iconHalfCanvas) FillRect(x, y, w, hh int, color uint16) {
	end := x + w
	if end > h.right {
		end = h.right
	}
	if end > x {
		h.canvas.FillRect(x, y, end-x, hh, color)
	}
}

func statusIcon(c Rect, item Illustration, x, y int, fill uint32) {
	picture(c, item, x, y, 22, fill == 2)
	if fill == 1 {
		half := iconHalfCanvas{c, x + 11}
		dotPicture(&half, item, x, y, 22, true)
	}
}

// Gopher.

var posePeriods = [9]uint32{56, 72, 48, 36, 80, 90, 64, 84, 40}

// gopherPose picks a sprite cell. Sprite cells share a foot baseline. Eyes
// are a separate code-drawn layer so every pose keeps the original
// reference's low, parallel gaze.
func gopherPose(row, frame uint32, sleeping, pleased, weak bool) uint32 {
	if sleeping {
		return 3
	}
	if pleased {
		return 2
	}
	if weak {
		return 0
	}
	period := posePeriods[row%9]
	if frame%period >= period*3/4 {
		return 1
	}
	return 0
}

func gopherRow(stage Stage, form Form) uint32 {
	if stage == StageAngel {
		return 9
	}
	if stage == StageBaby {
		return 0
	}
	return 1 + uint32(form)%8
}

func sickSpritePose(row uint32) uint32 {
	if row == 2 || row == 5 || row == 6 {
		return 3
	}
	return 0
}

var gopherBodies = [6]uint16{rgb(100, 180, 211), rgb(251, 214, 108), rgb(239, 157, 183), rgb(238, 165, 108), rgb(152, 194, 146), rgb(185, 165, 213)}

func shade(value uint16, percent int) uint16 {
	return rgb(int((value>>11)&31)*255/31*percent/100, int((value>>5)&63)*255/63*percent/100, int(value&31)*255/31*percent/100)
}

func lighten(value uint16) uint16 {
	return rgb((int((value>>11)&31)*255/31+255)/2, (int((value>>5)&63)*255/63+255)/2, (int(value&31)*255/31+255)/2)
}

// GopherStyle holds gopherArt's optional arguments, with the original's
// defaults in DefaultGopher.
type GopherStyle struct {
	Sleeping, Happy, Weak, Lying bool
	PoseOverride                 int
	Mirrored, Sick, HandsUp      bool
}

var DefaultGopher = GopherStyle{PoseOverride: -1}

// gopherPainter draws one sprite pixel at the sprite's scale and pose. It is
// a package variable (gopherArt is never re-entered) so that drawing a gopher
// allocates nothing.
type gopherPainter struct {
	canvas                Rect
	x, y, scale           int
	sick, lying, mirrored bool
	palette               [17]uint16
}

var painter gopherPainter

func (p *gopherPainter) pixel(xx, yy int, ink uint16) {
	if p.sick && yy >= 44 {
		yy -= 3 // Bend the feet forward, preserving the head and round eyes.
	}
	if p.lying {
		p.canvas.FillRect(p.x+yy*p.scale, p.y+(49-xx)*p.scale, p.scale, p.scale, ink)
	} else if p.mirrored {
		p.canvas.FillRect(p.x+(49-xx)*p.scale, p.y+yy*p.scale, p.scale, p.scale, ink)
	} else {
		p.canvas.FillRect(p.x+xx*p.scale, p.y+yy*p.scale, p.scale, p.scale, ink)
	}
}

func gopherArt(canvas Rect, x, y, scale int, stage Stage, form Form, color, frame uint32, st GopherStyle) {
	body := gopherBodies[color%6]
	if st.Weak {
		body = shade(body, 80)
	}
	if st.Sick {
		body = rgb((int((body>>11)&31)*255/31*2+154)/3, (int((body>>5)&63)*255/63*2+170)/3, (int(body&31)*255/31*2+186)/3)
	}
	// RGB332 needs blue >= 64 to retain a blue channel; a darker navy becomes
	// green on the memory-saving 8-bit framebuffer.
	p := &painter
	*p = gopherPainter{canvas: canvas, x: x, y: y, scale: scale, sick: st.Sick, lying: st.Lying, mirrored: st.Mirrored}
	p.palette = [17]uint16{0, rgb(8, 37, 85), body, lighten(body), shade(body, 76), White,
		rgb(224, 205, 190), rgb(155, 169, 176), rgb(241, 127, 159), rgb(244, 216, 99), rgb(244, 67, 66),
		rgb(242, 157, 57), rgb(157, 111, 57), rgb(81, 60, 44), rgb(23, 62, 101), rgb(222, 235, 240), White}
	row := gopherRow(stage, form)
	if st.Sick {
		p.palette[5] = rgb(235, 240, 248)
		p.palette[8] = rgb(193, 171, 178)
	}
	if row == 9 {
		p.palette[2] = rgb(220, 236, 248)
		p.palette[3] = rgb(242, 248, 255)
		p.palette[4] = rgb(188, 211, 233)
	}
	var pose uint32
	switch {
	case st.HandsUp:
		pose = 0
	case st.Sick:
		pose = sickSpritePose(row)
	case st.PoseOverride >= 0:
		pose = uint32(st.PoseOverride) % 4
	case row == 9:
		pose = (frame / 14) % 4
	default:
		pose = gopherPose(row, frame, st.Sleeping, st.Happy, st.Weak)
	}
	sprite := &gopherSprites[row*4+pose]
	for i := 0; i < int(sprite.count); i++ {
		at16, packed16 := sprite.run(i)
		at := int(at16)
		xx, yy := at%50, at/50
		packed := uint32(packed16)
		length := int(packed >> 5)
		ink := p.palette[packed&31]
		switch {
		case st.HandsUp:
			for step := 0; step < length; step++ {
				if value := raisedHandsPixel(row, xx+step, yy, uint8(packed&31)); value != 0 {
					p.pixel(xx+step, yy, p.palette[value])
				}
			}
		case st.Sick:
			for step := 0; step < length; step++ {
				shaded := ink
				for e := 0; e < 2; e++ {
					eye := &sprite.eyes[e]
					if eye.w != 0 && xx+step >= int(eye.x) && xx+step < int(eye.x)+int(eye.w) && yy >= int(eye.y) &&
						yy < int(eye.y)+int(eye.h)*3/5 && packed&31 == 5 {
						shaded = p.palette[3]
					}
				}
				p.pixel(xx+step, yy, shaded)
			}
		case st.Lying:
			canvas.FillRect(x+yy*scale, y+(50-xx-length)*scale, scale, length*scale, ink)
		case st.Mirrored:
			canvas.FillRect(x+(50-xx-length)*scale, y+yy*scale, length*scale, scale, ink)
		default:
			canvas.FillRect(x+xx*scale, y+yy*scale, length*scale, scale, ink)
		}
	}
	for i := 0; i < 2; i++ {
		eye := &sprite.eyes[i]
		if eye.w == 0 {
			continue
		}
		f := 7
		if st.Sick {
			f = 8
		}
		cx, cy := int(eye.x)+int(eye.w)/2, int(eye.y)+int(eye.h)*f/10
		if (pose == 2 || st.HandsUp) && row != 3 {
			// Short curved arches, with the outer corner slightly raised.
			sign := 1
			if i != 0 {
				sign = -1
			}
			p.pixel(cx-2*sign, cy, p.palette[1])
			p.pixel(cx-sign, cy-1, p.palette[1])
			p.pixel(cx, cy-1, p.palette[1])
			p.pixel(cx+sign, cy, p.palette[1])
			p.pixel(cx+sign, cy+1, p.palette[1])
		} else {
			// Each pupil stays centered in its own white, with a small outward bias.
			diameter := 3
			if eye.w >= 13 && !st.Sick {
				diameter = 4
			}
			left := cx - diameter/2
			if i != 0 {
				left++
			}
			for yy := 0; yy < diameter; yy++ {
				for xx := 0; xx < diameter; xx++ {
					dx, dy := xx*2-diameter+1, yy*2-diameter+1
					if dx*dx+dy*dy <= diameter*diameter {
						p.pixel(left+xx, cy-1+yy, p.palette[14])
					}
				}
			}
		}
	}
	if st.HandsUp {
		raisedPalms(row, p)
	}
}

func bedArt(c Rect, x, y int, night bool, width, height int) {
	extra := width - 106
	wood, quilt := rgb(192, 151, 119), rgb(153, 213, 240)
	if night {
		wood, quilt = rgb(112, 126, 148), rgb(99, 151, 181)
	}
	rect := func(xx, yy, w, h int, color uint16) {
		c.FillRect(x+xx, y+yy*height/52, w, (yy+h)*height/52-yy*height/52, color)
	}
	rect(0, 0, 8, 46, Ink)
	rect(2, 3, 4, 38, wood)
	rect(8, 14, 96+extra, 25, Ink)
	rect(10, 16, 90+extra, 19, Paper)
	rect(14, 18, 26, 13, Ink)
	rect(16, 19, 22, 10, White)
	rect(47, 17, 53+extra, 19, quilt)
	rect(47, 17, 4, 19, White)
	for px := 59; px < 96+extra; px += 15 {
		rect(px, 22, 3, 3, Panel)
	}
	rect(7, 36, 99+extra, 8, Ink)
	rect(9, 38, 95+extra, 3, wood)
	rect(99+extra, 9, 7, 37, Ink)
	rect(101+extra, 12, 3, 28, wood)
	rect(13, 44, 6, 8, Ink)
	rect(91+extra, 44, 6, 8, Ink)
}

func sleepingZs(c Rect, x, y int, frame uint32, night bool) {
	for i := uint32(0); i < 3; i++ {
		age := (frame%60 + 60 - i*20) % 60
		if age >= 50 {
			continue
		}
		scale := 2
		if age < 20 {
			scale = 1
		}
		xx, yy := x+int(age)*2/5, y-int(age)*3/5
		var color uint16
		switch {
		case age < 20:
			color = Ink
			if night {
				color = White
			}
		case age < 36:
			color = Blue
			if night {
				color = Paper
			}
		default:
			color = rgb(133, 175, 205)
			if night {
				color = rgb(145, 183, 221)
			}
		}
		c.FillRect(xx, yy, 5*scale, scale, color)
		for row := 1; row < 4; row++ {
			c.FillRect(xx+(4-row)*scale, yy+row*scale, scale, scale, color)
		}
		c.FillRect(xx, yy+4*scale, 5*scale, scale, color)
	}
}

func sicknessEffects(c Rect, center, top, scale int, frame uint32) {
	faint, drop := rgb(145, 171, 206), rgb(100, 162, 216)
	for i := 0; i < 3; i++ {
		y := top - 16 + int((frame+uint32(i)*7)%36)/6
		c.FillRect(center-9+i*7, y, 2, 7, faint)
	}
	x, y := center+17*scale, top+10+int(frame%32)/5
	c.FillRect(x+2, y, 2, 3, drop)
	c.FillRect(x, y+3, 6, 5, drop)
	c.FillRect(x+1, y+8, 4, 1, drop)
	c.FillRect(x+1, y+4, 1, 3, White)
}

func heart(c Rect, x, y int, color uint16, scale int) {
	c.FillRect(x+scale, y, 3*scale, scale, color)
	c.FillRect(x+5*scale, y, 3*scale, scale, color)
	c.FillRect(x, y+scale, 9*scale, 2*scale, color)
	c.FillRect(x+scale, y+3*scale, 7*scale, scale, color)
	c.FillRect(x+2*scale, y+4*scale, 5*scale, scale, color)
	c.FillRect(x+3*scale, y+5*scale, 3*scale, scale, color)
	c.FillRect(x+4*scale, y+6*scale, scale, scale, color)
}

// gridPen and scaledPen replace small drawing closures: a closure's context
// would be allocated on every call under TinyGo.
type gridPen struct {
	c          Rect
	x, y, unit int
}

func (p *gridPen) rect(xx, yy, w, h int, color uint16) {
	p.c.FillRect(p.x+xx*p.unit, p.y+yy*p.unit, w*p.unit, h*p.unit, color)
}

type scaledPen struct {
	c          Rect
	x, y, size int
	faded      bool
	fade       uint16
}

func (p *scaledPen) rect(xx, yy, w, h int, color uint16) {
	if p.faded {
		color = p.fade
	}
	scaled(p.c, p.x, p.y, p.size, xx, yy, w, h, color)
}

func bug(c Rect, x, y, scale int, frame uint32) {
	p := gridPen{c, x, y, scale}
	wing, body, eyes := rgb(153, 204, 238), rgb(91, 109, 133), rgb(241, 127, 159)
	flap := 0
	if (frame/3)%2 != 0 {
		flap = 3
	}
	p.rect(2, 8, 4, 1, Ink)
	p.rect(10, 8, 4, 1, Ink)
	p.rect(1, 11, 5, 1, Ink)
	p.rect(10, 11, 5, 1, Ink)
	p.rect(3, 14, 3, 1, Ink)
	p.rect(10, 14, 3, 1, Ink)
	p.rect(2, 1+flap, 4, 1, wing)
	p.rect(1, 2+flap, 6, 3, wing)
	p.rect(2, 5+flap, 5, 2, wing)
	p.rect(10, 1+flap, 4, 1, wing)
	p.rect(9, 2+flap, 6, 3, wing)
	p.rect(9, 5+flap, 5, 2, wing)
	p.rect(2, 2+flap, 3, 2, White)
	p.rect(10, 2+flap, 3, 2, White)
	p.rect(6, 6, 4, 8, Ink)
	p.rect(7, 8, 2, 5, body)
	p.rect(6, 9, 4, 1, body)
	p.rect(6, 12, 4, 1, body)
	p.rect(5, 4, 6, 5, Ink)
	p.rect(5, 5, 2, 3, eyes)
	p.rect(9, 5, 2, 3, eyes)
	p.rect(5, 5, 1, 1, White)
	p.rect(9, 5, 1, 1, White)
	p.rect(6, 2, 1, 2, Ink)
	p.rect(9, 2, 1, 2, Ink)
}

func poopArt(c Rect, x, bottom int) {
	edge, body, shadow, light := rgb(118, 61, 26), rgb(188, 118, 70), rgb(148, 83, 42), rgb(231, 165, 92)
	c.FillRect(x+7, bottom-14, 3, 2, edge)
	c.FillRect(x+5, bottom-12, 7, 2, edge)
	c.FillRect(x+3, bottom-10, 11, 3, edge)
	c.FillRect(x+1, bottom-7, 15, 2, edge)
	c.FillRect(x, bottom-5, 18, 4, edge)
	c.FillRect(x+2, bottom-1, 14, 1, edge)
	c.FillRect(x+7, bottom-13, 2, 1, light)
	c.FillRect(x+6, bottom-11, 5, 1, body)
	c.FillRect(x+4, bottom-9, 9, 2, body)
	c.FillRect(x+2, bottom-6, 13, 1, body)
	c.FillRect(x+1, bottom-4, 16, 2, body)
	c.FillRect(x+3, bottom-2, 12, 1, shadow)
	c.FillRect(x+5, bottom-9, 5, 1, light)
	c.FillRect(x+2, bottom-4, 3, 1, light)
}

// scaled draws (xx,yy,w,h) of a 32-unit design at size.
func scaled(c Rect, x, y, size, xx, yy, w, h int, color uint16) {
	c.FillRect(x+xx*size/32, y+yy*size/32, (xx+w)*size/32-xx*size/32, (yy+h)*size/32-yy*size/32, color)
}

func pick(cond bool, a, b uint16) uint16 {
	if cond {
		return a
	}
	return b
}

func mopArt(c Rect, x, y, size int, filled bool) {
	edge := pick(filled, Ink, rgb(157, 179, 194))
	p := scaledPen{c, x, y, size, false, 0}
	p.rect(21, 2, 5, 4, edge)
	p.rect(19, 6, 5, 4, edge)
	p.rect(17, 10, 5, 4, edge)
	p.rect(15, 14, 5, 4, edge)
	p.rect(13, 18, 5, 6, edge)
	handle := pick(filled, Blue, rgb(194, 215, 225))
	p.rect(22, 3, 2, 3, handle)
	p.rect(20, 7, 2, 3, handle)
	p.rect(18, 11, 2, 3, handle)
	p.rect(16, 15, 2, 3, handle)
	p.rect(14, 19, 2, 5, handle)
	p.rect(5, 23, 22, 4, edge)
	p.rect(7, 24, 18, 2, handle)
	p.rect(4, 27, 24, 3, edge)
	p.rect(6, 30, 20, 2, edge)
	p.rect(5, 27, 22, 2, pick(filled, White, Paper))
	p.rect(7, 29, 18, 2, pick(filled, White, Paper))
	for strand := 8; strand < 26; strand += 4 {
		p.rect(strand, 27, 1, 4, pick(filled, rgb(153, 213, 240), rgb(194, 215, 225)))
	}
}

func flySwatter(c Rect, x, y, size int, filled bool) {
	edge, mesh := pick(filled, Ink, rgb(205, 202, 187)), pick(filled, Blue, rgb(205, 202, 187))
	p := scaledPen{c, x, y, size, false, 0}
	p.rect(6, 1, 23, 18, edge)
	p.rect(8, 3, 19, 14, pick(filled, White, Paper))
	for xx := 11; xx < 27; xx += 5 {
		p.rect(xx, 3, 1, 14, mesh)
	}
	for yy := 6; yy < 17; yy += 5 {
		p.rect(8, yy, 19, 1, mesh)
	}
	p.rect(15, 19, 5, 3, edge)
	p.rect(14, 22, 7, 10, edge)
	p.rect(16, 23, 3, 6, pick(filled, Pink, Paper))
	p.rect(17, 30, 1, 1, pick(filled, White, Paper))
}

func desktopPc(c Rect, x, y, size int, filled bool) {
	p := scaledPen{c, x, y, size, !filled, rgb(157, 179, 194)}
	shell, shadow := rgb(255, 221, 120), rgb(215, 172, 77)
	p.rect(4, 5, 26, 18, Ink)
	p.rect(3, 3, 26, 19, Ink)
	p.rect(4, 4, 24, 17, shell)
	p.rect(4, 4, 24, 1, White)
	p.rect(28, 5, 1, 16, shadow)
	p.rect(5, 5, 22, 13, Ink)
	p.rect(6, 6, 20, 11, rgb(24, 58, 91))
	code := rgb(153, 218, 187)
	p.rect(8, 8, 7, 1, code)
	p.rect(9, 10, 11, 1, Paper)
	p.rect(10, 12, 6, 1, code)
	p.rect(8, 14, 5, 1, Gold)
	p.rect(15, 14, 1, 1, White)
	p.rect(23, 19, 3, 1, Ink)
	p.rect(25, 19, 1, 1, code)
	p.rect(14, 22, 4, 4, Ink)
	p.rect(15, 22, 2, 4, shadow)
	p.rect(10, 26, 12, 2, Ink)
	p.rect(11, 26, 10, 1, shell)
}

func copyrightIcon(c Canvas, x, y, size int, filled bool) {
	ink := pick(filled, Ink, rgb(205, 202, 187))
	c.FillCircle(x+size/2, y+size/2, 13*size/32, ink)
	c.FillCircle(x+size/2, y+size/2, 10*size/32, pick(filled, White, Paper))
	c.FillRect(x+11*size/32, y+10*size/32, 9*size/32, 3*size/32, ink)
	c.FillRect(x+9*size/32, y+12*size/32, 3*size/32, 8*size/32, ink)
	c.FillRect(x+11*size/32, y+20*size/32, 9*size/32, 3*size/32, ink)
}

// Sky.

type SkyPeriod uint8

const (
	SkyDay SkyPeriod = iota
	SkySunset
	SkyNight
)

func skyPeriod(hour uint32) SkyPeriod {
	hour %= 24
	if hour < 6 || hour >= 19 {
		return SkyNight
	}
	if hour >= 17 {
		return SkySunset
	}
	return SkyDay
}

var sunsetColors = [6]uint16{rgb(238, 118, 55), rgb(247, 145, 70), rgb(255, 165, 82),
	rgb(255, 187, 98), rgb(255, 205, 114), rgb(255, 230, 127)}

func sunsetSky(c Rect, x, y, width, height int) {
	for row := 0; row < 6; row++ {
		top, bottom := row*height/6, (row+1)*height/6
		c.FillRect(x, y+top, width, bottom-top, sunsetColors[row])
	}
}
