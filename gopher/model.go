package gopher

import "unsafe"

// Raising, time, illness, evolution and history (Model.h).
//
// Model is saved as its raw bytes, exactly like the original firmware's
// memcpy of struct Model, so existing saves on the QSPI flash and the SD card
// stay readable. Field order, sizes and padding therefore mirror the C++
// layout on Cortex-M; layout_test.go checks every offset the original
// static_asserts.

const (
	Minute uint32 = 60
	Hour   uint32 = 3600
	Day    uint32 = 86400

	DebugCooldown             = 10 * Minute
	IllnessRiskMinutes        = 240
	BugGrowthMinutes          = 60
	BalanceGoalSeconds        = 15
	BalanceGoalMillis  uint32 = BalanceGoalSeconds * 1000

	FriendLimit  = 64
	HistoryLimit = 128

	// LegacyModelSize is the save size of schemas 2 to 5.
	LegacyModelSize = 20808
	// ModelSize is the save size of schemas 6 and 7.
	ModelSize = 20856
)

type LifeTimings struct{ Egg, Baby, Adult uint32 }

var (
	NormalTimings = LifeTimings{600, 3 * Day, 3 * Day}
	ReviewTimings = LifeTimings{60, 60, 60}
)

type Stage uint8

const (
	StageWaiting Stage = iota
	StageEgg
	StageBaby
	StageAdult
	StageAngel
)

type Form uint8

const (
	FormMaru Form = iota
	FormYaruki
	FormHappy
	FormDere
	FormOsha
	FormUto
	FormBosa
	FormDragon
)

type Cause uint8

const (
	CauseNone Cause = iota
	CauseAge
	CauseHunger
	CauseBugs
	CauseDirty
	CauseLonely
	CauseSnacks
)

type Care uint8

const (
	CareMeal Care = iota
	CareSnack
	CareClean
	CarePet
)

type Result uint8

const (
	ResultOk Result = iota
	ResultFull
	ResultSleeping
	ResultIll
	ResultUnavailable
	ResultCooldown
	ResultCapacity
)

// Event bits collected in Model.PendingEvents.
const (
	EventNeed    uint8 = 1
	EventDanger  uint8 = 2
	EventEvolved uint8 = 4
	EventDied    uint8 = 8
	EventHatched uint8 = 16
	EventPooped  uint8 = 32
	EventFound   uint8 = 64
)

func AudibleEvent(events uint8) bool {
	return events&(EventNeed|EventDanger|EventEvolved|EventDied|EventHatched|EventFound) != 0
}

var formNames = [8]string{"まるゴーファー", "やるきゴーファー", "ハッピーゴーファー", "でれゴーファー", "おしゃゴーファー", "うとゴーファー", "ぼさゴーファー", "ドラゴーファー"}

func formName(form Form) string {
	if form < 8 {
		return formNames[form]
	}
	return formNames[0]
}

var causeNames = [7]string{"", "じゅみょう", "ごはんぶそく", "バグ", "そうじぶそく", "さみしさ", "おやつのたべすぎ"}

func causeName(cause Cause) string {
	if cause < 7 {
		return causeNames[cause]
	}
	return causeNames[0]
}

// Name is a NUL-terminated name of up to 16 ASCII characters, as saved.
type Name [17]byte

func (n *Name) String() string {
	l := 0
	for l < 17 && n[l] != 0 {
		l++
	}
	return string(n[:l])
}

// Set copies up to 16 bytes, like strncpy followed by a terminator.
func (n *Name) Set(s string) {
	*n = Name{}
	copy(n[:16], s)
}

func (n *Name) Len() int {
	l := 0
	for l < 17 && n[l] != 0 {
		l++
	}
	return l
}

type Settings struct {
	Username                               Name
	Bed, Wake                              uint16
	Sound, AutoOff, Brightness, Configured uint8
}

