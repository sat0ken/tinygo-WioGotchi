//go:build wioterminal

package wio

import (
	"device/arm"
	"device/sam"
	"machine"
	"runtime/interrupt"
	"runtime/volatile"
)

// Backlight.h: LCD_BACKLIGHT (PC05) shares TCC0 with the buzzer, so the
// brightness is a ~1.2 kHz software PWM driven by TC1 interrupts, as in the
// Arduino firmware. The buzzer keeps TCC0 to itself.

var backlightPercent volatile.Register8

func backlightBegin() {
	pin := machine.LCD_BACKLIGHT
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	pin.High()
	backlightPercent.Set(100)
	irq := interrupt.New(sam.IRQ_TC1, backlightInterrupt)
	irq.Disable()
	sam.MCLK.APBAMASK.SetBits(sam.MCLK_APBAMASK_TC1_)
	// TC0 and TC1 share GCLK channel 9; use GCLK0 like the Arduino core.
	sam.GCLK.PCHCTRL[9].Set((sam.GCLK_PCHCTRL_GEN_GCLK0 << sam.GCLK_PCHCTRL_GEN_Pos) | sam.GCLK_PCHCTRL_CHEN)
	for !sam.GCLK.PCHCTRL[9].HasBits(sam.GCLK_PCHCTRL_CHEN) {
	}
	step("backlight: reset")
	tc := sam.TC1_COUNT8
	tc.CTRLA.Set(sam.TC_COUNT8_CTRLA_SWRST)
	for tc.SYNCBUSY.HasBits(sam.TC_COUNT8_SYNCBUSY_SWRST) || tc.CTRLA.HasBits(sam.TC_COUNT8_CTRLA_SWRST) {
	}
	step("backlight: mode")
	tc.CTRLA.Set(sam.TC_COUNT8_CTRLA_MODE_COUNT8<<sam.TC_COUNT8_CTRLA_MODE_Pos |
		sam.TC_COUNT8_CTRLA_PRESCALER_DIV1024<<sam.TC_COUNT8_CTRLA_PRESCALER_Pos)
	tc.WAVE.Set(sam.TC_COUNT8_WAVE_WAVEGEN_NPWM << sam.TC_COUNT8_WAVE_WAVEGEN_Pos)
	tc.PER.Set(99)
	tc.CC[0].Set(100)
	for tc.SYNCBUSY.Get() != 0 {
	}
	step("backlight: irq")
	tc.INTFLAG.Set(sam.TC_COUNT8_INTFLAG_OVF | sam.TC_COUNT8_INTFLAG_MC0)
	tc.INTENSET.Set(sam.TC_COUNT8_INTENSET_OVF | sam.TC_COUNT8_INTENSET_MC0)
	irq.SetPriority(0x80)
	tc.CTRLA.SetBits(sam.TC_COUNT8_CTRLA_ENABLE)
	for tc.SYNCBUSY.HasBits(sam.TC_COUNT8_SYNCBUSY_ENABLE) {
	}
	step("backlight: enable irq")
	irq.Enable()
}

func backlightSet(value uint8) {
	irq := interrupt.New(sam.IRQ_TC1, backlightInterrupt)
	irq.Disable()
	if value > 100 {
		value = 100
	}
	backlightPercent.Set(value)
	tc := sam.TC1_COUNT8
	tc.CC[0].Set(value)
	for tc.SYNCBUSY.HasBits(sam.TC_COUNT8_SYNCBUSY_CC0) {
	}
	tc.INTFLAG.Set(sam.TC_COUNT8_INTFLAG_OVF | sam.TC_COUNT8_INTFLAG_MC0)
	arm.ClearPendingIRQ(sam.IRQ_TC1)
	machine.LCD_BACKLIGHT.Set(value != 0)
	irq.Enable()
}

func backlightInterrupt(interrupt.Interrupt) {
	tc := sam.TC1_COUNT8
	flags := tc.INTFLAG.Get()
	tc.INTFLAG.Set(flags)
	percent := backlightPercent.Get()
	if flags&sam.TC_COUNT8_INTFLAG_OVF != 0 {
		machine.LCD_BACKLIGHT.Set(percent != 0)
	}
	if flags&sam.TC_COUNT8_INTFLAG_MC0 != 0 && percent < 100 {
		machine.LCD_BACKLIGHT.Low()
	}
}
