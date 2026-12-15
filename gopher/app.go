package gopher

// The game loop (Gopher.ino), written against Platform so the same code runs
// on the Wio Terminal, in the browser preview and in the comparison harness.

// Key order of Platform.KeyDown, as in Gopher.ino's pins[] / actions[].
var keyActions = [8]Key{KeyLeft, KeyRight, KeyUp, KeyDown, KeyConfirm, KeyBack, KeyMiddle, KeyMenu}

// Platform is everything the loop needs from the board.
type Platform interface {
	Millis() uint32
	Delay(ms uint32)
	// KeyDown reports whether key i (5-way left, right, up, down, press,
	// then buttons C, B, A) is held.
	KeyDown(i int) bool
	LightRaw() uint32       // analogRead(WIO_LIGHT), 12-bit
	MicEnvelope() float32   // peak-to-peak of 48 microphone reads
	Seed() uint32           // analogRead(WIO_LIGHT)^micros()
	DeviceIdentity() uint64 // the SAMD51 serial number words
	AccelBegin() bool
	AccelSample() (x, y, z float32, ok bool)
	// RTC: RTCNow is the hardware clock (0 or garbage when it was lost),
	// CompiledAt is the firmware build time used as a starting guess.
	RTCNow() uint32
	RTCSet(stamp uint32)
	CompiledAt() uint32
	Tone(hz, ms uint32)
	NoTone()
	SetBacklight(percent uint8)
	// Flash returns the QSPI flash after initialising it; ok is false when
	// it did not answer. FlashError is the driver's last error code.
	Flash() (f Flash, ok bool)
	FlashError() uint32
	SD() Store
	Radio() Radio
	Present(f *Frame)
	SerialRead() (b byte, ok bool)
	SerialWrite(p []byte)
}

// GameClock is Hardware.h's Clock over Platform's RTC.
type GameClock struct {
	p       Platform
	Resumed bool
}

func (c *GameClock) Begin(saved uint32) uint32 {
	current := c.p.RTCNow()
	compiled := c.p.CompiledAt()
	c.Resumed = ValidClock(current) && (saved == 0 || current >= saved)
	if c.Resumed {
		return current
	}
	if saved > compiled {
		return saved
	}
	return compiled
}

func (c *GameClock) Set(stamp uint32) {
	c.p.RTCSet(stamp)
	c.Resumed = true
}

func (c *GameClock) Now() uint32 { return c.p.RTCNow() }

// Sound effects (Audio.h).
type Sound uint8

const (
	SoundFeed Sound = iota
	SoundPet
	SoundSleep
	SoundWake
	SoundCatch
	SoundFinish
	SoundGrow
	SoundStart
	SoundClick
	SoundClear
	SoundMiss
)

type Note struct{ Hz, Ms uint16 }

var soundNotes = [...][]Note{
	SoundFeed:   {{784, 65}, {988, 85}},
	SoundPet:    {{659, 60}, {784, 90}},
	SoundSleep:  {{659, 80}, {523, 110}},
	SoundWake:   {{523, 70}, {784, 90}},
	SoundCatch:  {{1047, 45}},
	SoundFinish: {{784, 70}, {988, 70}, {1175, 120}},
	SoundGrow:   {{523, 90}, {659, 90}, {784, 90}, {1047, 170}},
	SoundStart:  {{659, 60}, {880, 80}},
	SoundClick:  {{1568, 18}},
	SoundClear:  {{784, 70}, {988, 70}, {1175, 70}, {1568, 120}, {2093, 240}},
	SoundMiss:   {{392, 90}, {262, 160}},
}

type Audio struct {
	p           Platform
	notes       []Note
	index       int
	at          uint32
	initialized bool
	Enabled     bool
}

func (a *Audio) Stop() {
	a.notes = nil
	if a.initialized {
		a.p.NoTone()
	}
}

func (a *Audio) Play(sound Sound, now uint32) {
	if !a.Enabled {
		return
	}
	a.notes = soundNotes[sound]
	a.index = 0
	a.at = now
	a.initialized = true
	a.p.Tone(uint32(a.notes[0].Hz), uint32(a.notes[0].Ms))
}

