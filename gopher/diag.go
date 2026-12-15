package gopher

// Serial diagnostics (Gopher.ino's diagnostics()). The output is byte for
// byte what the Arduino firmware prints, so existing scripts keep working.

type serialOut struct {
	p   Platform
	buf [64]byte
	n   int
	row [ScreenWidth * 3]byte
}

func (o *serialOut) flush() {
	if o.n != 0 {
		o.p.SerialWrite(o.buf[:o.n])
		o.n = 0
	}
}

func (o *serialOut) byte(c byte) {
	if o.n == len(o.buf) {
		o.flush()
	}
	o.buf[o.n] = c
	o.n++
}

func (o *serialOut) s(v string) {
	for i := 0; i < len(v); i++ {
		o.byte(v[i])
	}
}

func (o *serialOut) u(v uint32) {
	digits := uint32(1)
	for rest := v / 10; rest != 0; rest /= 10 {
		digits *= 10
	}
	for ; digits != 0; digits /= 10 {
		o.byte(byte('0' + v/digits%10))
	}
}

func (o *serialOut) i(v int32) {
	if v < 0 {
		o.byte('-')
		o.u(uint32(-v))
		return
	}
	o.u(uint32(v))
}

func (o *serialOut) b(v bool) {
	if v {
		o.s("true")
	} else {
		o.s("false")
	}
}

// f is Arduino's Print::printFloat: round half up at the last digit, then
// print the integer part and each digit by truncation (in double).
func (o *serialOut) f(value float32, digits int) {
	number := float64(value)
	if number != number {
		o.s("nan")
		return
	}
	if number > 1.7976931348623157e308 || number < -1.7976931348623157e308 {
		o.s("inf")
		return
	}
	if number > 4294967040.0 || number < -4294967040.0 {
		o.s("ovf")
		return
	}
	if number < 0 {
		o.byte('-')
		number = -number
	}
	rounding := 0.5
	for i := 0; i < digits; i++ {
		rounding /= 10.0
	}
	number += rounding
	integer := uint32(number)
	remainder := number - float64(integer)
	o.u(integer)
	if digits > 0 {
		o.byte('.')
	}
	for ; digits > 0; digits-- {
		remainder *= 10.0
		d := uint32(remainder)
		o.u(d)
		remainder -= float64(d)
	}
}

func (o *serialOut) ln() {
	o.s("\r\n")
	o.flush()
}

func (g *Game) diagnostics() {
	command, ok := g.p.SerialRead()
	if !ok {
		return
	}
	m, ui, o := &g.Model, &g.Ui, &g.out
	if command == 'G' {
		granted := !ui.ClockRequired && g.Activity.Round == RoundNone && AdminGrantSouvenirs(m)
		if granted {
			ui.Dirty = true
			g.saveGame()
		}
		o.s("{\"souvenirsGranted\":")
		o.b(granted)
		o.s("}")
		o.ln()
	}
	// Explicit owner maintenance; the admin screens themselves remain read-only.
	if command == 'M' {
		cleared := !ui.ClockRequired && g.Activity.Round == RoundNone && AdminClearMovement(m)
		if cleared {
			ui.Sensors.Motion.ResetActivity()
			ui.Sensors.Motion.TakeActivityMinutes()
			ui.Dirty = true
			g.saveGame()
		}
		o.s("{\"movementCleared\":")
		o.b(cleared)
		o.s("}")
		o.ln()
	}
	if command == 'S' {
		g.status()
	}
	if QuickLifecycle && command >= '0' && command <= '9' {
		ui.Page = PageSprites
		ui.Cursor = int(command - '0')
		ui.Field = 0
		g.idle.Notify(g.p.Millis())
		g.frameAt = g.p.Millis() - 80
	}
	if QuickLifecycle && command == 'J' && ui.Page == PageSprites {
		ui.Field = (ui.Field + 1) % 5
		g.idle.Notify(g.p.Millis())
		g.frameAt = g.p.Millis() - 80
	}
	if QuickLifecycle && (command == 'C' || (command == 'N' && ui.Page == PageCredits)) {
		if command == 'C' {
			ui.Cursor = 0
		} else {
			ui.Cursor = (ui.Cursor + 1) % int(CreditsPages)
		}
		ui.Page = PageCredits
		g.idle.Notify(g.p.Millis())
		g.frameAt = g.p.Millis() - 80
	}
	if QuickLifecycle && command == 'X' {
		ui.Home()
		ui.Boot(m, false, 0)
		g.idle.Notify(g.p.Millis())
		g.frameAt = g.p.Millis() - 80
	}
	if QuickLifecycle && command == 'W' {
		g.saveGame()
	}
	if QuickLifecycle && command == 'R' {
		born, since := m.Pet.Born, m.Pet.Since
		RestartLifeStage(m, m.Now, &NormalTimings)
		var normal Journal
		normal.Init(g.flash, NormalSaveBase)
		copied := g.storageReady && normal.Save(m)
		m.Pet.Born, m.Pet.Since = born, since
		o.s("{\"normalCopyOk\":")
		o.b(copied)
		o.s(",\"generation\":")
		o.u(m.Generation)
		o.s(",\"saveError\":")
		o.u(uint32(normal.Error()))
		o.s("}")
		o.ln()
	}
	if command == 'P' {
		g.dumpScreen()
	}
}

