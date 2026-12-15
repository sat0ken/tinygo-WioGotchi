//go:build wioterminal

// Package wio is the Wio Terminal side of the game: keys, sensors, LCD,
// storage, buzzer, backlight and clock behind gopher.Platform.
package wio

import (
	"machine"
	"time"
	"unsafe"

	"runtime/volatile"

	"tinygo.org/x/drivers/ili9341"

	"wiogotchi/gopher"
)

var bootTime = time.Now()

// CompiledAt is the firmware build time (Unix seconds), used as the first
// guess on the clock screen. Set it with
// -ldflags "-X wiogotchi/internal/wio.CompiledAt=$(date +%s)".
var CompiledAt = "1765756800"

var keyPins = [8]machine.Pin{machine.WIO_5S_LEFT, machine.WIO_5S_RIGHT, machine.WIO_5S_UP, machine.WIO_5S_DOWN,
	machine.WIO_5S_PRESS, machine.WIO_KEY_C, machine.WIO_KEY_B, machine.WIO_KEY_A}

type Board struct {
	lcd      *ili9341.Device
	line     [gopher.ScreenWidth * linesPerPush]uint16
	mic, lit machine.ADC
	flash    qspiFlash
	sd       sdStore
	clock    wallClock
	toneEnd  uint32
	toneOn   bool
	buzzer   uint8
	buzzerOK bool
}

const linesPerPush = 16

// step reports progress to the trace build (see cmd/wiogotchi/trace.go).
func step(name string) {
	if gopher.Trace != nil {
		gopher.Trace(name)
	}
}

func (b *Board) Init() {
	step("init: keys")
	for _, pin := range keyPins {
		pin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	}
	step("init: adc")
	machine.InitADC()
	b.mic = machine.ADC{Pin: machine.WIO_MIC}
	b.mic.Configure(machine.ADCConfig{Resolution: 12})
	b.lit = machine.ADC{Pin: machine.WIO_LIGHT}
	b.lit.Configure(machine.ADCConfig{Resolution: 12})

	step("init: spi3")
	err := machine.SPI3.Configure(machine.SPIConfig{SCK: machine.LCD_SCK_PIN, SDO: machine.LCD_SDO_PIN, SDI: machine.LCD_SDI_PIN, Frequency: 40000000})
	probeLCD(err)
	b.lcd = ili9341.NewSPI(machine.SPI3, machine.LCD_DC, machine.LCD_SS_PIN, machine.LCD_RESET)
	step("init: lcd")
	probeLCDInit()
	b.lcd.Configure(ili9341.Config{})
	step("init: lcd rotation")
	b.lcd.SetRotation(ili9341.Rotation270) // TFT_eSPI setRotation(3)
	step("init: backlight")
	backlightBegin()

	step("init: buzzer")
	machine.WIO_BUZZER.Configure(machine.PinConfig{Mode: machine.PinOutput})
	machine.WIO_BUZZER.Low()
	step("init: clock")
	b.clock.begin()
	step("init: done")
}

// Poll runs once per loop: ends notes and keeps the clock copy fresh.
func (b *Board) Poll() {
	if b.toneOn && int32(b.Millis()-b.toneEnd) >= 0 {
		b.NoTone()
	}
	step("poll: clock")
	b.clock.poll()
}

func (b *Board) Millis() uint32     { return uint32(time.Since(bootTime) / time.Millisecond) }
func (b *Board) micros() uint32     { return uint32(time.Since(bootTime) / time.Microsecond) }
func (b *Board) Delay(ms uint32)    { time.Sleep(time.Duration(ms) * time.Millisecond) }
func (b *Board) KeyDown(i int) bool { return !keyPins[i].Get() }
func (b *Board) LightRaw() uint32   { return uint32(b.lit.Get() >> 4) }

func (b *Board) MicEnvelope() float32 {
	low, high := uint32(4095), uint32(0)
	for i := 0; i < 48; i++ {
		v := uint32(b.mic.Get() >> 4)
		low = min(low, v)
		high = max(high, v)
	}
	return float32(high - low)
}

func (b *Board) Seed() uint32 { return b.LightRaw() ^ b.micros() }

// DeviceIdentity reads the SAMD51 serial number words, as the original.
func (b *Board) DeviceIdentity() uint64 {
	hi := volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(0x008061fc))))
	lo := volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(0x00806010))))
	return uint64(hi)<<32 | uint64(lo)
}

func (b *Board) AccelBegin() bool                        { return accelBegin() }
func (b *Board) AccelSample() (x, y, z float32, ok bool) { return accelSample() }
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

// Tone plays hz for ms on the buzzer (PD11, TCC0), like Arduino's tone().
func (b *Board) Tone(hz, ms uint32) {
	if hz == 0 {
		b.NoTone()
		return
	}
	pwm := machine.TCC0
	period := uint64(1e9) / uint64(hz)
	if !b.buzzerOK {
		step("tone: configure tcc0")
		if pwm.Configure(machine.PWMConfig{Period: period}) != nil {
			step("tone: configure failed")
			return
		}
		ch, err := pwm.Channel(machine.WIO_BUZZER)
		if err != nil {
			step("tone: no channel")
			return
		}
		step("tone: ready")
		b.buzzer = ch
		b.buzzerOK = true
	} else if pwm.SetPeriod(period) != nil {
		return
	}
	pwm.Set(b.buzzer, pwm.Top()/2)
	b.toneOn = true
	b.toneEnd = b.Millis() + ms
}

func (b *Board) NoTone() {
	if b.buzzerOK {
		machine.TCC0.Set(b.buzzer, 0)
	}
	b.toneOn = false
}

func (b *Board) SetBacklight(percent uint8) { backlightSet(percent) }

func (b *Board) Flash() (gopher.Flash, bool) { return &b.flash, b.flash.begin() }
func (b *Board) FlashError() uint32          { return b.flash.err }
func (b *Board) SD() gopher.Store            { return &b.sd }
func (b *Board) Radio() gopher.Radio         { return gopher.NullRadio{} }

// Present sends the 8-bit frame to the LCD, expanded to RGB565 the way
// TFT_eSprite::pushSprite does, a band of lines at a time.
func (b *Board) Present(f *gopher.Frame) {
	for y := 0; y < gopher.ScreenHeight; y += linesPerPush {
		row := f.Pix[y*gopher.ScreenWidth : (y+linesPerPush)*gopher.ScreenWidth]
		for i, c := range row {
			b.line[i] = gopher.Color8to16(c)
		}
		b.lcd.DrawRGBBitmap(0, int16(y), b.line[:], gopher.ScreenWidth, linesPerPush)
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
