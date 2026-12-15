package gopher

// Treasures found while walking (Souvenirs.h). The struct is part of the
// save image, so its field order and sizes must not change.

const (
	SouvenirCount       = 12
	SouvenirSlots       = 3
	SouvenirDailyLimit  = 3
	SouvenirCommonCount = 8
	NoSouvenir          = 255
)

// SouvenirOrder holds stable save IDs; the inventory groups eight common
// items before four seasons.
var SouvenirOrder = [SouvenirCount]uint8{0, 1, 2, 3, 5, 7, 9, 10, 4, 6, 8, 11}

func souvenirPosition(kind uint32) uint32 {
	for i := uint32(0); i < SouvenirCount; i++ {
		if uint32(SouvenirOrder[i]) == kind {
			return i
		}
	}
	return 0
}

var souvenirNames = [SouvenirCount]string{"このは", "こいし", "かにのて", "どんぐり", "はなびら", "ねじ",
	"かいがら", "ルビー", "もみじ", "きばん", "ラズベリー", "すず"}

func souvenirName(item uint32) string {
	if item < SouvenirCount {
		return souvenirNames[item]
	}
	return "まだ もってないよ"
}

type Souvenirs struct {
	randomState, day                 uint32
	Counts                           [SouvenirCount]uint16
	Walked                           uint16
	Target, Today, Last, Unannounced uint8
	Displayed                        [SouvenirSlots]uint8
}

func (s *Souvenirs) init() {
	*s = Souvenirs{randomState: 0x6d2b79f5, Last: NoSouvenir,
		Displayed: [SouvenirSlots]uint8{NoSouvenir, NoSouvenir, NoSouvenir}}
}

func (s *Souvenirs) random() uint32 {
	x := s.randomState
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	if x == 0 {
		x = 1
	}
	s.randomState = x
	return x
}

func (s *Souvenirs) seed(device uint64, seedValue uint32) {
	s.randomState = uint32(device) ^ uint32(device>>32) ^ seedValue ^ 0x6d2b79f5
	if s.randomState == 0 {
		s.randomState = 1
	}
}

func (s *Souvenirs) used(kind uint32, except int) uint32 {
	var count uint32
	for i := 0; i < SouvenirSlots; i++ {
		count += b2u(i != except && uint32(s.Displayed[i]) == kind)
	}
	return count
}

func (s *Souvenirs) place(slot, kind uint32) bool {
	if slot >= SouvenirSlots || (kind != NoSouvenir && (kind >= SouvenirCount || s.Counts[kind] == 0)) {
		return false
	}
	// With no spare copy, move an existing decoration instead of duplicating it.
	if kind != NoSouvenir && uint32(s.Counts[kind]) <= s.used(kind, int(slot)) {
		for i := uint32(0); i < SouvenirSlots; i++ {
			if i != slot && uint32(s.Displayed[i]) == kind {
				s.Displayed[i] = NoSouvenir
				break
			}
		}
	}
	s.Displayed[slot] = uint8(kind)
	return true
}

func (s *Souvenirs) kinds() uint32 {
	var count uint32
	for _, q := range s.Counts {
		count += b2u(q > 0)
	}
	return count
}

func (s *Souvenirs) total() uint32 {
	var count uint32
	for _, q := range s.Counts {
		count += uint32(q)
	}
	return count
}

func (s *Souvenirs) choose(month uint32) uint8 {
	var season uint32
	switch {
	case month >= 3 && month <= 5:
		season = 0
	case month >= 6 && month <= 8:
		season = 1
	case month >= 9 && month <= 11:
		season = 2
	default:
		season = 3
	}
	var pool [SouvenirCommonCount + 1]uint8
	for i := 0; i < SouvenirCommonCount; i++ {
		pool[i] = SouvenirOrder[i]
	}
	pool[SouvenirCommonCount] = SouvenirOrder[SouvenirCommonCount+season]
	// Keep each season's base chance at 20%, with more year-round variety.
	index := uint32(SouvenirCommonCount)
	if s.random()%100 < 80 {
		index = s.random() % SouvenirCommonCount
	}
	var fresh [SouvenirCommonCount + 1]uint8
	var freshCount uint32
	for _, kind := range pool {
		if s.Counts[kind] == 0 {
			fresh[freshCount] = kind
			freshCount++
		}
	}
	chosen := pool[index]
	if s.Counts[chosen] != 0 && freshCount != 0 && s.random()%100 < 70 {
		chosen = fresh[s.random()%freshCount]
	}
	if s.Counts[chosen] == 65535 {
		chosen = NoSouvenir
		for _, kind := range pool {
			if s.Counts[kind] < 65535 {
				chosen = kind
				break
			}
		}
	}
	return chosen
}

func (s *Souvenirs) walk(minutes, currentDay, month uint32) uint32 {
	if minutes == 0 {
		return 0
	}
	if s.Target == 0 || s.day != currentDay {
		s.day = currentDay
		s.Today = 0
		s.Target = uint8(5 + s.random()%6)
	}
	var found uint32
	for ; minutes > 0 && s.Today < SouvenirDailyLimit; minutes-- {
		s.Walked++
		if s.Walked < uint16(s.Target) {
			continue
		}
		kind := s.choose(month)
		if kind == NoSouvenir {
			s.Walked = uint16(s.Target) - 1
			continue
		}
		s.Walked -= uint16(s.Target)
		s.Counts[kind]++
		s.Last = kind
		s.Today++
		found++
		if s.Unannounced < SouvenirDailyLimit {
			s.Unannounced++
		}
		if s.used(uint32(kind), -1) == 0 {
			for slot := 0; slot < SouvenirSlots; slot++ {
				if s.Displayed[slot] == NoSouvenir {
					s.Displayed[slot] = kind
					break
				}
			}
		}
		s.Target = uint8(15 + s.random()%11)
	}
	if s.Today == SouvenirDailyLimit {
		s.Walked = 0
	}
	return found
}

func (s *Souvenirs) moveClock(previous, next uint32) {
	if s.day == 0 {
		return
	}
	shifted := int64(s.day) + int64(next/86400) - int64(previous/86400)
	if shifted < 1 {
		s.day = 1
	} else {
		s.day = uint32(shifted)
	}
}

func (s *Souvenirs) valid() bool {
	if s.randomState == 0 || s.Today > SouvenirDailyLimit || s.Unannounced > SouvenirDailyLimit || s.Walked > 24 ||
		(s.Target != 0 && (s.Target < 5 || s.Target > 25)) || (s.Last != NoSouvenir && s.Last >= SouvenirCount) ||
		(s.Unannounced != 0 && s.Last == NoSouvenir) {
		return false
	}
	for _, kind := range s.Displayed {
		if kind != NoSouvenir && (kind >= SouvenirCount || s.used(uint32(kind), -1) > uint32(s.Counts[kind])) {
			return false
		}
	}
	return true
}
