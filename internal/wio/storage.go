//go:build wioterminal

package wio

import (
	"machine"
	"os"

	"tinygo.org/x/drivers/flash"
	"tinygo.org/x/drivers/sdcard"
	"tinygo.org/x/tinyfs"
	"tinygo.org/x/tinyfs/fatfs"

	"wiogotchi/gopher"
)

// qspiFlash is Hardware.h's FlashBackend: the 4 MiB QSPI NOR flash, erased
// in 4 KiB sectors at exact addresses like the Arduino firmware.
type qspiFlash struct {
	dev *flash.Device
	err uint32
}

func (f *qspiFlash) begin() bool {
	f.dev = flash.NewQSPI(machine.QSPI_CS, machine.QSPI_SCK, machine.QSPI_DATA0, machine.QSPI_DATA1, machine.QSPI_DATA2, machine.QSPI_DATA3)
	if err := f.dev.Configure(&flash.DeviceConfig{Identifier: flash.DefaultDeviceIdentifier}); err != nil {
		f.err = 1
		return false
	}
	if f.dev.Size() < 4*1024*1024 {
		f.err = 2
		return false
	}
	var probe [1]byte
	return f.Read(uint32(f.dev.Size()-1), probe[:])
}

func (f *qspiFlash) Read(address uint32, data []byte) bool {
	if _, err := f.dev.ReadAt(data, int64(address)); err != nil {
		f.err = 3
		return false
	}
	return true
}

func (f *qspiFlash) Write(address uint32, data []byte) bool {
	if _, err := f.dev.WriteAt(data, int64(address)); err != nil {
		f.err = 4
		return false
	}
	return true
}

func (f *qspiFlash) Erase(address, count uint32) bool {
	if address%4096 != 0 || count%4096 != 0 {
		return false
	}
	for offset := uint32(0); offset < count; offset += 4096 {
		if err := f.dev.EraseSector((address + offset) / 4096); err != nil {
			f.err = 5
			return false
		}
	}
	return true
}

// sdStore is SdBackup.h's SdStore: FAT on the SD card (SPI2), with the
// card-detect pin remembered from the first successful mount.
type sdStore struct {
	card                      sdcard.Device
	fs                        *fatfs.FATFS
	attempted, detectionKnown bool
	insertedLevel, mounted    bool
}

func (s *sdStore) Connected() bool {
	return !s.detectionKnown || machine.SDCARD_DET_PIN.Get() == s.insertedLevel
}

func (s *sdStore) Mount() bool {
	machine.SDCARD_DET_PIN.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	if !s.Connected() {
		return false
	}
	if s.attempted {
		s.end()
	}
	s.attempted = true
	machine.SPI2.Configure(machine.SPIConfig{SCK: machine.SDCARD_SCK_PIN, SDO: machine.SDCARD_SDO_PIN, SDI: machine.SDCARD_SDI_PIN, Frequency: 4000000})
	s.card = sdcard.New(machine.SPI2, machine.SDCARD_SCK_PIN, machine.SDCARD_SDO_PIN, machine.SDCARD_SDI_PIN, machine.SDCARD_SS_PIN)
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
	s.insertedLevel = machine.SDCARD_DET_PIN.Get()
	s.detectionKnown = true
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
	f   tinyfs.File
	pos uint32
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