func (a *Audio) Update(now uint32) {
	if a.notes == nil || !Elapsed(now, a.at, uint32(a.notes[a.index].Ms)+25) {
		return
	}
	a.index++
	if a.index == len(a.notes) {
		a.notes = nil
		return
	}
	a.at = now
	a.p.Tone(uint32(a.notes[a.index].Hz), uint32(a.notes[a.index].Ms))
}

// Trace, when set (the firmware's "trace" build), is called at each step of
// Setup and Loop, to find where the board stops.
var Trace func(step string)

func trace(step string) {
	if Trace != nil {
		Trace(step)
	}
}

// Game holds Gopher.ino's globals.
type Game struct {
	p          Platform
	Screen     Frame
	Model      Model
	Ui         Ui
	Social     Social
	Activity   Activity
	clock      GameClock
	flash      Flash
	journal    Journal
	sd         SdBackup
	radio      Radio
	audio      Audio
	idle       DisplayIdle
	keys       [8]Button
	brightness uint8

	frameAt, sensorAt, ambientAt, saveAt, beatAt, sensorRetryAt uint32
	observedGeneration                                          uint32
	advertisedStage                                             Stage
	storageReady, restoredFromSave                              bool

	out serialOut
}

func saveBase() uint32 {
	if QuickLifecycle {
		return ReviewSaveBase
	}
	return NormalSaveBase
}

// Setup is Gopher.ino's setup(). g must not move afterwards.
func (g *Game) Setup(p Platform) {
	// Fields are set one by one: a Game literal would need ~100 KB of heap.
	trace("setup: reset")
	*g = Game{}
	g.p = p
	g.Activity = NewActivity()
	g.Ui.Init()
	g.brightness = 100
	g.advertisedStage = StageWaiting
	g.Model.Reset()
	g.clock.p = p
	g.audio = Audio{p: p, Enabled: true}
	g.radio = p.Radio()
	g.out.p = p
	trace("setup: sd init")
	g.sd.Init(p.SD(), p.Millis)
	trace("setup: backlight")
	p.SetBacklight(100)

	trace("flash")
	g.flash, g.storageReady = p.Flash()
	if g.flash == nil {
		g.flash = noFlash{}
	}
	g.journal.Init(g.flash, saveBase())
	m := &g.Model
	loaded := g.storageReady && g.journal.Load(m)
	trace("sd")
	g.sd.Begin(p.DeviceIdentity(), QuickLifecycle, p.Millis())
	if !loaded {
		loaded = g.sd.Load(m)
	}
	if !loaded && g.storageReady && QuickLifecycle {
		var normal Journal
		normal.Init(g.flash, NormalSaveBase)
		loaded = normal.Load(m)
	}
	g.restoredFromSave = loaded
	g.backupStatus()
	if !loaded {
		m.Reset()
	}
	saved := uint32(0)
	if loaded {
		saved = m.Now
	}
	now := g.clock.Begin(saved)
	if !loaded {
		m.Begin(now, p.Seed(), p.DeviceIdentity())
	}
	if QuickLifecycle && loaded {
		RestartLifeStage(m, now, &ReviewTimings)
	}
	if loaded && g.clock.Resumed {
		m.Advance(now, false, false, ActiveTimings())
	}
	trace("accel")
	g.Ui.SensorOK = p.AccelBegin()
	g.Ui.Boot(m, !loaded || !g.clock.Resumed, now)
	g.Ui.Dirty = true
	g.idle.Begin(p.Millis())
	g.saveAt = p.Millis()
	if m.Settings.Configured != 0 && !g.Ui.ClockRequired {
		m.DiscoverEgg()
	}
	trace("render")
	g.updateRoomMotion(p.Millis())
	g.render(p.Millis())
	trace("setup done")
}

func (g *Game) render(ms uint32) {
	Render(&g.Screen, &g.Model, &g.Ui, &g.Social, &g.Activity, ms)
	g.p.Present(&g.Screen)
}

