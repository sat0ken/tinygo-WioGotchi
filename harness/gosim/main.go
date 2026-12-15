// Command gosim runs the Go port against the same scripted board as the C++
// harness (harness/cpp) and prints the same trace. See harness/README.md.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"wiogotchi/gopher"
)

type sim struct {
	ms, loopCost    uint32
	keys            [8]bool
	accel           [3]int16
	accelOK         bool
	light           uint32
	mic             float32
	rtcAt, rtcValue uint32
	compiled        uint32
	sdInserted      bool
	serialIn        []byte
	flash           []byte
	files           map[string][]byte
	dirs            map[string]bool
	out             *bufio.Writer
	sd              *sdStore
}

func newSim(out *bufio.Writer) *sim {
	s := &sim{accel: [3]int16{0, 0, 16000}, accelOK: true, light: 1000, mic: 10, compiled: 1765800000, sdInserted: true,
		flash: make([]byte, 4*1024*1024), files: map[string][]byte{}, dirs: map[string]bool{}, out: out}
	for i := range s.flash {
		s.flash[i] = 0xff
	}
	s.sd = &sdStore{s: s}
	return s
}

func (s *sim) rtcNow() uint32 {
	if s.rtcValue == 0 {
		return 0
	}
	return s.rtcValue + (s.ms-s.rtcAt)/1000
}

func (s *sim) Millis() uint32         { return s.ms }
func (s *sim) Delay(ms uint32)        { s.ms += ms }
func (s *sim) KeyDown(i int) bool     { return s.keys[i] }
func (s *sim) LightRaw() uint32       { return s.light }
func (s *sim) MicEnvelope() float32   { return s.mic }
func (s *sim) Seed() uint32           { return s.light ^ s.ms*1000 }
func (s *sim) DeviceIdentity() uint64 { return 0x1234567890abcdef }
func (s *sim) AccelBegin() bool       { return s.accelOK }
func (s *sim) AccelSample() (x, y, z float32, ok bool) {
	if !s.accelOK {
		return 0, 0, 0, false
	}
	return float32(s.accel[0]) / 16000, float32(s.accel[1]) / 16000, float32(s.accel[2]) / 16000, true
}
func (s *sim) RTCNow() uint32 { return s.rtcNow() }
func (s *sim) RTCSet(stamp uint32) {
	s.rtcValue = stamp
	s.rtcAt = s.ms
}
func (s *sim) CompiledAt() uint32          { return s.compiled }
func (s *sim) Tone(hz, ms uint32)          { fmt.Fprintf(s.out, "T %d %d %d\n", s.ms, hz, ms) }
func (s *sim) NoTone()                     { fmt.Fprintf(s.out, "N %d\n", s.ms) }
func (s *sim) SetBacklight(p uint8)        { fmt.Fprintf(s.out, "B %d %d\n", s.ms, p) }
func (s *sim) Flash() (gopher.Flash, bool) { return memFlash{s}, true }
func (s *sim) FlashError() uint32          { return 0 }
func (s *sim) SD() gopher.Store            { return s.sd }
func (s *sim) Radio() gopher.Radio         { return gopher.NullRadio{} }
func (s *sim) Present(f *gopher.Frame) {
	if at, path := os.Getenv("FRAME_AT"), os.Getenv("FRAME_OUT"); at != "" && path != "" && at == strconv.Itoa(int(s.ms)) {
		img := []byte("P6\n320 240\n255\n")
		for y := 0; y < gopher.ScreenHeight; y++ {
			for x := 0; x < gopher.ScreenWidth; x++ {
				c := uint32(f.ReadPixel(x, y))
				img = append(img, byte((c>>11&31)*255/31), byte((c>>5&63)*255/63), byte((c&31)*255/31))
			}
		}
		os.WriteFile(path, img, 0o644)
	}
	fmt.Fprintf(s.out, "F %d %016x\n", s.ms, fnv(f.Pix[:]))
}
func (s *sim) SerialRead() (byte, bool) {
	if len(s.serialIn) == 0 {
		return 0, false
	}
	c := s.serialIn[0]
	s.serialIn = s.serialIn[1:]
	return c, true
}
func (s *sim) SerialWrite(p []byte) { s.out.Write(p) }

func fnv(p []byte) uint64 {
	h := uint64(14695981039346656037)
	for _, b := range p {
		h ^= uint64(b)
		h *= 1099511628211
	}
	return h
}

type memFlash struct{ s *sim }

func (f memFlash) Read(address uint32, data []byte) bool {
	if int(address)+len(data) > len(f.s.flash) {
		return false
	}
	copy(data, f.s.flash[address:])
	return true
}
func (f memFlash) Write(address uint32, data []byte) bool {
	if int(address)+len(data) > len(f.s.flash) {
		return false
	}
	for i, b := range data {
		f.s.flash[int(address)+i] &= b
	}
	return true
}
func (f memFlash) Erase(address, count uint32) bool {
	if address%4096 != 0 || count%4096 != 0 || int(address+count) > len(f.s.flash) {
		return false
	}
	for i := address; i < address+count; i++ {
		f.s.flash[i] = 0xff
	}
	return true
}

// sdStore mirrors SdBackup.h's SdStore over the Seeed SD library stand-in.
type sdStore struct {
	s                                  *sim
	attempted, detectionKnown, mounted bool
	insertedLevel                      bool
}

