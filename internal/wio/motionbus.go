//go:build wioterminal

package wio

import (
	"machine"
	"time"
)

// MotionBus.h: bit-banged I2C to the internal LIS3DH. The board's I2C
// driver can wait forever on a stuck bus; every wait here gives up after
// 2 ms so a bad transfer can never stop boot or the game loop.

const (
	busSDA = machine.PIN_WIRE1_SDA
	busSCL = machine.PIN_WIRE1_SCL
)

func busLow(pin machine.Pin) {
	pin.Low()
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
}

func busRelease(pin machine.Pin) { pin.Configure(machine.PinConfig{Mode: machine.PinInputPullup}) }

func busPause() { spinMicros(5) }

func spinMicros(us int64) {
	end := time.Now().Add(time.Duration(us) * time.Microsecond)
	for time.Now().Before(end) {
	}
}

func busHighClock() bool {
	busRelease(busSCL)
	since := time.Now()
	for !busSCL.Get() {
		if time.Since(since) >= 2*time.Millisecond {
			return false
		}
	}
	busPause()
	return true
}

func busStart() bool {
	busRelease(busSDA)
	if !busHighClock() || !busSDA.Get() {
		return false
	}
	busLow(busSDA)
	busPause()
	busLow(busSCL)
	busPause()
	return true
}

func busStop() bool {
	busLow(busSDA)
	busPause()
	ok := busHighClock()
	busRelease(busSDA)
	busPause()
	return ok
}

func busSend(value uint8) bool {
	for bit := 0; bit < 8; bit, value = bit+1, value<<1 {
		if value&0x80 != 0 {
			busRelease(busSDA)
		} else {
			busLow(busSDA)
		}
		busPause()
		if !busHighClock() {
			return false
		}
		busLow(busSCL)
		busPause()
	}
	busRelease(busSDA)
	busPause()
	if !busHighClock() {
		return false
	}
	ack := !busSDA.Get()
	busLow(busSCL)
	busPause()
	return ack
}

func busReceive(value *uint8, last bool) bool {
	*value = 0
	busRelease(busSDA)
	for bit := 0; bit < 8; bit++ {
		if !busHighClock() {
			return false
		}
		v := uint8(0)
		if busSDA.Get() {
			v = 1
		}
		*value = *value<<1 | v
		busLow(busSCL)
		busPause()
	}
	if last {
		busRelease(busSDA)
	} else {
		busLow(busSDA)
	}
	busPause()
	if !busHighClock() {
		return false
	}
	busLow(busSCL)
	busPause()
	busRelease(busSDA)
	return true
}

func busRecover() bool {
	busRelease(busSDA)
	for i := 0; i < 9; i++ {
		busLow(busSCL)
		busPause()
		if !busHighClock() {
			busRelease(busSDA)
			return false
		}
	}
	busLow(busSCL)
	return busStop() && busSDA.Get()
}

func busWrite(reg, value uint8) bool {
	ok := busStart() && busSend(0x30) && busSend(reg) && busSend(value)
	stopped := busStop()
	return ok && stopped
}

func busRead(reg uint8, bytes []byte) bool {
	ok := len(bytes) != 0 && busStart() && busSend(0x30) && busSend(reg) && busStart() && busSend(0x31)
	for i := 0; ok && i < len(bytes); i++ {
		ok = busReceive(&bytes[i], i+1 == len(bytes))
	}
	stopped := busStop()
	return ok && stopped
}

// Accelerometer.h: LIS3DH at 25 Hz, normal mode, +/-2 g, 16000 counts per g
// like the Seeed driver, so the motion and balance tuning carries over.
func accelBegin() bool {
	var id, rate, rng [1]byte
	return busRecover() && busRead(0x0f, id[:]) && id[0] == 0x33 &&
		busWrite(0x1f, 0x80) && busWrite(0x20, 0x37) && busWrite(0x23, 0x80) &&
		busRead(0x20, rate[:]) && rate[0] == 0x37 && busRead(0x23, rng[:]) && rng[0] == 0x80
}

func accelSample() (x, y, z float32, ok bool) {
	var b [6]byte
	if !busRead(0xa8, b[:]) {
		return 0, 0, 0, false
	}
	x = float32(int16(uint16(b[0])|uint16(b[1])<<8)) / 16000
	y = float32(int16(uint16(b[2])|uint16(b[3])<<8)) / 16000
	z = float32(int16(uint16(b[4])|uint16(b[5])<<8)) / 16000
	return x, y, z, true
}