func (g *Game) backupStatus() {
	g.Ui.SDAvailable = g.sd.Mounted()
	g.Ui.SDBackupOK = g.sd.OK()
	g.Ui.SDBackupError = g.sd.Failed()
}

func (g *Game) saveGame() {
	g.Ui.SaveError = !g.storageReady || !g.journal.Save(&g.Model)
	g.sd.Save(&g.Model)
	g.backupStatus()
	if !g.Ui.SaveError {
		g.Ui.Dirty = false
	}
	g.saveAt = g.p.Millis()
}

func (g *Game) finishDebug(accuracy float32, ms uint32, timedOut bool) {
	g.Activity.FinishDebug(&g.Model, accuracy, ms, timedOut)
	if g.Model.Settings.Sound != 0 {
		if g.Activity.Result != 0 {
			g.audio.Play(SoundCatch, ms)
		} else {
			g.audio.Play(SoundMiss, ms)
		}
	}
	g.Ui.Dirty = true
}

func (g *Game) finishBalance(ms uint32, eligible bool) {
	g.Activity.FinishBalance(&g.Model, ms, eligible)
	if g.Activity.BalanceCleared && g.Model.Settings.Sound != 0 {
		g.audio.Play(SoundClear, ms)
	}
	g.Ui.Dirty = true
}

func (g *Game) runActivity(ms uint32) {
	a, m, ui := &g.Activity, &g.Model, &g.Ui
	if a.Round == RoundNone {
		return
	}
	if a.Round == RoundCatchResult {
		if !m.CanSocialize() {
			*a = NewActivity()
			ui.Home()
		}
		return
	}
	switch {
	case a.Counting():
		if (a.Round == RoundBalanceCountdown || a.Round == RoundCatchCountdown) && ui.SensorOK && Elapsed(ms, a.Started, 2500) {
			a.Center += BalanceTilt(&ui.Sensors.Motion)
			a.Samples++
		}
		if a.Round == RoundDebugCountdown {
			a.Breath.Calibrate(g.p.MicEnvelope())
		}
		if Elapsed(ms, a.Started, 3000) {
			debugging := a.Round == RoundDebugCountdown
			catching := a.Round == RoundCatchCountdown
			if debugging && m.StartDebug() != ResultOk {
				*a = NewActivity()
				ui.Home()
				return
			}
			// Reserve the retry time before the attempt so a reboot cannot retry it.
			if debugging {
				g.saveGame()
				ms = g.p.Millis()
			}
			if !debugging && a.Samples != 0 {
				a.Center /= float32(a.Samples)
			}
			switch {
			case debugging:
				a.Round = RoundDebug
			case catching:
				a.Round = RoundCatch
			default:
				a.Round = RoundBalance
			}
			a.Started, a.Updated = ms, ms
		}
	case a.Round == RoundCatch:
		if !ui.SensorOK || !m.CanSocialize() || g.Social.Phase != PhaseIdle {
			a.FinishCatch(m, ms)
			ui.Dirty = true
			g.saveGame()
			*a = NewActivity()
			ui.Home()
			return
		}
		dt := float32(ms-a.Updated) / 1000
		a.Updated = ms
		previous := a.Letters.Score
		a.Letters.Update((BalanceTilt(&ui.Sensors.Motion)-a.Center)*1.8, dt)
		if a.Letters.Failed {
			a.FinishCatch(m, ms)
			ui.Dirty = true
			g.saveGame()
			if m.Settings.Sound != 0 {
				if a.CatchRecord {
					g.audio.Play(SoundClear, g.p.Millis())
				} else {
					g.audio.Play(SoundMiss, g.p.Millis())
				}
			}
		} else if previous != a.Letters.Score && m.Settings.Sound != 0 {
			if a.Letters.Mask != 0 {
				g.audio.Play(SoundCatch, ms)
			} else {
				g.audio.Play(SoundFinish, ms)
			}
		}
	case a.Round == RoundBalance:
		if !ui.SensorOK || !m.CanSocialize() {
			g.finishBalance(ms, false)
			return
		}
		dt := float32(ms-a.Updated) / 1000
		a.Updated = ms
		a.Balance.Update((BalanceTilt(&ui.Sensors.Motion)-a.Center)*1.8, dt)
		if a.Balance.Done() {
			g.finishBalance(ms, true)
		}
	case a.Round == RoundDebug:
		timedOut := Elapsed(ms, a.Started, 10000)
		if !m.Alive() || m.Sleeping() || timedOut {
			g.finishDebug(0, ms, timedOut)
			return
		}
		if a.Breath.Sample(g.p.MicEnvelope(), ms) {
			g.finishDebug(a.Flies.Accuracy(uint32(m.Pet.Bugs), a.Breath.LoudSince), ms, false)
		}
	default:
		if Elapsed(ms, a.Started, a.Duration()) {
			*a = NewActivity()
			ui.Home()
		}
	}
}