func (g *Game) status() {
	m, ui, o, s := &g.Model, &g.Ui, &g.out, &g.Ui.Sensors
	o.s("{\"game\":\"gopher-v2\",\"stage\":")
	o.u(uint32(m.Pet.Stage))
	o.s(",\"generation\":")
	o.u(m.Generation)
	o.s(",\"quickLifecycle\":")
	o.b(QuickLifecycle)
	o.s(",\"form\":")
	o.u(uint32(m.Pet.Form))
	o.s(",\"clock\":")
	o.u(m.Now)
	o.s(",\"clockNeedsInput\":")
	o.b(ui.ClockRequired)
	o.s(",\"health\":")
	o.i(m.Pet.Health)
	o.s(",\"food\":")
	o.i(m.Pet.Food)
	o.s(",\"joy\":")
	o.i(m.Pet.Joy)
	o.s(",\"poop\":")
	o.u(uint32(m.Pet.Poop))
	o.s(",\"schema\":")
	o.u(m.Schema)
	o.s(",\"catchBest\":")
	o.u(m.CatchBest)
	o.s(",\"page\":")
	o.u(uint32(ui.Page))
	o.s(",\"round\":")
	o.u(uint32(g.Activity.Round))
	o.s(",\"catchScore\":")
	o.u(g.Activity.Letters.Score)
	o.s(",\"catchPlayer\":")
	o.f(g.Activity.Letters.Player, 2)
	o.s(",\"bugs\":")
	o.u(uint32(m.Pet.Bugs))
	o.s(",\"illnessRiskMinutes\":")
	o.u(uint32(m.Pet.Risk))
	o.s(",\"bugGrowthMinutes\":")
	o.u(uint32(m.Pet.BugMinutes))
	o.s(",\"displayAsleep\":")
	o.b(g.idle.Asleep)
	o.s(",\"brightness\":")
	o.u(uint32(g.brightness))
	o.s(",\"storageOk\":")
	o.b(g.storageReady && !ui.SaveError)
	o.s(",\"flashReady\":")
	o.b(g.storageReady)
	o.s(",\"restoredFromSave\":")
	o.b(g.restoredFromSave)
	o.s(",\"saveError\":")
	o.u(uint32(g.journal.Error()))
	o.s(",\"flashError\":")
	o.u(g.p.FlashError())
	o.s(",\"saveRegion\":")
	o.u(g.journal.Region())
	o.s(",\"sdMounted\":")
	o.b(g.sd.Mounted())
	o.s(",\"sdBackupOk\":")
	o.b(g.sd.OK())
	o.s(",\"restoredFromSD\":")
	o.b(g.sd.Restored)
	o.s(",\"sdError\":")
	o.u(uint32(g.sd.Error()))
	o.s(",\"sdRevision\":")
	o.u(g.sd.Revision())
	o.s(",\"sdDirectory\":\"")
	o.s(g.sd.Directory())
	o.byte('"')
	o.s(",\"sensorOk\":")
	o.b(ui.SensorOK)
	o.s(",\"accelX\":")
	o.f(s.Motion.X, 4)
	o.s(",\"accelY\":")
	o.f(s.Motion.Y, 4)
	o.s(",\"accelZ\":")
	o.f(s.Motion.Z, 4)
	o.s(",\"motionDelta\":")
	o.f(s.Motion.Delta, 4)
	o.s(",\"motionSamples\":")
	o.u(uint32(s.Motion.MovingSamples))
	o.s(",\"lastMotionSamples\":")
	o.u(uint32(s.Motion.LastMinuteSamples))
	o.s(",\"lastMinuteMoving\":")
	o.b(s.Motion.LastMinuteMoving)
	o.s(",\"continuousMotionMillis\":")
	o.u(s.Motion.ActivityMillis)
	o.s(",\"movementMinutes\":[")
	for i := 0; i < 4; i++ {
		if i != 0 {
			o.byte(',')
		}
		o.u(uint32(m.Pet.Traits.Movement[i]))
	}
	o.byte(']')
	o.s(",\"lightRaw\":")
	o.u(uint32(s.LightRaw))
	o.s(",\"soundRaw\":")
	o.u(uint32(s.SoundRaw))
	o.s(",\"lightLevel\":")
	o.u(Percent(s.LightLevel))
	o.s(",\"soundLevel\":")
	o.u(Percent(s.SoundLevel))
	o.s(",\"roomX\":")
	o.f(ui.RoomMotion.X, 2)
	o.s(",\"roomY\":")
	o.f(ui.RoomMotion.Feet, 2)
	o.s(",\"roomMoving\":")
	o.b(ui.RoomMotion.Walking)
	o.s(",\"adminEnabled\":")
	o.b(AdminEnabled(m))
	o.s(",\"souvenirCounts\":[")
	for i := 0; i < SouvenirCount; i++ {
		if i != 0 {
			o.byte(',')
		}
		o.u(uint32(m.Souvenirs.Counts[i]))
	}
	o.s("],\"souvenirDisplay\":[")
	for i := 0; i < SouvenirSlots; i++ {
		if i != 0 {
			o.byte(',')
		}
		o.u(uint32(m.Souvenirs.Displayed[i]))
	}
	o.s("],\"souvenirWalked\":")
	o.u(uint32(m.Souvenirs.Walked))
	o.s(",\"souvenirTarget\":")
	o.u(uint32(m.Souvenirs.Target))
	o.s(",\"souvenirsToday\":")
	o.u(uint32(m.Souvenirs.Today))
	o.s(",\"frame\":")
	o.u(ui.Frame)
	o.s("}")
	o.ln()
}

// dumpScreen sends the frame as a binary PPM, expanded like readPixel().
func (g *Game) dumpScreen() {
	o := &g.out
	o.s("P6\n320 240\n255\n")
	o.flush()
	row := &o.row
	for y := 0; y < ScreenHeight; y++ {
		for x := 0; x < ScreenWidth; x++ {
			c := uint32(g.Screen.ReadPixel(x, y))
			row[x*3] = byte((c >> 11 & 31) * 255 / 31)
			row[x*3+1] = byte((c >> 5 & 63) * 255 / 63)
			row[x*3+2] = byte((c & 31) * 255 / 31)
		}
		g.p.SerialWrite(row[:])
	}
}