func (s *Settings) init() {
	*s = Settings{Bed: 23 * 60, Wake: 7 * 60, Sound: 1, AutoOff: 1, Brightness: 100}
	s.Username.Set("gopher")
}

type SleepError uint8

const (
	SleepOK SleepError = iota
	SleepBedLate
	SleepWakeLate
	SleepTooShort
	SleepTooLong
	SleepEarly
)

func sleepError(bed, wake uint16) SleepError {
	if bed >= 1440 || (bed > 60 && bed < 20*60) {
		if bed < 12*60 {
			return SleepBedLate
		}
		return SleepEarly
	}
	if wake > 9*60 {
		return SleepWakeLate
	}
	if wake < 4*60 {
		return SleepEarly
	}
	span := (uint32(wake) + 1440 - uint32(bed)) % 1440
	if span < 360 {
		return SleepTooShort
	}
	if span > 720 {
		return SleepTooLong
	}
	return SleepOK
}

func sleepErrorText(e SleepError) string {
	switch e {
	case SleepBedLate:
		return "寝るのが遅すぎるよ！"
	case SleepWakeLate:
		return "起きるのが遅いよ！"
	case SleepTooShort:
		return "ねるじかんが みじかいよ"
	case SleepTooLong:
		return "ねるじかんが ながいよ"
	case SleepEarly:
		return "じかんを たしかめてね"
	}
	return ""
}

func validNameBytes(name []byte) bool {
	n := 0
	for n < 17 && n < len(name) && name[n] != 0 {
		if name[n] < 33 || name[n] > 126 {
			return false
		}
		n++
	}
	return n > 0 && n <= 16
}

func validName(name *Name) bool { return validNameBytes(name[:]) }

func level(value int32) uint32 { return uint32((clamp32(value, 0, 10000) + 1249) / 1250) }

type Friend struct {
	ID               uint64
	Name             Name
	Total            uint32
	LastEvolutionDay uint32
}

type Tendencies struct {
	Awake, Healthy, Cheerful, Rested, Neglected, Buggy uint32
	Movement                                           [4]uint16
	Pets, Plays, ExcessSnacks, SocialDays, Outings     uint16
}

type Pet struct {
	Stage                                             Stage
	Form                                              Form
	Color, Bugs                                       uint8
	Poop                                              uint16
	EggFound                                          uint8
	Since, Born, AgeAtDeath, Awake, PoopSince, PoopAt uint32
	NextDebug, Outings                                uint32
	Food, Health, Bond, Joy                           int32
	Risk, SleepMinutes, SleepMoving, BugMinutes       uint16
	LastCare                                          [4]uint32
	LastPlay                                          uint32
	Traits                                            Tendencies
	Visits                                            [FriendLimit]uint16
}

func (p *Pet) init() { *p = Pet{Stage: StageEgg, Food: 4000, Health: 10000, Joy: 4000} }

type EvolutionScores struct {
	Points, Weights                   [7]uint32
	Total, Movement                   uint32
	ActiveDays, People, DragonPercent uint32
}

func (e *EvolutionScores) Chance(form uint32) uint16 {
	if form == uint32(FormDragon) {
		return uint16(e.DragonPercent * 100)
	}
	if form < 7 && e.Total != 0 {
		return uint16(uint64((100-e.DragonPercent)*100) * uint64(e.Weights[form]) / uint64(e.Total))
	}
	return 0
}

