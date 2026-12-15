//go:build wioterminal

package wio

import (
	"runtime/volatile"
	"time"
	"unsafe"
)

// The Arduino firmware keeps time in the SAMD51 RTC, which survives a reset
// (not a power loss). TinyGo's runtime resets the RTC at boot and uses it as
// its own timer, so the wall clock is kept as an offset from the uptime, and
// the last known time is written once a second to backup RAM (BKUPRAM), which
// also survives a reset but not a power loss. After a reset the clock resumes
// from that copy, about a second late; after a power loss the player sets it
// again, as with the original.

type backupClock struct {
	magic, stamp, check volatile.Register32
}

const backupMagic = 0x57474b31 // "WGK1"

var backup = (*backupClock)(unsafe.Pointer(uintptr(0x47000000)))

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
	step("clock: write backup ram")
	backup.magic.Set(0)
	step("clock: magic cleared")
	backup.stamp.Set(now)
	backup.check.Set(^now)
	backup.magic.Set(backupMagic)
	step("clock: saved")
	c.savedAt = uptimeSeconds()
}

func (c *wallClock) poll() {
	step("clock: poll")
	if c.base != 0 && uptimeSeconds() != c.savedAt {
		c.persist()
	}
}
