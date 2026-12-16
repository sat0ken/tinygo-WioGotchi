//go:build m5stack

package m5stack

import "machine"

// The LCD backlight (GPIO32) on LEDC PWM1 at 5 kHz; the speaker keeps PWM0.

var (
	backlightCh uint8
	backlightOK bool
)

func backlightBegin() {
	pwm := machine.PWM1
	if pwm.Configure(machine.PWMConfig{Period: 200000}) != nil {
		machine.LCD_BL_PIN.Configure(machine.PinConfig{Mode: machine.PinOutput})
		machine.LCD_BL_PIN.High()
		return
	}
	ch, err := pwm.Channel(machine.LCD_BL_PIN)
	if err != nil {
		return
	}
	backlightCh, backlightOK = ch, true
	backlightSet(100)
}

func backlightSet(percent uint8) {
	if percent > 100 {
		percent = 100
	}
	if !backlightOK {
		machine.LCD_BL_PIN.Set(percent != 0)
		return
	}
	pwm := machine.PWM1
	pwm.Set(backlightCh, pwm.Top()*uint32(percent)/100)
}
