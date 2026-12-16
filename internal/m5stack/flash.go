//go:build m5stack

package m5stack

/*
#include <stdint.h>

// The ESP32 mask ROM's SPI flash routines (esp-idf v4.4
// components/esp_rom/esp32/ld/esp32.rom.spiflash.ld). On the ESP32 the cache
// and these routines share the flash bus, so, as esp-idf's cache_utils.c
// does, the cache is turned off around each call and the code that does it
// runs from IRAM. That code must not read flash either, not even a literal
// for a constant: every address it needs comes in through rom_call, which
// sits in DRAM.
typedef struct {
	uint32_t device_id, chip_size, block_size, sector_size, page_size, status_mask;
} rom_flashchip_t;

typedef struct {
	volatile uint32_t *cache_ctrl;  // DPORT_PRO_CACHE_CTRL_REG
	volatile uint32_t *cache_ctrl1; // DPORT_PRO_CACHE_CTRL1_REG
	volatile uint32_t *cache_dbug0; // DPORT_PRO_DCACHE_DBUG0_REG
	int (*fn)(uint32_t, uint32_t, uint32_t);
	uint32_t a, b, c;
} rom_call_t;

__attribute__((section(".iram1.wiogotchi_rom_call"), noinline))
int wiogotchi_rom_call(rom_call_t *call) {
	// spi_flash_disable_cache(0): mask the cache's flash regions, wait for
	// it to be idle, turn it off.
	uint32_t saved = *call->cache_ctrl1 & 0x3f;
	*call->cache_ctrl1 |= 0x3f;
	while (((*call->cache_dbug0 >> 7) & 0xfff) != 1) {
	}
	*call->cache_ctrl &= ~(uint32_t)(1 << 3);
	int result = call->fn(call->a, call->b, call->c);
	// spi_flash_restore_cache(0).
	*call->cache_ctrl |= 1 << 3;
	*call->cache_ctrl1 = (*call->cache_ctrl1 & ~(uint32_t)0x3f) | saved;
	return result;
}

static int rom_flash(uint32_t fn, uint32_t a, uint32_t b, uint32_t c) {
	rom_call_t call = {
		(volatile uint32_t *)0x3ff00040, (volatile uint32_t *)0x3ff00044, (volatile uint32_t *)0x3ff003f0,
		(int (*)(uint32_t, uint32_t, uint32_t))fn, a, b, c,
	};
	return wiogotchi_rom_call(&call);
}

// esp_rom_spiflash_read(src, uint32_t *dest, int32_t len)
static int rom_flash_read(uint32_t address, uint32_t *data, int32_t length) {
	return rom_flash(0x40062ed8, address, (uint32_t)data, (uint32_t)length);
}

// esp_rom_spiflash_write(dest, const uint32_t *src, int32_t len)
static int rom_flash_write(uint32_t address, const uint32_t *data, int32_t length) {
	return rom_flash(0x40062d50, address, (uint32_t)data, (uint32_t)length);
}

// esp_rom_spiflash_erase_sector(sector)
static int rom_flash_erase_sector(uint32_t sector) {
	return rom_flash(0x40062ccc, sector, 0, 0);
}

static rom_flashchip_t *rom_flashchip(void) {
	return (rom_flashchip_t *)0x3ffae270; // g_rom_flashchip
}
*/
import "C"

import (
	"runtime/interrupt"
	"unsafe"
)

// romFlash is Hardware.h's FlashBackend on the ESP32's own SPI flash: the
// same 4 KiB sectors at the same addresses as the Wio Terminal's QSPI flash
// (the save journal in the last 256 KiB of the first 4 MiB), so the save
// bytes and layout are those of the Wio Terminal. Every M5Stack Basic and
// Gray has at least 4 MiB; the firmware itself takes well under 1 MiB at the
// start of flash.
type romFlash struct {
	err    uint32
	bounce [64]uint32 // DRAM, word-aligned, as the ROM routines need
}

const (
	flashSize   = 4 * 1024 * 1024
	flashSector = 4096
)

func (f *romFlash) begin() bool {
	chip := C.rom_flashchip()
	if chip.chip_size < flashSize {
		// The ROM refuses addresses past chip_size, which the boot ROM
		// may have left at its 2 MiB default (no second-stage bootloader).
		chip.chip_size = flashSize
	}
	var probe [1]byte
	if !f.Read(flashSize-1, probe[:]) {
		f.err = 1
		return false
	}
	return true
}

func (f *romFlash) bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&f.bounce[0])), len(f.bounce)*4)
}

func (f *romFlash) Read(address uint32, data []byte) bool {
	if uint64(address)+uint64(len(data)) > flashSize {
		f.err = 3
		return false
	}
	buf := f.bytes()
	for len(data) != 0 {
		aligned := address &^ 3
		skip := address - aligned
		n := min(uint32(len(buf))-skip, uint32(len(data)))
		words := (skip + n + 3) &^ 3
		state := interrupt.Disable()
		res := C.rom_flash_read(C.uint32_t(aligned), (*C.uint32_t)(unsafe.Pointer(&f.bounce[0])), C.int32_t(words))
		interrupt.Restore(state)
		if res != 0 {
			f.err = 3
			return false
		}
		copy(data[:n], buf[skip:skip+n])
		data = data[n:]
		address += n
	}
	return true
}

// Write programs data at address, which must be erased. Bytes around an
// unaligned start or end are written as 0xff, which leaves them as they are.
func (f *romFlash) Write(address uint32, data []byte) bool {
	if uint64(address)+uint64(len(data)) > flashSize {
		f.err = 4
		return false
	}
	buf := f.bytes()
	for len(data) != 0 {
		aligned := address &^ 3
		skip := address - aligned
		n := min(uint32(len(buf))-skip, uint32(len(data)))
		words := (skip + n + 3) &^ 3
		for i := range buf[:words] {
			buf[i] = 0xff
		}
		copy(buf[skip:skip+n], data[:n])
		state := interrupt.Disable()
		res := C.rom_flash_write(C.uint32_t(aligned), (*C.uint32_t)(unsafe.Pointer(&f.bounce[0])), C.int32_t(words))
		interrupt.Restore(state)
		if res != 0 {
			f.err = 4
			return false
		}
		data = data[n:]
		address += n
	}
	return true
}

func (f *romFlash) Erase(address, count uint32) bool {
	if address%flashSector != 0 || count%flashSector != 0 || uint64(address)+uint64(count) > flashSize {
		return false
	}
	for offset := uint32(0); offset < count; offset += flashSector {
		state := interrupt.Disable()
		res := C.rom_flash_erase_sector(C.uint32_t((address + offset) / flashSector))
		interrupt.Restore(state)
		if res != 0 {
			f.err = 5
			return false
		}
	}
	return true
}
