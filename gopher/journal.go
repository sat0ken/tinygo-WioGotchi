package gopher

// Save journal (Journal.h). The on-flash format is unchanged, so saves made by
// the Arduino firmware load here and the other way round:
//
//	slot = SaveHeader{magic, version, sequence, size, crc} (20 bytes, little endian)
//	       + raw Model bytes (size) + JournalCommit (4 bytes)
//
// Eight 32 KiB slots are written in turn; the committed slot with the newest
// sequence wins.

// Flash is the storage under a journal: QSPI flash on the device, files on the
// SD card, or memory in tests.
type Flash interface {
	Read(address uint32, data []byte) bool
	Write(address uint32, data []byte) bool
	Erase(address uint32, count uint32) bool
}

func crcUpdate(crc uint32, p []byte) uint32 {
	for _, b := range p {
		crc ^= uint32(b)
		for bit := 0; bit < 8; bit++ {
			crc = (crc >> 1) ^ (0xedb88320 & (0 - (crc & 1)))
		}
	}
	return crc
}

const (
	JournalMagic    = 0x47504832
	JournalCommit   = 0x434f4d32
	JournalSlotSize = 32768
	JournalSlots    = 8
	saveHeaderSize  = 20
)

type SaveHeader struct{ Magic, Version, Sequence, Size, CRC uint32 }