func evolutionScores(pet *Pet, friendCount uint32) EvolutionScores {
	r := EvolutionScores{DragonPercent: 3}
	t := &pet.Traits
	for i := 0; i < 4; i++ {
		r.Movement += uint32(t.Movement[i])
		r.ActiveDays += b2u(t.Movement[i] > 0)
	}
	for i := uint32(0); i < friendCount && i < FriendLimit; i++ {
		r.People += b2u(pet.Visits[i] > 0)
	}
	if t.Healthy*2 >= t.Awake && r.ActiveDays >= 2 {
		r.DragonPercent = 12
	} else {
		r.DragonPercent = 3
	}
	points := [7]uint32{1 + uint32(t.ExcessSnacks)*12, 1 + r.Movement*2,
		1 + uint32(t.Plays)*5 + t.Cheerful/120, 1 + uint32(pet.Bond)/200 + uint32(t.Pets)*3,
		1 + r.People*12 + uint32(t.SocialDays)*5 + uint32(t.Outings)*2, 1 + t.Rested/45, 1 + t.Neglected/30 + t.Buggy/60}
	r.Points = points
	r.Weights = points
	ranked := points
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 7; j++ {
			if ranked[j] > ranked[i] {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}
	for i := range r.Weights {
		if r.Weights[i] < ranked[2] || r.Weights[i]*2 < ranked[0] {
			r.Weights[i] = 0
		}
		r.Total += r.Weights[i]
	}
	return r
}

type Memory struct {
	Generation, Lived uint32
	Stage             Stage
	Form              Form
	Color             uint8
	Cause             Cause
	Visits            [FriendLimit]uint16
}

type Model struct {
	Schema, Now, Generation, randomState, lastMinute uint32
	_                                                [4]byte // C++ alignment padding before id
	ID                                               uint64
	Settings                                         Settings
	Pet                                              Pet
	Friends                                          [FriendLimit]Friend
	Memories                                         [HistoryLimit]Memory
	MemoryCount, FriendCount                         uint16
	PendingEvents, needNotified, dangerNotified      uint8
	wasSleeping                                      uint8
	Souvenirs                                        Souvenirs
	CatchBest                                        uint32 // Reuses the four tail-padding bytes of schema 6.
}

// Reset puts every field back to the original's default member initializers.
func (m *Model) Reset() {
	// Zero in place: a 20 KB composite literal would be built on the heap.
	*m = Model{}
	m.Schema, m.Generation, m.randomState = 7, 1, 1
	m.Settings.init()
	m.Pet.init()
	for i := range m.Friends {
		m.Friends[i].LastEvolutionDay = 0xffffffff
	}
	for i := range m.Memories {
		m.Memories[i].Stage = StageBaby
	}
	m.Souvenirs.init()
}

// Bytes is the save image: the model's own memory, ModelSize bytes long.
func (m *Model) Bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(m)), ModelSize)
}

func (m *Model) random() uint32 {
	x := m.randomState
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	if x == 0 {
		x = 1
	}
	m.randomState = x
	return x
}

// Random draws from the game's generator (used for visit nonces).
func (m *Model) Random() uint32 { return m.random() }

func (m *Model) Begin(timestamp, seed uint32, device uint64) {
	m.Now = timestamp
	m.lastMinute = m.Now / 60
	if seed != 0 {
		m.randomState = seed
	} else {
		m.randomState = 1
	}
	m.ID = device
	m.Pet.Since = m.Now
	m.Souvenirs.seed(device, seed)
}

func (m *Model) Sleeping() bool {
	minute := (m.Now / 60) % 1440
	bed, wake := uint32(m.Settings.Bed), uint32(m.Settings.Wake)
	if bed >= 1200 {
		return minute >= bed || minute < wake
	}
	return minute >= bed && minute < wake
}

func (m *Model) Alive() bool { return m.Pet.Stage == StageBaby || m.Pet.Stage == StageAdult }

func (m *Model) CanSocialize() bool {
	return m.Settings.Configured != 0 && m.Alive() && !m.Sleeping() && m.Pet.Bugs == 0
}

func (m *Model) Age() uint32 {
	if m.Alive() {
		return m.Now - m.Pet.Born
	}
	return m.Pet.AgeAtDeath
}

func (m *Model) DiscoverEgg() {
	if m.Pet.Stage == StageEgg && m.Pet.EggFound == 0 {
		m.Pet.EggFound = 1
		m.Pet.Since = m.Now
	}
}

