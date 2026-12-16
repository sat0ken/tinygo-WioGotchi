//go:build m5stack

package m5stack

import (
	"runtime/volatile"
	"time"
	"unsafe"
)

// The M5Stack Basic and Gray have no clock chip. As on the Wio Terminal
// port, the wall clock is an offset from the uptime, and the last known time
// is written once a second to RTC slow memory, which keeps its contents over
// a software or watchdog reset but not a power loss. After a power loss (and
// on boards where the reset button cuts power to the chip) the clock screen
// asks for the time, as the original does when its clock is lost.

type backupClock struct {
	magic, stamp, check volatile.Register32
}

const backupMagic = 0x57474b31 // "WGK1"

// The last 16 bytes of the 8 KiB RTC slow memory.
var backup = (*backupClock)(unsafe.Pointer(uintptr(0x50000000 + 8192 - 16)))

type wallClock struct {
	base    uint32 // wall time at boot uptime zero; 0 = unknown
	savedAt uint32
}

func uptimeSeconds() uint32 { return uint32(time.Since(bootTime) / time.Second) }

func (c *wallClock) begin() {
	if backup.magic.Get() == backupMagic && backup.check.Get() == ^backup.stamp.Get() {
		// Boot takes about a second; count it so the clock does not lag.
		c.base = backup.stamp.Get() + 1 - uptimeSeconds()
	}
}

func (c *wallClock) now() uint32 {
	if c.base == 0 {
		return 0
	}
	return c.base + uptimeSeconds()
}

func (c *wallClock) set(stamp uint32) {
	c.base = stamp - uptimeSeconds()
	c.persist()
}

func (c *wallClock) persist() {
	now := c.now()
	if now == 0 {
		return
	}
	backup.magic.Set(0)
	backup.stamp.Set(now)
	backup.check.Set(^now)
	backup.magic.Set(backupMagic)
	c.savedAt = uptimeSeconds()
}

func (c *wallClock) poll() {
	if c.base != 0 && uptimeSeconds() != c.savedAt {
		c.persist()
	}
}
