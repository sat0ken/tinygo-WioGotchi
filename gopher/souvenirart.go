package gopher

// Treasure pictures (SouvenirSprites.h) and their screens (SouvenirArt.h).

var souvenirSprites = [SouvenirCount][16]string{
	{"", "", "         ggg", "      gggGGg", "    ggGGGLgg", "   gGGGLLGGg", "  gGGLLGGGGg", "  gGLLGGGGg", "  gLLGGGGg", "   lGGGgg", "   lggg", "   l", "", "", "", ""},
	{"", "", "", "", "", "      bbbb", "    bbSSSbb", "   bSHHHSSSb", "  bSHHSSSSSSb", "  bSSSSSSDDDb", "   bDDDDDDDb", "    bbbbbbb", "", "", "", ""},
	{"     c", "     cCCc", "  c   cCCec", " cCc  cCCeec", " cCCc  cCCeec", " cCCec  cCCeec", " cCCeCc cCCeec", "  cCCeCccCCeec", "  cCCeCCCCCeec", "   cCCCCCCCeec", "    cCCCCCCec", "     cCCCCcc", "      cCCcc", "      cCCc", "       cc", ""},
	{"", "       l", "      ll", "    lllllll", "  llaaaaaaall", " laaaaaaaaaaal", " lllllllllllll", "   lYYYYYYYl", "   lYYYYYYYl", "    lYYYYYl", "    lYYYYYl", "     lYYYl", "      lYl", "       l", "", ""},
	{"", "", "", "", "      ppp", "     pPPHp", "    pPPHHp", "     pPPp", "      pp", "", "", "", "", "", "", ""},
	{"", "", "    bbbbbbbb", "   bSHHHHSSSb", "   bSSSSSSSSb", "    bbbbbbbb", "      bSHb", "     bDDSSb", "      bSHb", "     bDDSSb", "      bSHb", "     bDDSSb", "      bSHb", "       bDb", "        b", ""},
	{"", "", "", "     ppppp", "   ppHHHHHpp", "  pHPHPHPHPHp", "  pPHPHPHPHPp", "  pPPHPHPHPPp", "   pPPHPHPPp", "    pPPHPPp", "    pPPPPPp", "     ppppp", "", "", "", ""},
	{"", "     uuuuuu", "    uvvvvvuu", "   uvUUvUUUUu", "  uvUUUvvUUUUu", "  uUUUUvUUUUUu", "   uUUUvuUUUu", "    uUUvuUUu", "     uUvUUu", "      uvUu", "       uu", "", "", "", "", ""},
	{"       o", "   o   o   o", "   oO oOo Oo", " o OOoOOOoOO o", "  oOOOOOOOOOo", "   oOOOLOOOo", "oOOOOOOLLOOOOOo", " oOOOOOLLOOOOo", "   ooOOLLOoo", "    oOOLLOo", "   ooo l ooo", "       l", "", "", "", ""},
	{"", "   gggggggggg", "  gGGGGGGGGGGg", "  gGLLGGGLLGGg", "  gGLbbbbbGLGg", "  gGLbDDDbGLGg", "  gGLbbbbbGLGg", "  gGLLGLGLLGGg", "  gGGGGLGbbGGg", "  gGbbGLGbbGGg", "  gGbbGLLLGGGg", "  gGGGGGGGGGGg", "   gggggggggg", "    Y Y Y Y", "    l l l l", ""},
	{"", "       gg", "    ggGgGgg", "   gGGGgGGGg", "    ggGggGg", "    rrr rrr", "   rRvRrRvRr", "   rRRRrRRRr", "    rrrRrrr", "   rRvRrRvRr", "   rRRRrRRRr", "    rrRvRrr", "     rRRRr", "      rrr", "", ""},
	{"", "", "     p  p", "     pppp", "      YY", "     lYYl", "    lYYYYl", "    lYHYYl", "   lYHYYYYl", "   lYYYYYYl", "  lYYYYYYYYl", "  llllllllll", "      YY", "", "", ""},
}

func souvenirColor(pixel byte) uint16 {
	switch pixel {
	case 'b':
		return rgb(63, 105, 148)
	case 'S':
		return rgb(164, 203, 224)
	case 'D':
		return rgb(112, 157, 181)
	case 'H':
		return White
	case 'g':
		return rgb(57, 133, 88)
	case 'G':
		return rgb(126, 192, 102)
	case 'L':
		return rgb(220, 224, 131)
	case 'l':
		return rgb(133, 101, 79)
	case 'a':
		return rgb(186, 137, 91)
	case 'Y':
		return rgb(250, 201, 103)
	case 'p':
		return rgb(208, 126, 153)
	case 'P':
		return rgb(251, 184, 204)
	case 'T':
		return rgb(110, 220, 216)
	case 'o':
		return rgb(171, 100, 70)
	case 'O':
		return rgb(247, 150, 86)
	case 'r':
		return rgb(137, 32, 84)
	case 'R':
		return rgb(238, 48, 106)
	case 'v':
		return rgb(255, 135, 181)
	case 'u':
		return rgb(136, 24, 40)
	case 'U':
		return rgb(232, 36, 52)
	case 'c':
		return rgb(176, 41, 32)
	case 'C':
		return rgb(248, 66, 40)
	case 'e':
		return rgb(255, 139, 80)
	}
	return 0
}

