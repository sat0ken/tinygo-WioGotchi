//go:build m5stack

package m5stack

import (
	"machine"
	"os"

	"tinygo.org/x/drivers/sdcard"
	"tinygo.org/x/tinyfs"
	"tinygo.org/x/tinyfs/fatfs"

	"wiogotchi/gopher"
)

// sdStore is SdBackup.h's SdStore: FAT on the SD card. On the M5Stack the
// card shares SPI2 with the LCD and has no card-detect pin, so Connected is
// always true and a missing card shows as a failed mount, and the bus is
// set back to the card's speed before each block transfer (Present sets it
// back for the LCD).
type sdStore struct {
	card      sharedCard
	fs        *fatfs.FATFS
	attempted bool
	mounted   bool
}

// sharedCard is the card as fatfs sees it, taking the bus first.
type sharedCard struct{ sdcard.Device }

func (c *sharedCard) ReadAt(p []byte, off int64) (int, error) {
	sdBus()
	return c.Device.ReadAt(p, off)
}

func (c *sharedCard) WriteAt(p []byte, off int64) (int, error) {
	sdBus()
	return c.Device.WriteAt(p, off)
}

func (c *sharedCard) EraseBlocks(start, length int64) error {
	sdBus()
	return c.Device.EraseBlocks(start, length)
}

var _ tinyfs.BlockDevice = (*sharedCard)(nil)

func (s *sdStore) Connected() bool { return true }

func (s *sdStore) Mount() bool {
	if s.attempted {
		s.end()
	}
	s.attempted = true
	// sdcard.Configure sets the bus up itself (slow, then 4 MHz).
	s.card.Device = sdcard.New(machine.SPI2, machine.SDCARD_SCK_PIN, machine.SDCARD_SDO_PIN, machine.SDCARD_SDI_PIN, machine.SDCARD_SS_PIN)
	busForSD = true
	if s.card.Configure() != nil {
		return false
	}
	if s.fs == nil {
		s.fs = fatfs.New(&s.card)
		s.fs.Configure(&fatfs.Config{SectorSize: 512})
	}
	if s.fs.Mount() != nil {
		return false
	}
	s.mounted = true
	return true
}

func (s *sdStore) end() {
	if s.mounted {
		s.fs.Unmount()
		s.mounted = false
	}
}

func (s *sdStore) Unmount() {
	if s.attempted {
		s.end()
		s.attempted = false
	}
}

func (s *sdStore) Exists(path string) bool {
	if !s.mounted {
		return false
	}
	_, err := s.fs.Stat(path)
	return err == nil
}

func (s *sdStore) Mkdir(path string) bool { return s.mounted && s.fs.Mkdir(path, 0o777) == nil }

func (s *sdStore) Open(path string, mode int) gopher.StoreFile {
	if !s.mounted {
		return nil
	}
	flags := os.O_RDONLY
	switch mode {
	case gopher.OpenWrite:
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	case gopher.OpenWriteNew:
		// FatFs's FA_CREATE_NEW is not exposed: check first, then create.
		if s.Exists(path) {
			return nil
		}
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	f, err := s.fs.OpenFile(path, flags)
	if err != nil {
		return nil
	}
	return &sdFile{f: f}
}

type sdFile struct {
	f tinyfs.File
}

func (f *sdFile) Size() uint32 {
	info, err := f.f.Stat()
	if err != nil {
		return 0
	}
	return uint32(info.Size())
}

func (f *sdFile) IsDir() bool { return f.f.IsDir() }

func (f *sdFile) Read(p []byte) int {
	n, _ := f.f.Read(p)
	return n
}

func (f *sdFile) Write(p []byte) int {
	n, _ := f.f.Write(p)
	return n
}

func (f *sdFile) Seek(offset uint32) bool {
	at, err := f.f.Seek(int64(offset), 0)
	return err == nil && at == int64(offset)
}

func (f *sdFile) Flush() {
	if s, ok := f.f.(interface{ Sync() error }); ok {
		s.Sync()
	}
}

func (f *sdFile) Close() { f.f.Close() }