func (g *Game) handleIntent(ms uint32) {
	m, ui, social, radio := &g.Model, &g.Ui, &g.Social, g.radio
	intent := ui.Intent
	ui.Intent = IntentNone
	if intent == IntentNone {
		return
	}
	if intent == IntentRadio {
		if !social.Enabled && social.Phase != PhaseIdle {
			msg := social.Packet(m, MessageLeave)
			radio.Send(&msg)
			social.End(m)
		}
		radio.SetEnabled(social.Enabled, m)
		if ui.Page == PagePeers && social.Enabled {
			intent = IntentScan
		}
	}
	switch intent {
	case IntentScan:
		ui.Scanning = true
		g.render(ms)
		ui.PeerCount = radio.Scan(&ui.Peers, m.ID)
		ui.Scanning = false
		ui.Cursor = 0
	case IntentInvite:
		msg := social.Packet(m, MessageInvite)
		if !radio.Connect(ui.ChosenPeer) || !radio.Send(&msg) {
			social.End(m)
			radio.Disconnect()
			radio.Advertise(m)
			ui.Home()
			ui.Say("つながらなかったよ", ms)
		}
	case IntentAccept:
		msg := social.Packet(m, MessageAccept)
		radio.Send(&msg)
	case IntentReject, IntentLeave:
		kind := MessageLeave
		if intent == IntentReject {
			kind = MessageReject
		}
		msg := social.Packet(m, kind)
		radio.Send(&msg)
		social.End(m)
		radio.Disconnect()
		radio.Advertise(m)
		ui.Home()
		ui.Dirty = true
	}
}

func (g *Game) updateSocial(ms uint32) {
	m, ui, social, radio := &g.Model, &g.Ui, &g.Social, g.radio
	if !social.Enabled {
		return
	}
	old := social.Phase
	var incoming Message
	for radio.Receive(&incoming) {
		if incoming.Kind == MessageInvite && g.Activity.Round != RoundNone {
			continue
		}
		previouslyIdle := social.Phase == PhaseIdle
		if !social.Receive(m, &incoming) {
			continue
		}
		if incoming.Kind == MessageAccept {
			msg := social.Packet(m, MessageReady)
			radio.Send(&msg)
		}
		if previouslyIdle && social.Phase == PhaseIncoming {
			ui.Page = PageIncoming
			g.idle.Notify(ms)
		}
	}
	goodbye := social.Packet(m, MessageLeave)
	recorded := social.Recorded
	social.Tick(m)
	if !recorded && social.Recorded {
		ui.Dirty = true
	}
	if radio.Lost() && social.Phase != PhaseIdle {
		social.End(m)
	}
	if old != PhaseIdle && social.Phase == PhaseIdle {
		radio.Send(&goodbye)
		radio.Disconnect()
		radio.Advertise(m)
		ui.Home()
		ui.Dirty = true
	}
	if social.Phase != PhaseIdle && Elapsed(ms, g.beatAt, 1000) {
		g.beatAt = ms
		msg := social.Packet(m, MessageBeat)
		radio.Send(&msg)
	}
	ui.SyncVisit(social)
	if g.advertisedStage != m.Pet.Stage || g.observedGeneration != m.Generation {
		g.advertisedStage = m.Pet.Stage
		g.observedGeneration = m.Generation
		radio.Advertise(m)
	}
}

