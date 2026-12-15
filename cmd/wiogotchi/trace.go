//go:build wioterminal && trace

package main

import (
	"time"

	"wiogotchi/gopher"
)

// Built with -tags trace: print each step of the loop on the USB serial port,
// at most once a second per step, so a stuck board shows where it stopped.
func init() {
	start := time.Now()
	var last [2]uint32
	gopher.Trace = func(step string) {
		ms := uint32(time.Since(start) / time.Millisecond)
		if step == "input" {
			if ms-last[0] < 1000 {
				return
			}
			last[0] = ms
			last[1] = ms
		} else if ms-last[1] > 50 && step != "setup done" && len(step) > 0 && last[1] != ms {
			// Steps of a loop pass print only during the pass that printed "input".
			return
		}
		println(ms, step)
	}
}