func (m *Model) setSleep(bed, wake uint16) bool {
	if m.Alive() || sleepError(bed, wake) != SleepOK {
		return false
	}
	m.Settings.Bed = bed
	m.Settings.Wake = wake
	return true
}

func (m *Model) nextGeneration() {
	if m.Pet.Stage != StageAngel {
		return
	}
	m.Generation++
	m.Pet.init()
	m.DiscoverEgg()
	m.needNotified = 0
	m.dangerNotified = 0
}

func (m *Model) potency(previous uint32) uint32 {
	if previous == 0 || m.Now-previous >= 1800 {
		return 100
	}
	if m.Now-previous >= 300 {
		return 50
	}
	return 20
}

func (m *Model) care(action Care) Result {
	if !m.Alive() {
		return ResultUnavailable
	}
	if m.Sleeping() {
		return ResultSleeping
	}
	p := &m.Pet
	if p.Bugs != 0 && (action == CareMeal || action == CareSnack) {
		return ResultIll
	}
	index := uint32(action)
	power := m.potency(p.LastCare[index])
	switch action {
	case CareMeal:
		if p.Food >= 9500 {
			return ResultFull
		}
		p.Food = clamp32(p.Food+4000, 0, 10000)
		if p.Poop == 0 {
			p.Health = clamp32(p.Health+int32(300*power/100), 0, 10000)
		}
	case CareSnack:
		if p.Food >= 9000 {
			p.Health = clamp32(p.Health-400, 0, 10000)
			p.Risk = uint16(clamp32(int32(p.Risk)+20, 0, 60000))
			if power >= 50 {
				p.Traits.ExcessSnacks++
			}
			if p.Health == 0 {
				m.die(CauseSnacks)
			}
		}
		p.Food = clamp32(p.Food+800, 0, 10000)
		p.Joy = clamp32(p.Joy+int32(1800*power/100), 0, 10000)
	case CareClean:
		if p.Poop == 0 {
			return ResultUnavailable
		}
		p.Poop = 0
		p.PoopSince = p.Awake
		p.Health = clamp32(p.Health+300, 0, 10000)
	default:
		p.Bond = clamp32(p.Bond+int32(300*power/100), 0, 10000)
		p.Joy = clamp32(p.Joy+int32(600*power/100), 0, 10000)
		if power >= 50 {
			p.Traits.Pets++
		}
	}
	p.LastCare[index] = m.Now
	return ResultOk
}

func (m *Model) played(milliseconds uint32) Result {
	if !m.CanSocialize() {
		if m.Pet.Bugs != 0 {
			return ResultIll
		}
		return ResultUnavailable
	}
	p := &m.Pet
	p.Food = clamp32(p.Food-300, 0, 10000)
	if milliseconds < BalanceGoalMillis {
		return ResultOk
	}
	power := m.potency(p.LastPlay)
	p.Joy = clamp32(p.Joy+int32(5000*power/100), 0, 10000)
	p.Bond = clamp32(p.Bond+int32(250*power/100), 0, 10000)
	if power >= 50 {
		p.Traits.Plays++
	}
	p.LastPlay = m.Now
	return ResultOk
}

func (m *Model) playedCatch(score uint32) Result {
	if !m.CanSocialize() {
		if m.Pet.Bugs != 0 {
			return ResultIll
		}
		return ResultUnavailable
	}
	p := &m.Pet
	p.Food = clamp32(p.Food-300, 0, 10000)
	sets := score / 6
	if sets > 4 {
		sets = 4
	}
	if sets == 0 {
		return ResultOk
	}
	power := m.potency(p.LastPlay)
	p.Joy = clamp32(p.Joy+int32(sets*1250*power/100), 0, 10000)
	p.Bond = clamp32(p.Bond+int32(sets*60*power/100), 0, 10000)
	if power >= 50 {
		p.Traits.Plays++
	}
	p.LastPlay = m.Now
	return ResultOk
}

