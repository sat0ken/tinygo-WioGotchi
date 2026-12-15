package gopher

// Balance game, breath detection, care animations (Activities.h), the
// letter-catch game (LetterCatch.h) and the flies (FlyMotion.h).

// BalanceTilt maps acceleration to tilt. Wio Terminal held with its screen up:
// lowering the right edge makes Y negative.
func BalanceTilt(a *Motion) float32 { return -a.Y }

type Balance struct {
	angle, velocity, seconds, filteredTilt float32
	fallen                                 bool
}

func tiltTarget(tilt float32) float32 {
	if fabsf(tilt) <= 0.06 {
		return 0
	}
	return copysignf((fabsf(tilt)-0.06)/0.94, tilt)
}

func (b *Balance) Update(tilt, dt float32) {
	if b.fallen || b.seconds >= BalanceGoalSeconds {
		return
	}
	dt = fminf(fmaxf(dt, 0), 0.25)
	tilt = fmaxf(-1, fminf(1, tilt))
	target := tiltTarget(tilt)
	for dt > 0 && !b.done() {
		step := fminf(fminf(dt, 0.02), BalanceGoalSeconds-b.seconds)
		b.seconds += step
		dt -= step
		b.filteredTilt += (target - b.filteredTilt) * (1 - expf(-6*step))
		progress := b.seconds / BalanceGoalSeconds
		phase := b.seconds*0.9 + b.seconds*b.seconds*0.01
		wind := (sinf(phase) + 0.55*sinf(phase*2)) * (0.09 + progress*0.7) * (1.4 + progress*0.4)
		b.velocity += (b.angle*(0.25+progress*0.5) + wind + b.filteredTilt*(0.3+progress*0.7)) * step
		b.velocity *= expf(-1.8 * step)
		b.angle += b.velocity * step
		b.fallen = b.seconds < BalanceGoalSeconds && fabsf(b.angle) > 1.0
	}
}

func (b *Balance) done() bool    { return b.fallen || b.seconds >= BalanceGoalSeconds }
func (b *Balance) cleared() bool { return !b.fallen && b.seconds >= BalanceGoalSeconds }
func (b *Balance) remaining() uint32 {
	return uint32(ceilf(fmaxf(0, BalanceGoalSeconds-b.seconds)))
}

// Done reports whether the round has ended (fallen or cleared).
func (b *Balance) Done() bool { return b.done() }

// Breath detects a blow: a sustained envelope above the countdown's ambient
// floor is needed; a single sharp spike is not a blow. Real microphone tuning
// is still required.
type Breath struct {
	ambient   float32
	LoudSince uint32
	loud      bool
}

func (b *Breath) Calibrate(peakToPeak float32) { b.ambient += 0.06 * (peakToPeak - b.ambient) }

func (b *Breath) Sample(peakToPeak float32, now uint32) bool {
	threshold := fmaxf(100, b.ambient*3.0)
	if peakToPeak < threshold {
		b.loud = false
		return false
	}
	if !b.loud {
		b.loud = true
		b.LoudSince = now
	}
	return Elapsed(now, b.LoudSince, 120)
}

type Round uint8

const (
	RoundNone Round = iota
	RoundBalanceCountdown
	RoundBalance
	RoundDebugCountdown
	RoundDebug
	RoundResult
	RoundPet
	RoundFeed
	RoundSnack
	RoundClean
	RoundRefuse
	RoundEvolution
	RoundCatchCountdown Round = 13
	RoundCatch          Round = 14
	RoundCatchResult    Round = 15
)

const (
	CleanDuration        uint32 = 3200
	CleanHopDuration     uint32 = 480
	CleanHopCount        uint32 = 3
	CleanCheerDuration          = CleanHopDuration*CleanHopCount + 160
	BalanceClearDuration uint32 = 4000
)

func cleaningMopX(elapsed uint32) int {
	if elapsed > CleanDuration {
		elapsed = CleanDuration
	}
	return -48 + int(elapsed*400/CleanDuration)
}

