package m5stack

import (
	"testing"

	"wiogotchi/gopher"
)

// run drives Keys and a gopher.Button per key like Game.input does, with the
// game reading keys every step ms, and returns the presses the game saw.
func run(t *testing.T, step uint32, script func(ms uint32) (a, b, c bool), until uint32, repeat bool) []int {
	t.Helper()
	var k Keys
	var buttons [keyCount]gopher.Button
	var seen []int
	for ms := uint32(1000); ms < 1000+until; ms += step {
		a, b, c := script(ms - 1000)
		k.Update(a, b, c, ms)
		for i := range buttons {
			if buttons[i].Update(k.Down(i, ms), ms, repeat && i < 4) {
				seen = append(seen, i)
			}
		}
	}
	return seen
}

func held(from, to uint32) func(uint32) bool {
	return func(ms uint32) bool { return ms >= from && ms < to }
}

func none(uint32) bool { return false }

func script(a, b, c func(uint32) bool) func(uint32) (bool, bool, bool) {
	return func(ms uint32) (bool, bool, bool) { return a(ms), b(ms), c(ms) }
}

func same(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestKeys(t *testing.T) {
	cases := []struct {
		name    string
		a, b, c func(uint32) bool
		want    []int
		repeat  bool
		untilMs uint32
	}{
		{"A tap is left", held(0, 120), none, none, []int{KeyLeft}, false, 1000},
		{"C tap is right", none, none, held(0, 120), []int{KeyRight}, false, 1000},
		{"B tap is confirm", none, held(0, 120), none, []int{KeyMiddle}, false, 1000},
		{"A hold is back, once", held(0, 1500), none, none, []int{KeyBack}, false, 2500},
		{"C hold is menu, once", none, none, held(0, 1500), []int{KeyMenu}, false, 2500},
		{"B+A is up", held(100, 300), held(0, 400), none, []int{KeyUp}, false, 1000},
		{"B+C is down", none, held(0, 400), held(100, 300), []int{KeyDown}, false, 1000},
		{"A then B is up too", held(0, 400), held(100, 300), none, []int{KeyUp}, false, 1000},
		{"two A taps are two lefts", func(ms uint32) bool { return ms < 200 || (ms >= 500 && ms < 700) }, none, none, []int{KeyLeft, KeyLeft}, false, 1500},
		{"A and C together do nothing", held(0, 300), none, held(0, 300), nil, false, 1000},
	}
	for _, step := range []uint32{5, 33, 80} {
		for _, tc := range cases {
			got := run(t, step, script(tc.a, tc.b, tc.c), tc.untilMs, tc.repeat)
			if !same(got, tc.want) {
				t.Errorf("%s (loop %d ms): got %v, want %v", tc.name, step, got, tc.want)
			}
		}
	}
}

func TestChordRepeats(t *testing.T) {
	// On the clock page the game repeats held directions; B+A held 2 s must
	// give one press then repeats.
	got := run(t, 10, script(held(100, 2100), held(0, 2200), none), 3000, true)
	if len(got) < 5 {
		t.Fatalf("got %d presses, want repeats", len(got))
	}
	for _, k := range got {
		if k != KeyUp {
			t.Fatalf("got %v", got)
		}
	}
}