func (g *Game) input(ms uint32) {
	m, ui := &g.Model, &g.Ui
	var presses [8]bool
	down := false
	for i := range g.keys {
		presses[i] = g.keys[i].Update(g.p.KeyDown(i), ms, ui.Page == PageClock && i < 4)
		down = down || g.keys[i].Stable
	}
	wasAsleep := g.idle.Asleep
	if g.Activity.CatchActive() {
		g.idle.Notify(ms)
	}
	allow := g.idle.Update(ms, down, m.Settings.AutoOff != 0 && m.Settings.Configured != 0 && !ui.ClockRequired && !g.Activity.CatchActive())
	if wasAsleep && !g.idle.Asleep {
		if g.Activity.Round == RoundCatchResult {
			g.Activity = NewActivity()
		}
		if ui.ClockRequired {
			ui.OpenClock(m, ui.Clock.Timestamp())
		} else {
			ui.Home()
			m.DiscoverEgg()
		}
	}
	pressed := false
	for i, press := range presses {
		if !press {
			continue
		}
		enabled := ui.KeyEnabled(keyActions[i], &g.Social)
		pressed = pressed || enabled
		if allow && enabled {
			ui.Key(keyActions[i], m, &g.Social, &g.Activity, ms)
		}
	}
	g.audio.Enabled = m.Settings.Sound != 0
	if pressed {
		g.audio.Play(SoundClick, ms)
	}
}

func (g *Game) notifications(ms uint32) {
	m, ui := &g.Model, &g.Ui
	if ui.ClockRequired || m.Sleeping() || g.Social.Phase != PhaseIdle || g.Activity.Round != RoundNone ||
		m.Settings.Configured == 0 || ui.Page == PageSprites {
		return
	}
	events := m.TakeEvents()
	if events&EventFound != 0 && (!m.Alive() || m.Pet.Bugs != 0) {
		m.PendingEvents |= EventFound
		events &^= EventFound
	}
	if events == 0 {
		return
	}
	if g.idle.Asleep {
		ui.Home()
	}
	g.idle.Notify(ms)
	ui.Dirty = true
	if events&(EventEvolved|EventHatched) != 0 {
		g.Activity.Start(RoundEvolution, ms)
		ui.Page = PageActivity
	}
	if events&EventDied != 0 {
		g.Activity = NewActivity()
		ui.Home()
	}
	if events&EventFound != 0 {
		if events&(EventEvolved|EventHatched|EventDied) != 0 {
			m.PendingEvents |= EventFound
		} else {
			ui.Home()
			ui.FoundItem = m.Souvenirs.Last
			ui.FoundCount = m.Souvenirs.Unannounced
			ui.FoundAt = ms
			m.Souvenirs.Unannounced = 0
		}
	}
	if m.Settings.Sound != 0 && AudibleEvent(events) {
		switch {
		case events&EventDied != 0:
			g.audio.Play(SoundSleep, ms)
		case events&(EventEvolved|EventHatched) != 0:
			g.audio.Play(SoundGrow, ms)
		case events&EventFound != 0:
			g.audio.Play(SoundCatch, ms)
		default:
			g.audio.Play(SoundStart, ms)
		}
	}
}

func (g *Game) updateRoomMotion(ms uint32) {
	ui := &g.Ui
	visible := ui.Page == PageHome || ui.Page == PageStatus
	finding := ui.FoundCount != 0 && !Elapsed(ms, ui.FoundAt, 4000)
	ui.RoomMotion.Update(&g.Model, ms, !visible || finding || g.idle.Asleep || g.Activity.Round != RoundNone || g.Social.Phase != PhaseIdle)
}