func le32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func put32(b []byte, v uint32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

func (h *SaveHeader) decode(b *[saveHeaderSize]byte) {
	h.Magic, h.Version, h.Sequence, h.Size, h.CRC = le32(b[0:]), le32(b[4:]), le32(b[8:]), le32(b[12:]), le32(b[16:])
}

func (h *SaveHeader) encode(b *[saveHeaderSize]byte) {
	put32(b[0:], h.Magic)
	put32(b[4:], h.Version)
	put32(b[8:], h.Sequence)
	put32(b[12:], h.Size)
	put32(b[16:], h.CRC)
}

type SaveFailure uint8

const (
	SaveNone SaveFailure = iota
	SaveInvalid
	SaveNoSpace
	SaveRead
	SaveErase
	SaveWrite
	SaveVerify
)

// ModelSize+header+commit must fit one slot (static_assert in Journal.h).
const _ = uint(JournalSlotSize - (ModelSize + saveHeaderSize + 4) - 1)

type Journal struct {
	flash    Flash
	base     uint32
	current  int
	sequence uint32
	failure  SaveFailure
	scratch  [256]byte
}

func NewJournal(flash Flash, base uint32) *Journal {
	j := &Journal{}
	j.Init(flash, base)
	return j
}

// Init sets up a journal in place (no allocation).
func (j *Journal) Init(flash Flash, base uint32) {
	*j = Journal{}
	j.flash, j.base, j.current = flash, base, -1
}

func (j *Journal) read(address uint32, data []byte) bool {
	if j.flash.Read(address, data) {
		return true
	}
	j.failure = SaveRead
	return false
}

func (j *Journal) header(address uint32, h *SaveHeader) bool {
	var b [saveHeaderSize]byte
	if !j.read(address, b[:]) {
		return false
	}
	h.decode(&b)
	return true
}

func (j *Journal) committed(slot uint32, h *SaveHeader) bool {
	address := j.base + slot*JournalSlotSize
	if !j.header(address, h) || h.Magic != JournalMagic || h.Version != 2 || !SupportedSaveSize(h.Size) {
		return false
	}
	var commit [4]byte
	if !j.read(address+saveHeaderSize+h.Size, commit[:]) || le32(commit[:]) != JournalCommit {
		return false
	}
	crc := uint32(0xffffffff)
	for offset := uint32(0); offset < h.Size; offset += uint32(len(j.scratch)) {
		count := h.Size - offset
		if count > uint32(len(j.scratch)) {
			count = uint32(len(j.scratch))
		}
		if !j.read(address+saveHeaderSize+offset, j.scratch[:count]) {
			return false
		}
		crc = crcUpdate(crc, j.scratch[:count])
	}
	return ^crc == h.CRC
}

func (j *Journal) reusable(slot uint32) bool {
	var h SaveHeader
	address := j.base + slot*JournalSlotSize
	if !j.header(address, &h) {
		return false
	}
	if h.Magic == JournalMagic && h.Version == 2 && SupportedSaveSize(h.Size) {
		return true
	}
	for offset := uint32(0); offset < JournalSlotSize; offset += uint32(len(j.scratch)) {
		if !j.read(address+offset, j.scratch[:]) {
			return false
		}
		for _, v := range j.scratch {
			if v != 255 {
				return false
			}
		}
	}
	return true
}

func (j *Journal) scan() {
	for slot := uint32(0); slot < JournalSlots; slot++ {
		var h SaveHeader
		if j.committed(slot, &h) && (j.current < 0 || int32(h.Sequence-j.sequence) > 0) {
			j.current = int(slot)
			j.sequence = h.Sequence
		}
	}
}

func (j *Journal) Error() SaveFailure { return j.failure }
func (j *Journal) Region() uint32     { return j.base }
func (j *Journal) Revision() uint32   { return j.sequence }

func (j *Journal) Reset() {
	j.current = -1
	j.sequence = 0
	j.failure = SaveNone
}

func (j *Journal) Load(m *Model) bool {
	j.Reset()
	var rejected [JournalSlots]bool
	for attempt := 0; attempt < JournalSlots; attempt++ {
		best := -1
		var bestHeader SaveHeader
		for slot := uint32(0); slot < JournalSlots; slot++ {
			var h SaveHeader
			if !rejected[slot] && j.committed(slot, &h) && (best < 0 || int32(h.Sequence-bestHeader.Sequence) > 0) {
				best = int(slot)
				bestHeader = h
			}
		}
		if best < 0 {
			return false
		}
		m.Reset()
		if j.read(j.base+uint32(best)*JournalSlotSize+saveHeaderSize, m.Bytes()[:bestHeader.Size]) &&
			(bestHeader.Size == ModelSize || m.Schema < 6) && m.RestoreSave() {
			j.current = best
			j.sequence = bestHeader.Sequence
			j.failure = SaveNone
			return true
		}
		rejected[best] = true
	}
	return false
}

func (j *Journal) Save(m *Model) bool {
	j.failure = SaveNone
	if !m.valid() {
		j.failure = SaveInvalid
		return false
	}
	if j.current < 0 {
		j.scan()
	}
	for step := 1; step <= JournalSlots; step++ {
		var slot int
		if j.current < 0 {
			slot = (step - 1) % JournalSlots
		} else {
			slot = (j.current + step) % JournalSlots
		}
		if slot == j.current || !j.reusable(uint32(slot)) {
			continue
		}
		address := j.base + uint32(slot)*JournalSlotSize
		bytes := m.Bytes()
		h := SaveHeader{JournalMagic, 2, j.sequence + 1, ModelSize, ^crcUpdate(0xffffffff, bytes)}
		var hb [saveHeaderSize]byte
		h.encode(&hb)
		if !j.flash.Erase(address, JournalSlotSize) {
			j.failure = SaveErase
			return false
		}
		if !j.flash.Write(address, hb[:]) || !j.flash.Write(address+saveHeaderSize, bytes) {
			j.failure = SaveWrite
			return false
		}
		var commit [4]byte
		put32(commit[:], JournalCommit)
		if !j.flash.Write(address+saveHeaderSize+ModelSize, commit[:]) {
			j.failure = SaveWrite
			return false
		}
		var check SaveHeader
		if !j.committed(uint32(slot), &check) {
			if j.failure == SaveNone {
				j.failure = SaveVerify
			}
			return false
		}
		j.current = slot
		j.sequence = h.Sequence
		j.failure = SaveNone
		return true
	}
	if j.failure == SaveNone {
		j.failure = SaveNoSpace
	}
	return false
}
