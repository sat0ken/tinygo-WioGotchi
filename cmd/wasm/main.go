//go:build tinygo && wasm

// Command wasm runs the game in a browser (web/) or headlessly with
// tools/capture.cjs, for checking screens without a Wio Terminal.
//
//	make wasm && make serve
package main

import (
	"syscall/js"
	"time"

	"wiogotchi/gopher"
	"wiogotchi/internal/preview"
)

var boot = time.Now()

type browser struct {
	display *preview.Display
	flash   []byte
	offset  int64 // wall clock = Date.now()
}

// Key order of gopher.Platform.KeyDown: 5-way left, right, up, down, press,
// then the top buttons C, B, A.
var keys = [8][]string{{"ArrowLeft"}, {"ArrowRight"}, {"ArrowUp"}, {"ArrowDown"}, {"Enter"},
	{"z", "Escape"}, {"x", " "}, {"c"}}

func (b *browser) Millis() uint32  { return uint32(time.Since(boot) / time.Millisecond) }
func (b *browser) Delay(ms uint32) { time.Sleep(time.Duration(ms) * time.Millisecond) }
func (b *browser) KeyDown(i int) bool {
	for _, k := range keys[i] {
		if preview.Pressed(k) {
			return true
		}
	}
	return false
}
func (b *browser) LightRaw() uint32 {
	if preview.Pressed("l") {
		return 40
	}
	return 1800
}
func (b *browser) MicEnvelope() float32 {
	if preview.Pressed("m") {
		return 900
	}
	return 12
}
func (b *browser) Seed() uint32           { return uint32(js.Global().Get("Date").Call("now").Float()) }
func (b *browser) DeviceIdentity() uint64 { return 0x5741534d00000001 }
func (b *browser) AccelBegin() bool       { return true }
func (b *browser) AccelSample() (x, y, z float32, ok bool) {
	switch {
	case preview.Pressed("q"):
		y = 0.35
	case preview.Pressed("e"):
		y = -0.35
	}
	z = 1
	if preview.Pressed("w") && b.Millis()/120%2 == 0 {
		x, z = 0.6, 1.4
	}
	return x, y, z, true
}
func (b *browser) RTCNow() uint32 {
	return uint32((int64(js.Global().Get("Date").Call("now").Float())/1000 + b.offset))
}
func (b *browser) RTCSet(stamp uint32) {
	b.offset = int64(stamp) - int64(js.Global().Get("Date").Call("now").Float())/1000
}
func (b *browser) CompiledAt() uint32       { return b.RTCNow() }
func (b *browser) Tone(hz, ms uint32)       {}
func (b *browser) NoTone()                  {}
func (b *browser) SetBacklight(uint8)       {}
func (b *browser) FlashError() uint32       { return 0 }
func (b *browser) SD() gopher.Store         { return noCard{} }
func (b *browser) Radio() gopher.Radio      { return gopher.NullRadio{} }
func (b *browser) SerialWrite(p []byte)     {}
func (b *browser) SerialRead() (byte, bool) { return 0, false }
func (b *browser) Flash() (gopher.Flash, bool) {
	b.flash = make([]byte, 4*1024*1024)
	for i := range b.flash {
		b.flash[i] = 0xff
	}
	return memFlash{b}, true
}

// Present expands the 8-bit frame like TFT_eSprite::pushSprite and sends it.
func (b *browser) Present(f *gopher.Frame) {
	for y := 0; y < gopher.ScreenHeight; y++ {
		for x := 0; x < gopher.ScreenWidth; x++ {
			c := uint32(f.ReadPixel(x, y))
			b.display.Set(x, y, uint8((c>>11&31)*255/31), uint8((c>>5&63)*255/63), uint8((c&31)*255/31))
		}
	}
	b.display.Display()
}

type memFlash struct{ b *browser }

func (m memFlash) Read(address uint32, data []byte) bool {
	copy(data, m.b.flash[address:])
	return true
}
func (m memFlash) Write(address uint32, data []byte) bool {
	for i, v := range data {
		m.b.flash[int(address)+i] &= v
	}
	return true
}
func (m memFlash) Erase(address, count uint32) bool {
	for i := address; i < address+count; i++ {
		m.b.flash[i] = 0xff
	}
	return true
}

type noCard struct{}

func (noCard) Connected() bool                   { return false }
func (noCard) Mount() bool                       { return false }
func (noCard) Unmount()                          {}
func (noCard) Exists(string) bool                { return false }
func (noCard) Mkdir(string) bool                 { return false }
func (noCard) Open(string, int) gopher.StoreFile { return nil }

var game gopher.Game

func main() {
	b := &browser{display: preview.NewDisplay(gopher.ScreenWidth, gopher.ScreenHeight)}
	game.Setup(b)
	for {
		game.Loop()
	}
}