// Loop is one pass of Gopher.ino's loop().
func (g *Game) Loop() {
	p, m, ui := g.p, &g.Model, &g.Ui
	trace("loop")
	ms := p.Millis()
	g.audio.Enabled = m.Settings.Sound != 0
	g.audio.Update(ms)
	if !g.audio.Enabled {
		g.audio.Stop()
	}
	trace("input")
	g.input(ms)
	if ui.ClockApply {
		target := ui.Clock.Timestamp()
		m.SetClock(target, ActiveTimings())
		g.clock.Set(target)
		ui.ClockApply, ui.ClockRequired = false, false
		ui.Dirty = true
		ui.Sensors.Motion.Minute()
	}
	trace("sensors")
	if Elapsed(ms, g.sensorAt, 40) {
		g.sensorAt = ms
		if ui.SensorOK {
			if x, y, z, ok := p.AccelSample(); ok {
				measuring := !g.Activity.Game() && !g.Activity.Debugging()
				growing := !ui.ClockRequired && m.Alive() && !m.Sleeping() && g.Social.Phase != PhaseVisiting
				ui.Sensors.SampleMotion(x, y, z, measuring, ms, growing)
			} else {
				ui.SensorOK = false
				g.sensorRetryAt = ms
				ui.Sensors.Motion.ResetActivity()
			}
		} else if Elapsed(ms, g.sensorRetryAt, 5000) {
			g.sensorRetryAt = ms
			ui.SensorOK = p.AccelBegin()
		}
	}
	trace("ambient")
	if Elapsed(ms, g.ambientAt, 200) {
		g.ambientAt = ms
		ui.Sensors.SampleAmbient(p.LightRaw(), uint32(p.MicEnvelope()))
	}
	trace("advance")
	now := g.clock.Now()
	moving := false
	if !ui.ClockRequired && now/60 != m.Now/60 {
		moving = ui.Sensors.Motion.Minute()
	}
	activeMinutes := ui.Sensors.Motion.TakeActivityMinutes()
	visiting := g.Social.Phase == PhaseVisiting
	if !ui.ClockRequired {
		m.Advance(now, moving, visiting, ActiveTimings())
		m.RecordActivity(activeMinutes, visiting)
		if activeMinutes != 0 && m.Alive() && !m.Sleeping() && !visiting {
			m.CollectSouvenirs(activeMinutes, false)
			ui.Dirty = true
		}
	}
	if !g.idle.Asleep && ui.Page == PageHome && m.Settings.Configured != 0 {
		m.DiscoverEgg()
	}
	trace("activity")
	g.runActivity(ms)
	g.handleIntent(ms)
	g.updateSocial(ms)
	g.notifications(ms)
	brightness := m.Settings.Brightness
	if g.idle.Asleep {
		brightness = 0
	}
	if g.brightness != brightness {
		if brightness > 100 {
			brightness = 100
		}
		g.brightness = brightness
		p.SetBacklight(brightness)
	}
	trace("sd poll")
	g.sd.Poll(ms, g.Activity.Round == RoundNone)
	g.backupStatus()
	ms = p.Millis()
	canSave := g.Activity.Round == RoundNone || g.Activity.Round == RoundCatchCountdown || g.Activity.Round == RoundCatchResult
	retry := uint32(1000)
	if ui.SaveError {
		retry = 30000
	}
	if !ui.ClockRequired && (ui.Dirty || g.sd.Needed() || Elapsed(ms, g.saveAt, 300000)) && canSave && Elapsed(ms, g.saveAt, retry) {
		g.saveGame()
	}
	trace("frame")
	if Elapsed(ms, g.frameAt, 80) {
		g.frameAt = ms
		ui.Frame++
		g.updateRoomMotion(ms)
		if !g.idle.Asleep {
			g.render(ms)
		}
	}
	trace("serial")
	g.diagnostics()
	p.Delay(2)
}

type noFlash struct{}

func (noFlash) Read(uint32, []byte) bool  { return false }
func (noFlash) Write(uint32, []byte) bool { return false }
func (noFlash) Erase(uint32, uint32) bool { return false }
