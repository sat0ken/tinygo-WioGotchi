//go:build wioterminal && trace

package wio

import (
	"device/sam"
	"machine"
	"time"
)

// probeLCD runs in the trace build before the display driver starts. It checks
// the pieces the driver relies on, one by one, and prints what it finds, so a
// hang inside the driver can be narrowed down.
func probeLCD(spiErr error) {
	if spiErr != nil {
		println("probe: spi3 configure error:", spiErr.Error())
	} else {
		println("probe: spi3 configure ok")
	}
	bus := machine.SPI3.Bus
	println("probe: sercom7 ctrla", hex(bus.CTRLA.Get()), "ctrlb", hex(bus.CTRLB.Get()),
		"baud", hex(uint32(bus.BAUD.Get())), "intflag", hex(uint32(bus.INTFLAG.Get())),
		"syncbusy", hex(bus.SYNCBUSY.Get()))
	println("probe: mclk apbdmask", hex(sam.MCLK.APBDMASK.Get()), "gclk sercom7", hex(sam.GCLK.PCHCTRL[sam.PCHCTRL_GCLK_SERCOM7_CORE].Get()))

	// The driver waits with a busy loop on time.Now(); check that the clock moves.
	t0 := time.Now()
	n := 0
	for time.Since(t0) < 10*time.Millisecond && n < 20000000 {
		n++
	}
	println("probe: busy wait 10ms took", n, "loops, elapsed us", int(time.Since(t0)/time.Microsecond))

	// Send one byte the way the driver does, but give up instead of hanging.
	machine.LCD_SS_PIN.Configure(machine.PinConfig{Mode: machine.PinOutput})
	machine.LCD_SS_PIN.High()
	i := 0
	for ; i < 1000000 && !bus.INTFLAG.HasBits(sam.SERCOM_SPIM_INTFLAG_DRE); i++ {
	}
	if i == 1000000 {
		println("probe: DRE never set (SPI not running)")
	} else {
		bus.DATA.Set(0)
		j := 0
		for ; j < 1000000 && !bus.INTFLAG.HasBits(sam.SERCOM_SPIM_INTFLAG_TXC); j++ {
		}
		println("probe: one byte sent, DRE wait", i, "TXC wait", j)
		bus.DATA.Get()
	}
	println("probe: intflag after", hex(uint32(bus.INTFLAG.Get())))
}

func hex(v uint32) string {
	const digits = "0123456789abcdef"
	var b [10]byte
	b[0], b[1] = '0', 'x'
	for i := 0; i < 8; i++ {
		b[9-i] = digits[v&15]
		v >>= 4
	}
	return string(b[:])
}

// say prints a probe line and gives the USB port time to send it, so a crash
// right after it cannot swallow the line.
func say(msg string) {
	println("probe:", msg)
	time.Sleep(30 * time.Millisecond)
}

// driverDelay is the ili9341 driver's delay(): a busy loop on the wall clock.
func driverDelay(ms int) {
	t := time.Now().UnixNano() + int64(time.Duration(ms*1000)*time.Microsecond)
	n := 0
	for time.Now().UnixNano() < t {
		n++
		if n > 50000000 {
			say("driver-style delay never ended")
			return
		}
	}
}

// probeLCDInit repeats the start of ili9341 Configure step by step, with
// timeouts, before the real driver runs.
func probeLCDInit() {
	say("wall clock " + hex(uint32(time.Now().UnixNano()>>32)) + hex(uint32(time.Now().UnixNano())))
	out := machine.PinConfig{Mode: machine.PinOutput}
	machine.LCD_SS_PIN.Configure(out)
	machine.LCD_SS_PIN.High()
	say("cs ok")
	machine.LCD_DC.Configure(out)
	machine.LCD_DC.High()
	say("dc ok")
	machine.LCD_RESET.Configure(out)
	machine.LCD_RESET.High()
	say("rst ok")
	driverDelay(100)
	say("delay 100 ok")
	machine.LCD_RESET.Low()
	driverDelay(100)
	machine.LCD_RESET.High()
	driverDelay(200)
	say("reset done")
	bus := machine.SPI3.Bus
	send := func(b byte) bool {
		bus.CTRLB.ClearBits(sam.SERCOM_SPIM_CTRLB_RXEN)
		i := 0
		for ; i < 1000000 && !bus.INTFLAG.HasBits(sam.SERCOM_SPIM_INTFLAG_DRE); i++ {
		}
		bus.DATA.Set(uint32(b))
		bus.CTRLB.SetBits(sam.SERCOM_SPIM_CTRLB_RXEN)
		j := 0
		for ; j < 1000000 && bus.SYNCBUSY.HasBits(sam.SERCOM_SPIM_SYNCBUSY_CTRLB); j++ {
		}
		return i < 1000000 && j < 1000000
	}
	machine.LCD_SS_PIN.Low()
	machine.LCD_DC.Low()
	ok := send(0x11) // SLPOUT
	machine.LCD_DC.High()
	machine.LCD_SS_PIN.High()
	if ok {
		say("command sent")
	} else {
		say("command timed out, intflag " + hex(uint32(bus.INTFLAG.Get())) + " syncbusy " + hex(bus.SYNCBUSY.Get()))
	}
	say("starting the real driver")
}