type Activity struct {
	Round                                        Round
	Started, Updated                             uint32
	Balance                                      Balance
	Breath                                       Breath
	Flies                                        FlySwarm
	Letters                                      LetterCatch
	catchPreviousBest                            uint32
	CatchRecord                                  bool
	Center                                       float32
	Samples                                      uint16
	cleanedPoop                                  uint16
	cleanedAfter                                 uint32
	Result                                       uint32
	balanceResult, BalanceCleared, debugTimedOut bool
}

// NewActivity is the idle activity (the C++ default constructor).
func NewActivity() Activity {
	a := Activity{}
	a.Breath.ambient = 12
	a.Flies.seed = 1
	a.Letters.init()
	return a
}

func (a *Activity) Start(kind Round, now uint32) {
	*a = NewActivity()
	a.Round = kind
	a.Started = now
	a.Updated = now
	a.Flies.begin(now)
}

func (a *Activity) startCatch(m *Model, now uint32) {
	a.Start(RoundCatchCountdown, now)
	a.Letters.begin(uint32(m.ID) ^ uint32(m.ID>>32) ^ m.Now ^ now ^ 0xa2b7d143)
	a.catchPreviousBest = m.CatchBest
}

func (a *Activity) FinishCatch(m *Model, now uint32) {
	if a.Round != RoundCatch {
		return
	}
	a.CatchRecord = a.Letters.Score > m.CatchBest
	if a.CatchRecord {
		m.CatchBest = a.Letters.Score
	}
	m.playedCatch(a.Letters.Score)
	a.Round = RoundCatchResult
	a.Started = now
	a.Updated = now
}

func (a *Activity) Duration() uint32 {
	switch {
	case a.Round == RoundResult && a.BalanceCleared:
		return BalanceClearDuration
	case a.Round == RoundResult && !a.balanceResult:
		return 2800
	case a.Round == RoundClean:
		if a.cleanedPoop != 0 {
			return CleanDuration + CleanCheerDuration
		}
		return CleanDuration
	case a.Round == RoundEvolution:
		return 3500
	}
	return 2200
}

func (a *Activity) FinishDebug(m *Model, accuracy float32, now uint32, timedOut bool) {
	if a.Round != RoundDebug {
		return
	}
	if m.Sleeping() || !m.Alive() || timedOut {
		accuracy = 0
	}
	a.Result = m.debugHit(accuracy)
	a.debugTimedOut = timedOut
	a.balanceResult = false
	a.Round = RoundResult
	a.Started = now
	a.Updated = now
}

func (a *Activity) FinishBalance(m *Model, now uint32, eligible bool) {
	if a.Round != RoundBalance {
		return
	}
	a.BalanceCleared = eligible && m.CanSocialize() && a.Balance.cleared()
	if a.BalanceCleared {
		m.played(BalanceGoalMillis)
	} else {
		m.played(0)
	}
	a.Result = a.Balance.remaining()
	a.balanceResult = true
	a.Round = RoundResult
	a.Started = now
	a.Updated = now
}

func (a *Activity) balanceClearJump(now uint32) int {
	passed := now - a.Started
	if !a.BalanceCleared || a.Round != RoundResult || passed >= 4*480 {
		return 0
	}
	phase := passed % 480
	return int(4 * phase * (480 - phase) * 22 / (480 * 480))
}

func (a *Activity) cleanCelebrating(now uint32) bool {
	passed := now - a.Started
	return a.Round == RoundClean && a.cleanedPoop != 0 && passed >= CleanDuration && passed < a.Duration()
}

func (a *Activity) cleanJump(now uint32, scale int) int {
	passed := now - a.Started
	if !a.cleanCelebrating(now) || passed >= CleanDuration+CleanHopDuration*CleanHopCount {
		return 0
	}
	phase := (passed - CleanDuration) % CleanHopDuration
	return int(4 * phase * (CleanHopDuration - phase) * uint32(10+5*scale) / (CleanHopDuration * CleanHopDuration))
}

func (a *Activity) Catching() bool {
	return a.Round == RoundCatchCountdown || a.Round == RoundCatch || a.Round == RoundCatchResult
}
func (a *Activity) CatchActive() bool { return a.Catching() && a.Round != RoundCatchResult }
func (a *Activity) Game() bool {
	return a.Round == RoundBalance || a.Round == RoundBalanceCountdown || a.Catching()
}
func (a *Activity) Debugging() bool { return a.Round == RoundDebug || a.Round == RoundDebugCountdown }
func (a *Activity) Counting() bool {
	return a.Round == RoundBalanceCountdown || a.Round == RoundDebugCountdown || a.Round == RoundCatchCountdown
}

