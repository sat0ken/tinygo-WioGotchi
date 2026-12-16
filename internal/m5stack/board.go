//go:build m5stack

package m5stack

import (
	"machine"
	"runtime/volatile"
	"time"
	"unsafe"

	"tinygo.org/x/drivers/ili9341"

	"wiogotchi/gopher"
)

var bootTime = time.Now()

// CompiledAt is the firmware build time (Unix seconds), used as the first
// guess on the clock screen. Set it with
// -ldflags "-X wiogotchi/internal/m5stack.CompiledAt=$(date +%s)".
var CompiledAt = "1765756800"

var buttonPins = [buttonCount]machine.Pin{machine.BUTTON_A, machine.BUTTON_B, machine.BUTTON_C}

// The LCD and the SD card share SPI2 (VSPI) at different speeds.
const (
	lcdHz = 40000000
	sdHz  = 4000000
)

type Board struct {
	lcd     *ili9341.Device
	band    [gopher.ScreenWidth * linesPerPush * 2]byte
	keys    Keys
	flash   romFlash
	sd      sdStore
	clock   wallClock
	imu     imu
	toneEnd uint32
	toneOn  bool
	speaker uint8
	speakOK bool
}

const linesPerPush = 16

// bus remembers which device SPI2 is set up for.
var busForSD bool

func lcdBus() {
	machine.SPI2.Configure(machine.SPIConfig{SCK: machine.LCD_SCK_PIN, SDO: machine.LCD_SDO_PIN, SDI: machine.LCD_SDI_PIN, Frequency: lcdHz})
	busForSD = false
}

func sdBus() {
	if !busForSD {
		machine.SPI2.Configure(machine.SPIConfig{SCK: machine.SDCARD_SCK_PIN, SDO: machine.SDCARD_SDO_PIN, SDI: machine.SDCARD_SDI_PIN, Frequency: sdHz})
		busForSD = true
	}
}

func (b *Board) Init() {
	for _, pin := range buttonPins {
		// GPIO 37-39 are input only, with pull-ups on the board.
		pin.Configure(machine.PinConfig{Mode: machine.PinInput})
	}
	// Keep the SD card off the bus while the LCD starts.
	machine.SDCARD_SS_PIN.Configure(machine.PinConfig{Mode: machine.PinOutput})
	machine.SDCARD_SS_PIN.High()

	invert := panelNeedsInversion()
	lcdBus()
	b.lcd = ili9341.NewSPI(machine.SPI2, machine.LCD_DC_PIN, machine.LCD_SS_PIN, machine.LCD_RST_PIN)
	// The ILI9342C is 320x240 in its own orientation: no rotation, and the
	// column order flipped (MADCTL BGR only), as M5Stack's own examples.
	b.lcd.Configure(ili9341.Config{Width: gopher.ScreenWidth, Height: gopher.ScreenHeight, DisplayInversion: invert})
	b.lcd.SetRotation(ili9341.Rotation0Mirror)
	backlightBegin()

	machine.SPEAKER_PIN.Configure(machine.PinConfig{Mode: machine.PinOutput})
	machine.SPEAKER_PIN.Low()
	b.clock.begin()
}

// panelNeedsInversion tells the IPS panels of later Basic units (which need
// colour inversion) from the earlier TN ones, as M5GFX does: those boards
// pull the LCD reset line up, which wins over the chip's pull-down.
func panelNeedsInversion() bool {
	rst := machine.LCD_RST_PIN
	rst.Configure(machine.PinConfig{Mode: machine.PinOutput})
	rst.Low()
	rst.Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
	time.Sleep(time.Millisecond)
	high := rst.Get()
	rst.Configure(machine.PinConfig{Mode: machine.PinOutput})
	rst.High()
	return high
}

// Poll runs once per loop: reads the buttons, ends notes and keeps the
// clock copy fresh.
func (b *Board) Poll() {
	now := b.Millis()
	b.keys.Update(!buttonPins[ButtonA].Get(), !buttonPins[ButtonB].Get(), !buttonPins[ButtonC].Get(), now)
	if b.toneOn && int32(now-b.toneEnd) >= 0 {
		b.NoTone()
	}
	b.clock.poll()
}

func (b *Board) Millis() uint32     { return uint32(time.Since(bootTime) / time.Millisecond) }
func (b *Board) micros() uint32     { return uint32(time.Since(bootTime) / time.Microsecond) }
func (b *Board) Delay(ms uint32)    { time.Sleep(time.Duration(ms) * time.Millisecond) }
func (b *Board) KeyDown(i int) bool { return b.keys.Down(i, b.Millis()) }