// souvenirItemArt draws a 16×16 treasure at size; a non-zero tint replaces
// every color (for outlines).
func souvenirItemArt(c Rect, kind uint32, x, y, size int, tint uint16) {
	for yy := 0; yy < 16; yy++ {
		row := souvenirSprites[kind%SouvenirCount][yy]
		for xx := 0; xx < len(row); xx++ {
			if row[xx] == ' ' {
				continue
			}
			left, top := xx*size/16, yy*size/16
			color := tint
			if color == 0 {
				color = souvenirColor(row[xx])
			}
			c.FillRect(x+left, y+top, (xx+1)*size/16-left, (yy+1)*size/16-top, color)
		}
	}
}

func windowsill(c Canvas, collection *Souvenirs, selected int) {
	for slot := 0; slot < 3; slot++ {
		x := 22 + slot*24
		if slot == selected {
			c.FillRoundRect(x-1, 94, 19, 17, 3, Selected)
		}
		if collection.Displayed[slot] != NoSouvenir {
			souvenirItemArt(c, uint32(collection.Displayed[slot]), x, 96, 16, 0)
		}
	}
	if selected >= 0 {
		x := 30 + selected*24
		c.FillTriangle(x, 117, x-4, 123, x+4, 123, Blue)
	}
}

func (r *renderer) inventory(c *SceneCanvas, collection *Souvenirs, selected uint32) {
	c.FillRect(0, 0, 320, 212, Paper)
	title(c, "おたから")
	known := collection.kinds()
	text(c, r.f().u(known).s("/").u(SouvenirCount).str(), 270, 6, White, 320, 1)
	for i := 0; i < SouvenirCount; i++ {
		kind := uint32(SouvenirOrder[i])
		x, y := 8+(i%4)*78, 34+(i/4)*47
		c.FillRoundRect(x, y, 70, 43, 4, pick(kind == selected, Selected, Panel))
		if collection.Counts[kind] != 0 {
			souvenirItemArt(c, kind, x+21, y+2, 26, 0)
			count := r.f().u(uint32(collection.Counts[kind])).s("こ").str()
			text(c, count, x+66-textWidth(count), y+26, Ink, x+70, 1)
		} else {
			text(c, "？", x+28, y+12, rgb(112, 151, 181), 320, 1)
		}
	}
	name := uint32(NoSouvenir)
	if collection.Counts[selected] != 0 {
		name = selected
	}
	textInk(c, souvenirName(name), 12, 184)
	textInk(c, r.f().u(uint32(collection.Counts[selected])).s("こ もってる").str(), 183, 184)
	middle := ""
	if collection.Counts[selected] != 0 {
		middle = "かざる"
	}
	controls(c, "もどる", middle, "へや", -1)
}

func (r *renderer) found(c Canvas, kind uint32, center, top int) {
	message := r.f().s(souvenirName(kind)).s(" GET！").str()
	width := textWidth(message)
	x := clamp(center-width/2, 4, 316-width)
	y := top - 60
	if y < 28 {
		y = 28
	}
	itemX, itemY := clamp(center-15, 4, 286), y+20
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				text(c, message, x+dx, y+dy, Ink, 320, 1)
				souvenirItemArt(c, kind, itemX+dx, itemY+dy, 30, Ink)
			}
		}
	}
	text(c, message, x, y, White, 320, 1)
	souvenirItemArt(c, kind, itemX, itemY, 30, 0)
}

func placement(c *SceneCanvas, collection *Souvenirs, kind uint32, selected int, remove bool) {
	c.FillRoundRect(105, 40, 202, 61, 6, Panel)
	souvenirItemArt(c, kind, 115, 50, 36, 0)
	textInk(c, souvenirName(kind), 164, 48)
	c.FillRoundRect(159, 70, 53, 23, 3, pick(remove, Paper, Selected))
	textInk(c, "おく", 171, 73)
	if collection.Displayed[selected] != NoSouvenir {
		c.FillRoundRect(218, 70, 81, 23, 3, pick(remove, Selected, Paper))
		textInk(c, "はずす", 237, 73)
	}
	middle := ""
	if collection.Counts[kind] > 0 {
		middle = "おく"
		if remove {
			middle = "はずす"
		}
	}
	controls(c, "もどる", middle, "", -1)
}
