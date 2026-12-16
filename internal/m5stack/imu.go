//go:build m5stack

package m5stack

import "machine"

// The Gray has an MPU6886 (or, on early units, an MPU9250) at 0x68 on the
// internal I2C bus (GPIO21/22); the Basic has none, and then the motion
// games say 「センサーを たしかめてね」 as on a Wio Terminal whose sensor fails.
// Both chips keep the accelerometer at the same registers. Set to +/-2 g
// and returned in g like the Wio Terminal's LIS3DH, so the game's tuning
// carries over.

const (
	imuAddress  = 0x68
	regWhoAmI   = 0x75
	regPower1   = 0x6b
	regAccelCfg = 0x1c
	regAccelX   = 0x3b
)

type imu struct {
	configured, ok bool
	buf            [6]byte
}

func (m *imu) write(reg, value byte) bool {
	m.buf[0], m.buf[1] = reg, value
	return machine.I2C0.Tx(imuAddress, m.buf[:2], nil) == nil
}

func (m *imu) read(reg byte, n int) bool {
	m.buf[0] = reg
	return machine.I2C0.Tx(imuAddress, m.buf[:1], m.buf[:n]) == nil
}

func (m *imu) begin() bool {
	if !m.configured {
		if machine.I2C0.Configure(machine.I2CConfig{SDA: machine.SDA_PIN, SCL: machine.SCL_PIN, Frequency: 400000}) != nil {
			return false
		}
		m.configured = true
	}
	m.ok = false
	if !m.read(regWhoAmI, 1) {
		return false
	}
	switch m.buf[0] {
	case 0x19, 0x71, 0x73: // MPU6886, MPU9250, MPU9255
	default:
		return false
	}
	if !m.write(regPower1, 0x01) || !m.write(regAccelCfg, 0x00) {
		return false
	}
	m.ok = true
	return true
}

// sample returns the acceleration in the Wio Terminal's axes as the game
// expects them: with the screen up, lowering the right edge makes y negative.
// x and z only feed the movement detector, which looks at changes.
func (m *imu) sample() (x, y, z float32, ok bool) {
	if !m.ok || !m.read(regAccelX, 6) {
		return 0, 0, 0, false
	}
	ax := float32(int16(uint16(m.buf[0])<<8 | uint16(m.buf[1])))
	ay := float32(int16(uint16(m.buf[2])<<8 | uint16(m.buf[3])))
	az := float32(int16(uint16(m.buf[4])<<8 | uint16(m.buf[5])))
	// 16384 counts per g at +/-2 g.
	const scale = 1.0 / 16384
	return ay * scale * imuSignY, ax * scale * imuSignX, az * scale, true
}

// The chip's X axis runs along the long side of the screen, taken here to
// point right. Not yet checked on a Gray: flip imuSignX if the balance game
// leans the wrong way.
const (
	imuSignX = 1
	imuSignY = 1
)