// LightRaw: the Basic and Gray have no light sensor. The game only shows
// the value (sensor page, serial S), so report a dim room.
func (b *Board) LightRaw() uint32 { return 0 }

// MicEnvelope: there is no microphone either. Bug-busting (たいじ) asks the
// player to blow on the microphone; here holding B is blowing.
func (b *Board) MicEnvelope() float32 {
	if b.keys.Held(ButtonB) {
		return 1000
	}
	return 0
}

func (b *Board) Seed() uint32 { return b.micros() ^ b.identity32() }

// DeviceIdentity is the factory MAC address from eFuse block 0, in place of
// the SAMD51 serial number. It names the SD backup folder.
func (b *Board) DeviceIdentity() uint64 {
	lo := volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(0x3ff5a004)))) // EFUSE_BLK0_RDATA1
	hi := volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(0x3ff5a008)))) // EFUSE_BLK0_RDATA2
	return uint64(hi&0xffff)<<32 | uint64(lo)
}

func (b *Board) identity32() uint32 {
	id := b.DeviceIdentity()
	return uint32(id) ^ uint32(id>>32)
}

func (b *Board) AccelBegin() bool                        { return b.imu.begin() }
func (b *Board) AccelSample() (x, y, z float32, ok bool) { return b.imu.sample() }
func (b *Board) RTCNow() uint32                          { return b.clock.now() }
func (b *Board) RTCSet(stamp uint32)                     { b.clock.set(stamp) }

func (b *Board) CompiledAt() uint32 {
	v := uint32(0)
	for i := 0; i < len(CompiledAt); i++ {
		c := CompiledAt[i]
		if c < '0' || c > '9' {
			break
		}
		v = v*10 + uint32(c-'0')
	}
	return v
}

// toneDuty sets the loudness: the speaker amplifier is much louder than the
// Wio Terminal's buzzer, so the square wave is narrow (1/toneDuty).
const toneDuty = 24

// Tone plays hz for ms on the speaker (GPIO25) with LEDC PWM0. LEDC has no
// way to change the period of a running timer, so each note sets it up anew.
func (b *Board) Tone(hz, ms uint32) {
	if hz == 0 {
		b.NoTone()
		return
	}
	pwm := machine.PWM0
	b.speakOK = false
	if pwm.Configure(machine.PWMConfig{Period: uint64(1e9) / uint64(hz)}) != nil {
		return
	}
	ch, err := pwm.Channel(machine.SPEAKER_PIN)
	if err != nil {
		return
	}
	b.speaker, b.speakOK = ch, true
	pwm.Set(b.speaker, pwm.Top()/toneDuty)
	b.toneOn = true
	b.toneEnd = b.Millis() + ms
}

func (b *Board) NoTone() {
	if b.speakOK {
		machine.PWM0.Set(b.speaker, 0)
	}
	b.toneOn = false
}

func (b *Board) SetBacklight(percent uint8) { backlightSet(percent) }

func (b *Board) Flash() (gopher.Flash, bool) { return &b.flash, b.flash.begin() }
func (b *Board) FlashError() uint32          { return b.flash.err }
func (b *Board) SD() gopher.Store            { return &b.sd }
func (b *Board) Radio() gopher.Radio         { return gopher.NullRadio{} }

// Present sends the 8-bit frame to the LCD, expanded to big-endian RGB565
// the way TFT_eSprite::pushSprite does, a band of lines at a time.
func (b *Board) Present(f *gopher.Frame) {
	if busForSD {
		lcdBus()
	}
	for y := 0; y < gopher.ScreenHeight; y += linesPerPush {
		row := f.Pix[y*gopher.ScreenWidth : (y+linesPerPush)*gopher.ScreenWidth]
		for i, c := range row {
			v := gopher.Color8to16(c)
			b.band[2*i] = byte(v >> 8)
			b.band[2*i+1] = byte(v)
		}
		b.lcd.DrawRGBBitmap8(0, int16(y), b.band[:], gopher.ScreenWidth, linesPerPush)
	}
}

func (b *Board) SerialRead() (byte, bool) {
	if machine.Serial.Buffered() == 0 {
		return 0, false
	}
	c, err := machine.Serial.ReadByte()
	return c, err == nil
}

func (b *Board) SerialWrite(p []byte) { machine.Serial.Write(p) }