func (m *Model) StartDebug() Result {
	if !m.Alive() || m.Pet.Bugs == 0 {
		return ResultUnavailable
	}
	if m.Sleeping() {
		return ResultSleeping
	}
	if m.Now < m.Pet.NextDebug {
		return ResultCooldown
	}
	m.Pet.NextDebug = m.Now + DebugCooldown
	return ResultOk
}

func (m *Model) debugHit(accuracy float32) uint32 {
	m.Pet.NextDebug = m.Now + DebugCooldown
	if m.Pet.Bugs == 0 || accuracy < 0.35 {
		return 0
	}
	count := uint32(1)
	if accuracy > 0.8 && m.random()%100 < 35 {
		count = 2
	}
	if count > uint32(m.Pet.Bugs) {
		count = uint32(m.Pet.Bugs)
	}
	m.Pet.Bugs -= uint8(count)
	m.Pet.BugMinutes = 0
	if m.Pet.Bugs == 0 {
		m.Pet.Risk = 0
	}
	return count
}

func (m *Model) RecordActivity(minutes uint32, visiting bool) {
	if m.Pet.Stage != StageBaby || m.Sleeping() || visiting || minutes == 0 {
		return
	}
	day := (m.Now - m.Pet.Born) / Day
	if day < 4 {
		previous := uint32(m.Pet.Traits.Movement[day])
		if minutes >= 65535-previous {
			m.Pet.Traits.Movement[day] = 65535
		} else {
			m.Pet.Traits.Movement[day] = uint16(previous + minutes)
		}
	}
}

func (m *Model) CollectSouvenirs(minutes uint32, visiting bool) bool {
	if !m.Alive() || m.Sleeping() || visiting || minutes == 0 {
		return false
	}
	date := newClockEditor()
	date.Begin(m.Now)
	found := m.Souvenirs.walk(minutes, m.Now/Day, date.Month) > 0
	if found {
		m.PendingEvents |= EventFound
	}
	return found
}

func (m *Model) evolve() Form {
	scores := evolutionScores(&m.Pet, uint32(m.FriendCount))
	// Rarity is a tuning target, not a deterministic ten-generation guarantee.
	if m.random()%100 < scores.DragonPercent {
		return FormDragon
	}
	// Care narrows the candidates before luck chooses one. Equal tendencies
	// remain tied; there is no default adult form.
	choice := m.random() % scores.Total
	for i := 0; i < 7; i++ {
		if choice < scores.Weights[i] {
			return Form(i)
		}
		choice -= scores.Weights[i]
	}
	return FormDere
}

func (m *Model) die(cause Cause) {
	if !m.Alive() {
		return
	}
	record := Memory{Generation: m.Generation, Lived: m.Now - m.Pet.Born,
		Stage: m.Pet.Stage, Form: m.Pet.Form, Color: m.Pet.Color, Cause: cause, Visits: m.Pet.Visits}
	if m.MemoryCount == HistoryLimit {
		copy(m.Memories[:HistoryLimit-1], m.Memories[1:])
		m.MemoryCount--
	}
	m.Memories[m.MemoryCount] = record
	m.MemoryCount++
	m.Pet.AgeAtDeath = record.Lived
	m.Pet.Stage = StageAngel
	m.Pet.Since = m.Now
	m.PendingEvents |= EventDied
}

func (m *Model) updateIllness(neglected bool) {
	p := &m.Pet
	if p.Bugs != 0 {
		p.Risk = 0
		if p.Bugs < 3 {
			p.BugMinutes++
			if p.BugMinutes >= BugGrowthMinutes {
				p.Bugs++
				p.BugMinutes = 0
			}
		}
		return
	}
	p.BugMinutes = 0
	if neglected {
		if p.Risk < 60000 {
			p.Risk++
		}
	} else if p.Risk > 2 {
		p.Risk -= 2
	} else {
		p.Risk = 0
	}
	if p.Risk >= IllnessRiskMinutes {
		p.Bugs = 1
		p.Risk = 0
	}
}

