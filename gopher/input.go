// Package gopher holds the game: its rules, screens and drawing. It never
// imports machine, so it builds and tests on the host, in the browser and on
// the Wio Terminal alike.
//
// Ported from avocadoneko/WioGotchi (Gopher/*.h), function by function.
package gopher

// Elapsed reports whether span milliseconds (or seconds) have passed since at,
// with 32-bit wrap-around like the original's millis() arithmetic.
func Elapsed(now, at, span uint32) bool { return now-at >= span }

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clamp32(value, low, high int32) int32 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func b2u(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

// Button debounces one key (30 ms) and optionally repeats it while held.
type Button struct {
	raw, Stable, repeatArmed    bool
	changed, heldAt, repeatedAt uint32
}

// Update takes the key level and returns true on a press or a repeat.
func (b *Button) Update(down bool, now uint32, repeat bool) bool {
	if !repeat {
		b.repeatArmed = false
	}
	if down != b.raw {
		b.raw = down
		b.changed = now
	}
	if b.Stable != b.raw && Elapsed(now, b.changed, 30) {
		b.Stable = b.raw
		if b.Stable {
			b.heldAt = now
			b.repeatedAt = now
			b.repeatArmed = repeat
			return true
		}
		b.repeatArmed = false
	}
	if b.repeatArmed && b.Stable && b.raw && Elapsed(now, b.heldAt, 450) {
		period := uint32(160)
		if Elapsed(now, b.heldAt, 2000) {
			period = 70
		}
		if Elapsed(now, b.repeatedAt, period) {
			b.repeatedAt = now
			return true
		}
	}
	return false
}

// DisplayIdle turns the screen off after a minute without input.
type DisplayIdle struct {
	lastActivity              uint32
	Asleep, waitingForRelease bool
}

func (d *DisplayIdle) Begin(now uint32) {
	d.lastActivity = now
	d.Asleep = false
	d.waitingForRelease = false
}

func (d *DisplayIdle) Notify(now uint32) {
	d.lastActivity = now
	d.Asleep = false
}

// Update returns false while key presses should be ignored (asleep, or the
// press that woke the screen).
func (d *DisplayIdle) Update(now uint32, down, enabled bool) bool {
	if !enabled {
		d.Asleep = false
	}
	if d.waitingForRelease {
		d.lastActivity = now
		if !down {
			d.waitingForRelease = false
		}
		return false
	}
	if down {
		d.lastActivity = now
		if d.Asleep {
			d.Asleep = false
			d.waitingForRelease = true
			return false
		}
	}
	if enabled && Elapsed(now, d.lastActivity, 60000) {
		d.Asleep = true
	}
	return !d.Asleep
}