// Letter catch.

const (
	CatchDropCount         = 8
	CatchHeadY             = 143
	CatchRadius    float32 = 32
	CatchTop       float32 = CatchHeadY - 3
	CatchBottom    float32 = CatchHeadY + 25
	CatchWord              = "GOPHER"
)

// catchContact intersects both movements over the same time interval. This
// also catches a sideways slide after the letter has passed the very top of
// the head.
func catchContact(x, previousY, nextY, previousPlayer, nextPlayer float32) bool {
	span := contactSpan{0, 1}
	return span.clip(x-previousPlayer, x-nextPlayer, -CatchRadius, CatchRadius) &&
		span.clip(previousY, nextY, CatchTop, CatchBottom)
}

type contactSpan struct{ enter, leave float32 }

func (s *contactSpan) clip(from, to, low, high float32) bool {
	delta := to - from
	if fabsf(delta) < .000001 {
		return from >= low && from <= high
	}
	a, b := (low-from)/delta, (high-from)/delta
	if a > b {
		a, b = b, a
	}
	s.enter = fmaxf(s.enter, a)
	s.leave = fminf(s.leave, b)
	return s.enter <= s.leave
}

func catchLetterBit(letter byte) uint8 {
	for i := 0; i < len(CatchWord); i++ {
		if CatchWord[i] == letter && letter != 0 {
			return 1 << i
		}
	}
	return 0
}

type CatchDrop struct {
	X, Y   float32
	Letter byte
	Active bool
}

type LetterCatch struct {
	Drops                             [CatchDropCount]CatchDrop
	Seconds, Player, filteredTilt     float32
	nextDrop                          float32
	LastCatch, LastPoint, CompletedAt float32
	Score, randomState                uint32
	Mask                              uint8
	Caught                            byte
	Failed                            bool
}

func (l *LetterCatch) init() {
	*l = LetterCatch{Player: 160, nextDrop: .25, LastCatch: -10, LastPoint: -10, CompletedAt: -10, randomState: 1}
	for i := range l.Drops {
		l.Drops[i] = CatchDrop{Y: 64, Letter: 'G'}
	}
}

func (l *LetterCatch) begin(seed uint32) {
	l.init()
	if seed != 0 {
		l.randomState = seed
	}
}

func (l *LetterCatch) random() uint32 {
	x := l.randomState
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	if x == 0 {
		x = 1
	}
	l.randomState = x
	return x
}

func (l *LetterCatch) speed() float32    { return 43 + l.Seconds*3.3 }
func (l *LetterCatch) interval() float32 { return fmaxf(.14, 1.12-l.Seconds*.023) }

const catchDecoys = "ABCDFIJKLMNQSTUVWXYZ"

func (l *LetterCatch) spawn() {
	for i := range l.Drops {
		drop := &l.Drops[i]
		if drop.Active {
			continue
		}
		var letter byte
		if l.random()%4 != 0 {
			var available [6]uint8
			var count uint32
			for j := uint8(0); j < 6; j++ {
				if l.Mask&(1<<j) == 0 {
					available[count] = j
					count++
				}
			}
			// C++ evaluates "count && random()%10<7" first, then the chosen
			// branch's random() call.
			if count != 0 && l.random()%10 < 7 {
				letter = CatchWord[available[l.random()%count]]
			} else {
				letter = CatchWord[l.random()%6]
			}
		} else {
			letter = catchDecoys[l.random()%uint32(len(catchDecoys))]
		}
		drop.X = 32 + float32(l.random()%257)
		drop.Y = 64
		drop.Letter = letter
		drop.Active = true
		return
	}
}

func (l *LetterCatch) collect(letter byte) {
	if l.Failed {
		return
	}
	l.Caught = letter
	l.LastCatch = l.Seconds
	flag := catchLetterBit(letter)
	if flag == 0 {
		l.Failed = true
		return
	}
	if l.Mask&flag != 0 {
		return
	}
	l.Mask |= flag
	if l.Score < 0xffffffff {
		l.Score++
	}
	l.LastPoint = l.Seconds
	if l.Mask == 63 {
		l.Mask = 0
		l.CompletedAt = l.Seconds
	}
}