func (m *Model) minute(moving, visiting bool) {
	if !m.Alive() {
		return
	}
	p := &m.Pet
	if m.Sleeping() {
		p.SleepMinutes++
		p.SleepMoving += uint16(b2u(moving))
		m.wasSleeping = 1
		return
	}
	if m.wasSleeping != 0 {
		still := uint32(p.SleepMinutes) - uint32(p.SleepMoving)
		recovery := (uint32(p.SleepMinutes) + still*3) * 6 / 4
		p.Health = clamp32(p.Health+int32(recovery), 0, 10000)
		if p.Stage == StageBaby {
			p.Traits.Rested += still
		}
		p.SleepMinutes = 0
		p.SleepMoving = 0
		m.wasSleeping = 0
	}
	if visiting {
		return
	}
	p.Awake++
	var drain int32 = 28
	if p.Stage == StageBaby {
		drain = 42
	}
	p.Food = clamp32(p.Food-drain, 0, 10000)
	p.Joy = clamp32(p.Joy-drain, 0, 10000)
	var poopEvery uint32 = 30
	if p.Stage == StageBaby {
		poopEvery = 10
	}
	if p.Awake-p.PoopAt >= poopEvery {
		if p.Poop == 0 {
			p.PoopSince = p.Awake
		}
		p.Poop++
		p.PoopAt = p.Awake
	}
	hungry, sad := p.Food < 2500, p.Joy < 2500
	dirty := p.Poop != 0 && p.Awake-p.PoopSince >= 240
	pressures := b2u(hungry) + b2u(sad) + b2u(dirty) + b2u(p.Bugs > 0)
	m.updateIllness(hungry || sad || dirty)
	var loss int32
	switch {
	case p.Bugs != 0:
		loss = 20
	case hungry:
		loss = 16
	case sad || dirty:
		loss = 12
	}
	if pressures >= 2 {
		loss += 6
	}
	if loss != 0 {
		p.Health = clamp32(p.Health-loss, 0, 10000)
	} else if p.Food >= 2500 && p.Joy >= 2500 && p.Poop == 0 {
		p.Health = clamp32(p.Health+3, 0, 10000)
	}
	if p.Stage == StageBaby {
		t := &p.Traits
		t.Awake++
		t.Healthy += b2u(p.Health >= 7000)
		t.Cheerful += b2u(p.Joy >= 7000)
		t.Neglected += b2u(hungry || sad || dirty)
		t.Buggy += b2u(p.Bugs > 0)
	}
	if p.Health == 0 {
		switch {
		case p.Bugs != 0:
			m.die(CauseBugs)
		case hungry:
			m.die(CauseHunger)
		case dirty:
			m.die(CauseDirty)
		default:
			m.die(CauseLonely)
		}
	}
	var need uint8
	if p.Food < 5000 {
		need |= 1
	}
	if p.Joy < 5000 {
		need |= 2
	}
	if p.Poop != 0 {
		need |= 4
	}
	if p.Bugs != 0 {
		need |= 8
	}
	danger := p.Health < 2500
	fresh := need &^ m.needNotified
	if fresh&8 != 0 {
		m.PendingEvents |= EventNeed
	}
	if fresh&4 != 0 {
		m.PendingEvents |= EventPooped
	}
	m.needNotified = need
	if danger && m.dangerNotified == 0 {
		m.PendingEvents |= EventDanger
		m.dangerNotified = 1
	}
	if !danger {
		m.dangerNotified = 0
	}
}

// Advance runs every whole minute up to target, then sets the clock to it.
func (m *Model) Advance(target uint32, moving, visiting bool, timing *LifeTimings) {
	if target < m.Now {
		return
	}
	for m.lastMinute < target/60 {
		if m.Pet.Stage == StageAngel || (m.Pet.Stage == StageEgg && m.Pet.EggFound == 0) {
			m.lastMinute = target / 60
			break
		}
		m.lastMinute++
		m.Now = m.lastMinute * 60
		m.lifecycle(timing)
		m.minute(moving, visiting)
	}
	m.Now = target
	m.lifecycle(timing)
}

