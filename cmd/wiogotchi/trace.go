//go:build wioterminal && trace

package main

import (
	"time"

	"wiogotchi/gopher"
)

// Built with -tags trace: wait 10 s, then print each step of the loop on the USB serial port,
// at most once a second per step, so a stuck board shows where it stopped.
func init() {
	// Give time to open the serial monitor after flashing or a reset.
	for i := 10; i > 0; i-- {
		println("trace: starting in", i)
		time.Sleep(time.Second)
	}
	start := time.Now()
	setup := true
	var last uint32
	show := true // until the first "loop"
	passes := 0
	gopher.Trace = func(step string) {
		ms := uint32(time.Since(start) / time.Millisecond)
		if setup {
			// Start-up: print every step.
			setup = step != "setup done"
		} else if step == "loop" {
			// Loop: print one whole pass per second, starting at "input".
			// The first three passes are printed in full.
			passes++
			show = passes <= 3 || ms-last >= 1000
			if !show {
				return
			}
			last = ms
		} else if !show {
			return
		}
		println(ms, step)
		// Let the USB port send the line before going on, so a crash or a
		// lock-up right after cannot swallow it.
		time.Sleep(20 * time.Millisecond)
	}
}