func (l *LetterCatch) Update(tilt, dt float32) {
	if l.Failed || !isfinite(tilt) || !isfinite(dt) {
		return
	}
	dt = fmaxf(0, fminf(.25, dt))
	tilt = fmaxf(-1, fminf(1, tilt))
	var target float32
	if fabsf(tilt) >= .06 {
		target = copysignf((fabsf(tilt)-.06)/.94, tilt)
	}
	for dt > 0 && !l.Failed {
		step := fminf(.02, dt)
		dt -= step
		l.Seconds += step
		previousPlayer := l.Player
		l.filteredTilt += (target - l.filteredTilt) * (1 - expf(-12*step))
		l.Player = fmaxf(50, fminf(270, l.Player+l.filteredTilt*260*step))
		if l.Seconds >= l.nextDrop {
			l.spawn()
			l.nextDrop = l.Seconds + l.interval()
		}
		for i := range l.Drops {
			drop := &l.Drops[i]
			if !drop.Active {
				continue
			}
			previous := drop.Y
			drop.Y += l.speed() * step
			if catchContact(drop.X, previous, drop.Y, previousPlayer, l.Player) {
				drop.Active = false
				l.collect(drop.Letter)
				if l.Failed {
					break
				}
			} else if drop.Y > 218 {
				drop.Active = false
			}
		}
	}
}

// Flies for the bug-swatting round.

type FlyPoint struct{ X, Y float32 }

func flyHash(value uint32) uint32 {
	value ^= value >> 16
	value *= 0x7feb352d
	value ^= value >> 15
	value *= 0x846ca68b
	return value ^ (value >> 16)
}

type FlySwarm struct {
	seed, started uint32
}

func (f *FlySwarm) begin(now uint32) {
	f.started = now
	f.seed = flyHash(now ^ 0x5be831cd)
}

func (f *FlySwarm) waypoint(fly, node uint32) FlyPoint {
	hash := flyHash(f.seed ^ (fly+1)*0x9e3779b9 ^ node*0x85ebca6b)
	// Each fly offers a timing window, with independent routes and phases.
	if (node+fly)%3 == 1 {
		return FlyPoint{142 + float32(hash%37), 84 + float32((hash>>8)%33)}
	}
	x, y := 40+float32(hash%241), 58+float32((hash>>8)%99)
	if (x-160)*(x-160)+(y-100)*(y-100) < 72*72 {
		base := float32(240)
		if hash&1 != 0 {
			base = 40
		}
		x = base + float32((hash>>24)%40)
	}
	return FlyPoint{x, y}
}

func (f *FlySwarm) Position(fly, now uint32) FlyPoint {
	hash := flyHash(f.seed ^ (fly+1)*0xc2b2ae35)
	tempo := 1000 + hash%701
	passed := now - f.started + (hash>>12)%tempo
	node := passed / tempo
	t := float32(passed%tempo) / float32(tempo)
	u := t * t * (3 - 2*t)
	bend := 16 * t * t * (1 - t) * (1 - t)
	a, b := f.waypoint(fly, node), f.waypoint(fly, node+1)
	curve := flyHash(hash ^ node*0x27d4eb2d)
	x := a.X + (b.X-a.X)*u + bend*float32(int32(curve%41)-20)
	y := a.Y + (b.Y-a.Y)*u + bend*float32(int32((curve>>8)%29)-14)
	return FlyPoint{fmaxf(28, fminf(292, x)), fmaxf(58, fminf(160, y))}
}

func flyAccuracyAt(p FlyPoint) float32 {
	dx, dy := p.X-160, p.Y-100
	return fmaxf(0, 1-sqrtf(dx*dx+dy*dy)/64)
}

func (f *FlySwarm) Accuracy(count, now uint32) float32 {
	var best float32
	for fly := uint32(0); fly < count && fly < 3; fly++ {
		best = fmaxf(best, flyAccuracyAt(f.Position(fly, now)))
	}
	return best
}
