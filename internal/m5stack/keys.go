// Package m5stack is the M5Stack Basic / Gray side of the game: keys,
// sensors, LCD, storage, speaker, backlight and clock behind gopher.Platform.
//
// This file has no build tag so that the key mapping is tested on the host.
package m5stack

// The Wio Terminal has a 5-way switch and three buttons; the M5Stack has
// only buttons A, B and C under the screen. Keys turns the three into the
// eight keys of gopher.Platform.KeyDown:
//
//	A tap        left             A hold (0.6 s)  back   (もどる, left label)
//	C tap        right            C hold (0.6 s)  menu   (へや/メニュー, right label)
//	B tap        confirm (きめる)  B + A           up     (repeats while held)
//	                              B + C           down   (repeats while held)
//
// The labels the game draws at the top of the screen (left, middle, right)
// line up with A, B and C below it, and holding A or C does what the label
// above it says. A tap is only known when the button is let go, so it is sent
// then as a short press that the game is sure to see (Pulse).

// Indexes of gopher.Platform.KeyDown.
const (
	KeyLeft = iota
	KeyRight
	KeyUp
	KeyDown
	KeyPress // the 5-way switch press, which the game ignores
	KeyBack  // Wio button C
	KeyMiddle
	KeyMenu // Wio button A
	keyCount
)

// Buttons on the M5Stack, left to right.
const (
	ButtonA = iota
	ButtonB
	ButtonC
	buttonCount
)

const (
	debounceMs = 20
	// HoldMs is how long A or C must be held to mean back or menu.
	HoldMs = 600
	// A pulse is held until the game has read it down at least twice over
	// pulseMs, then up for as long, so its 30 ms debounce always sees it.
	pulseMs = 40
)

type button struct {
	raw, down      bool
	changed, since uint32
	// used is set once the press has meant something other than a tap
	// (a hold or a chord), so letting go sends nothing.
	used bool
}

// pulse is one key's queue of taps. A level (down for a pulse, up between
// pulses) lasts until the game has read it at least twice, the first and
// last read pulseMs apart.
type pulse struct {
	queued        uint8
	active        bool
	reads         uint8
	firstAt, last uint32
}

// seen reports whether the current level has been read long enough, and
// counts this read otherwise.
func (p *pulse) seen(now uint32) bool {
	if p.reads >= 2 && p.last-p.firstAt >= pulseMs {
		return true
	}
	if p.reads == 0 {
		p.firstAt = now
	}
	if p.reads < 255 {
		p.reads++
	}
	p.last = now
	return false
}

type Keys struct {
	buttons [buttonCount]button
	pulses  [keyCount]pulse
	chord   [keyCount]bool
}

// Update takes the raw levels of A, B and C (true = pressed) once per loop.
func (k *Keys) Update(a, b, c bool, now uint32) {
	levels := [buttonCount]bool{a, b, c}
	var released [buttonCount]bool
	for i := range k.buttons {
		btn := &k.buttons[i]
		if levels[i] != btn.raw {
			btn.raw = levels[i]
			btn.changed = now
		}
		if btn.down != btn.raw && now-btn.changed >= debounceMs {
			btn.down = btn.raw
			if btn.down {
				btn.since = now
				btn.used = false
			} else {
				released[i] = true
			}
		}
	}
	ba, bb, bc := &k.buttons[ButtonA], &k.buttons[ButtonB], &k.buttons[ButtonC]

	// Chords: B with A is up, B with C is down, for as long as both are held.
	k.chord[KeyUp] = bb.down && ba.down
	k.chord[KeyDown] = bb.down && bc.down
	if k.chord[KeyUp] {
		ba.used, bb.used = true, true
	}
	if k.chord[KeyDown] {
		bc.used, bb.used = true, true
	}
	if ba.down && bc.down {
		ba.used, bc.used = true, true
	}

	// Holds: A alone is back, C alone is menu, sent once when the time is up.
	if ba.down && !ba.used && now-ba.since >= HoldMs {
		ba.used = true
		k.push(KeyBack)
	}
	if bc.down && !bc.used && now-bc.since >= HoldMs {
		bc.used = true
		k.push(KeyMenu)
	}

	// Taps, on release.
	if released[ButtonA] && !ba.used {
		k.push(KeyLeft)
	}
	if released[ButtonC] && !bc.used {
		k.push(KeyRight)
	}
	if released[ButtonB] && !bb.used {
		k.push(KeyMiddle)
	}
}

func (k *Keys) push(key int) {
	if k.pulses[key].queued < 4 {
		k.pulses[key].queued++
	}
}

// Down is gopher.Platform.KeyDown: whether the game should see key i held.
func (k *Keys) Down(i int, now uint32) bool {
	if i < 0 || i >= keyCount {
		return false
	}
	if k.chord[i] {
		return true
	}
	p := &k.pulses[i]
	if p.active {
		if !p.seen(now) {
			return true
		}
		p.active, p.reads = false, 0
	}
	if p.queued == 0 || !p.seen(now) {
		return false
	}
	p.queued--
	p.active, p.reads = true, 0
	p.seen(now)
	return true
}

// Held reports whether button b is held now (debounced).
func (k *Keys) Held(b int) bool { return k.buttons[b].down }