func (m *Model) SetClock(target uint32, timing *LifeTimings) {
	m.Souvenirs.moveClock(m.Now, target)
	if target >= m.Now {
		m.Advance(target, false, false, timing)
		return
	}
	// A backwards clock correction keeps elapsed ages and care cooldowns.
	delta := int64(target) - int64(m.Now)
	shifted := func(stamp uint32) uint32 {
		if stamp == 0 {
			return 0
		}
		value := int64(stamp) + delta
		if value < 1 {
			return 1
		}
		if value > 0xffffffff {
			return 0xffffffff
		}
		return uint32(value)
	}
	p := &m.Pet
	p.Since = shifted(p.Since)
	p.Born = shifted(p.Born)
	p.NextDebug = shifted(p.NextDebug)
	p.LastPlay = shifted(p.LastPlay)
	for i := range p.LastCare {
		p.LastCare[i] = shifted(p.LastCare[i])
	}
	for i := uint16(0); i < m.FriendCount; i++ {
		if m.Friends[i].LastEvolutionDay != 0xffffffff {
			day := int64(m.Friends[i].LastEvolutionDay) + int64(target/Day) - int64(m.Now/Day)
			if day < 0 {
				m.Friends[i].LastEvolutionDay = 0
			} else {
				m.Friends[i].LastEvolutionDay = uint32(day)
			}
		}
	}
	m.Now = target
	m.lastMinute = target / 60
}

func (m *Model) lifecycle(timing *LifeTimings) {
	p := &m.Pet
	// Keep the old stage value readable, but remove the delay from older saves.
	if p.Stage == StageWaiting {
		p.init()
		m.DiscoverEgg()
	}
	if p.Stage == StageEgg && p.EggFound != 0 && m.Now-p.Since >= timing.Egg {
		p.Stage = StageBaby
		p.Born = p.Since + timing.Egg
		roll := m.random() % 100
		if roll < 60 {
			p.Color = 0
		} else {
			p.Color = uint8(1 + (roll-60)/8)
		}
		m.PendingEvents |= EventHatched
	}
	if p.Stage == StageBaby && m.Now-p.Born >= timing.Baby {
		p.Form = m.evolve()
		p.Stage = StageAdult
		m.PendingEvents |= EventEvolved
	}
	if p.Stage == StageAdult && m.Now-p.Born >= timing.Baby+timing.Adult {
		m.die(CauseAge)
	}
}

func (m *Model) TakeEvents() uint8 {
	if m.Sleeping() {
		return 0
	}
	value := m.PendingEvents
	m.PendingEvents = 0
	// Older saves may contain a hunger or mood alert in the shared Need bit.
	if m.Pet.Bugs == 0 {
		value &^= EventNeed
	}
	return value
}

func (m *Model) friendIndex(peer uint64, name *Name) int {
	if peer == 0 || peer == m.ID || !validName(name) {
		return -1
	}
	for i := 0; i < int(m.FriendCount); i++ {
		if m.Friends[i].ID == peer {
			m.Friends[i].Name.Set(name.String())
			return i
		}
	}
	if m.FriendCount == FriendLimit {
		return -1
	}
	i := int(m.FriendCount)
	m.FriendCount++
	m.Friends[i].ID = peer
	m.Friends[i].Name.Set(name.String())
	return i
}

