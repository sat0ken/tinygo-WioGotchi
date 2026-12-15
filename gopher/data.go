package gopher

// Types of the generated tables (sprites_data.go, font_data.go,
// creator_data.go, doticons_*.go). See tools/gendata.

type spriteEye struct{ x, y, w, h uint8 }

type gopherSprite struct {
	offset, count uint16
	eyes          [2]spriteEye
}

// run returns the i-th run of a sprite: its start (y*50+x) and packed
// length and palette index.
func (s *gopherSprite) run(i int) (uint16, uint16) {
	at := (int(s.offset) + i) * 2
	return gopherRuns[at], gopherRuns[at+1]
}

type glyph struct {
	code uint32
	rows [16]uint16
}

type dotIcon struct{ offset, count uint16 }

// Illustration names the menu and room pictures (tools/icons.json order).
type Illustration uint8

const (
	IllMeal Illustration = iota
	IllSnack
	IllClean
	IllPet
	IllPlay
	IllHeal
	IllVisit
	IllStatus
	IllMemory
	IllFriends
	IllSettings
	IllAngel
	IllPc
	IllSun
	IllMoon
	IllCloud
	IllHeart
	illustrationCount
)