func (d *sdStore) Connected() bool { return !d.detectionKnown || d.s.sdInserted == d.insertedLevel }
func (d *sdStore) Mount() bool {
	if !d.Connected() {
		return false
	}
	if d.attempted {
		d.mounted = false
	}
	d.attempted = true
	d.mounted = d.s.sdInserted
	if d.mounted {
		d.insertedLevel = d.s.sdInserted
		d.detectionKnown = true
	}
	return d.mounted
}
func (d *sdStore) Unmount() {
	if d.attempted {
		d.mounted = false
		d.attempted = false
	}
}
func (d *sdStore) Exists(path string) bool {
	_, file := d.s.files[path]
	return d.mounted && (d.s.dirs[path] || file)
}
func (d *sdStore) Mkdir(path string) bool {
	if !d.mounted {
		return false
	}
	d.s.dirs[strings.Clone(path)] = true
	return true
}
func (d *sdStore) Open(path string, mode int) gopher.StoreFile {
	if !d.mounted {
		return nil
	}
	p := strings.Clone(path)
	if d.s.dirs[p] {
		return &memFile{s: d.s, name: p, dir: true}
	}
	_, exists := d.s.files[p]
	switch mode {
	case gopher.OpenRead:
		if !exists {
			return nil
		}
		return &memFile{s: d.s, name: p}
	case gopher.OpenWriteNew:
		if exists {
			return nil
		}
	}
	d.s.files[p] = []byte{}
	return &memFile{s: d.s, name: p, writable: true}
}

type memFile struct {
	s             *sim
	name          string
	dir, writable bool
	pos           uint32
}

func (f *memFile) Size() uint32 { return uint32(len(f.s.files[f.name])) }
func (f *memFile) IsDir() bool  { return f.dir }
func (f *memFile) Read(p []byte) int {
	data := f.s.files[f.name]
	if int(f.pos) >= len(data) {
		return 0
	}
	n := copy(p, data[f.pos:])
	f.pos += uint32(n)
	return n
}
func (f *memFile) Write(p []byte) int {
	if !f.writable {
		return 0
	}
	data := f.s.files[f.name]
	if len(data) < int(f.pos)+len(p) {
		data = append(data, make([]byte, int(f.pos)+len(p)-len(data))...)
	}
	copy(data[f.pos:], p)
	f.s.files[f.name] = data
	f.pos += uint32(len(p))
	return len(p)
}
func (f *memFile) Seek(offset uint32) bool {
	if offset <= f.Size() {
		f.pos = offset
	}
	return f.pos == offset
}
func (f *memFile) Flush() {}
func (f *memFile) Close() {}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gosim script [flash-out]")
		os.Exit(2)
	}
	if os.Getenv("GOSIM_RADIO") != "" {
		gopher.RadioSupported = true
	}
	script, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	s := newSim(out)
	game := &gopher.Game{}
	loopFor := func(span uint32) {
		start := s.ms
		for s.ms-start < span {
			game.Loop()
			s.ms += s.loopCost
		}
	}
	for _, line := range strings.Split(string(script), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		arg := func(i int) uint32 {
			v, err := strconv.ParseInt(f[i], 10, 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, "bad number:", line)
				os.Exit(1)
			}
			return uint32(v)
		}
		switch f[0] {
		case "rtc":
			s.rtcValue = arg(1)
			s.rtcAt = s.ms
		case "compiled":
			s.compiled = arg(1)
		case "cost":
			s.loopCost = arg(1)
		case "light":
			s.light = arg(1)
		case "mic":
			v, _ := strconv.ParseFloat(f[1], 32)
			s.mic = float32(v)
		case "accel":
			s.accel = [3]int16{int16(arg(1)), int16(arg(2)), int16(arg(3))}
		case "accelok":
			s.accelOK = arg(1) != 0
		case "sd":
			s.sdInserted = arg(1) != 0
		case "key":
			s.keys[arg(1)] = arg(2) != 0
		case "serial":
			s.serialIn = append(s.serialIn, f[1]...)
		case "warp":
			if s.rtcValue != 0 {
				s.rtcValue += arg(1)
			}
		case "flash":
			data, err := os.ReadFile(f[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "cannot read", f[1])
				os.Exit(1)
			}
			copy(s.flash, data)
			for i := len(data); i < len(s.flash); i++ {
				s.flash[i] = 0xff
			}
		case "sdslot":
			data, err := os.ReadFile(f[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "cannot read", f[1])
				os.Exit(1)
			}
			for _, d := range []string{"/WIOGOTCH", "/WIOGOTCH/12345678", "/WIOGOTCH/12345678/90abcdef"} {
				s.dirs[d] = true
			}
			s.files["/WIOGOTCH/12345678/90abcdef/N"+f[2]+".SAV"] = data
		case "boot":
			fmt.Fprintf(out, "boot %d\n", s.ms)
			game.Setup(s)
		case "press":
			k := arg(1)
			s.keys[k] = true
			loopFor(100)
			s.keys[k] = false
			loopFor(300)
		case "run":
			loopFor(arg(1))
		default:
			fmt.Fprintln(os.Stderr, "unknown op", f[0])
			os.Exit(1)
		}
	}
	fmt.Fprintf(out, "flash %016x\n", fnv(s.flash))
	var names []string
	for d := range s.dirs {
		names = append(names, d)
	}
	sort.Strings(names)
	for _, d := range names {
		fmt.Fprintf(out, "dir %s\n", d)
	}
	names = names[:0]
	for n := range s.files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(out, "file %s %d %016x\n", n, len(s.files[n]), fnv(s.files[n]))
	}
	if len(os.Args) > 2 {
		os.WriteFile(os.Args[2], s.flash, 0o644)
	}
}