func (m *Model) recordVisit(peer uint64, name *Name, outgoing bool) bool {
	if !m.Alive() {
		return false
	}
	index := m.friendIndex(peer, name)
	if index < 0 {
		return false
	}
	entry := &m.Friends[index]
	entry.Total++
	if outgoing {
		m.Pet.Outings++
	}
	if m.Pet.Visits[index] < 65535 {
		m.Pet.Visits[index]++
	}
	if entry.LastEvolutionDay != m.Now/Day {
		entry.LastEvolutionDay = m.Now / Day
		if m.Pet.Stage == StageBaby {
			m.Pet.Traits.SocialDays++
			if outgoing {
				m.Pet.Traits.Outings++
			}
		}
	}
	return true
}

// RestoreSave migrates an older schema in place and validates the result.
func (m *Model) RestoreSave() bool {
	if m.Schema == 2 {
		// v2 stored one-byte poop/egg flags at offsets 4/5, with padding at 6/7.
		// Reuse that padding for a wider count without moving the remaining save.
		flags := (*[8]byte)(unsafe.Pointer(&m.Pet))
		oldPoop, oldFound := flags[4], flags[5]
		if oldPoop > 3 || oldFound > 1 {
			return false
		}
		m.Pet.Poop = uint16(oldPoop)
		m.Pet.EggFound = oldFound
		m.Schema = 3
	}
	if m.Schema == 3 {
		// v3 reserved 30 minutes; keep the previous attempt's time when upgrading.
		if m.Pet.NextDebug != 0 {
			if m.Pet.NextDebug > 20*Minute {
				m.Pet.NextDebug -= 20 * Minute
			} else {
				m.Pet.NextDebug = 0
			}
		}
		m.Schema = 4
	}
	if m.Schema == 4 {
		// v4 left these two bytes as padding; start a full growth interval.
		m.Pet.BugMinutes = 0
		if m.Pet.Bugs != 0 {
			m.Pet.Risk = 0
		} else if m.Pet.Risk >= IllnessRiskMinutes {
			m.Pet.Risk = IllnessRiskMinutes - 1
		}
		m.Schema = 5
	}
	if m.Schema == 5 {
		m.Souvenirs.init()
		m.Souvenirs.seed(m.ID, m.randomState)
		m.Schema = 6
	}
	if m.Schema == 6 {
		m.CatchBest = 0
		m.Schema = 7
	}
	if m.Souvenirs.Unannounced != 0 {
		m.PendingEvents |= EventFound
	}
	return m.valid()
}

func (m *Model) valid() bool {
	p := &m.Pet
	s := &m.Settings
	if !(m.Schema == 7 && m.Souvenirs.valid() && m.randomState != 0 && p.Stage <= 4 && p.Form < 8 && p.Color < 6 &&
		p.Bugs <= 3 && p.BugMinutes < BugGrowthMinutes && p.EggFound <= 1 && p.Food >= 0 && p.Food <= 10000 &&
		p.Health >= 0 && p.Health <= 10000 && p.Bond >= 0 && p.Bond <= 10000 && p.Joy >= 0 && p.Joy <= 10000 &&
		m.MemoryCount <= HistoryLimit && m.FriendCount <= FriendLimit && validName(&s.Username) &&
		sleepError(s.Bed, s.Wake) == SleepOK &&
		(s.Brightness == 100 || s.Brightness == 60 || s.Brightness == 30 || s.Brightness == 10) &&
		s.Sound <= 1 && s.AutoOff <= 1 && s.Configured <= 1 && p.SleepMoving <= p.SleepMinutes) {
		return false
	}
	for i := 0; i < int(m.FriendCount); i++ {
		if m.Friends[i].ID == 0 || !validName(&m.Friends[i].Name) {
			return false
		}
	}
	for i := 0; i < int(m.MemoryCount); i++ {
		r := &m.Memories[i]
		if (r.Stage != StageBaby && r.Stage != StageAdult) || r.Form > 7 || r.Color > 5 || r.Cause < 1 || r.Cause > 6 {
			return false
		}
	}
	return true
}

// SupportedSaveSize reports whether a journal entry of size bytes is a save.
func SupportedSaveSize(size uint32) bool { return size == ModelSize || size == LegacyModelSize }
