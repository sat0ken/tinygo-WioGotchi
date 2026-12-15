package gopher

import "unsafe"

// Journal slots as separate files on the SD card (FileSlots.h): slot n of the
// journal lives in /WIOGOTCH/<id-high>/<id-low>/N<n>.SAV (T<n>.SAV for the
// review build), so the card layout matches the Arduino firmware.

// StoreFile is an open file on a Store.
type StoreFile interface {
	Size() uint32
	IsDir() bool
	Read(p []byte) int
	Write(p []byte) int
	// Seek moves to offset and reports whether the position is now offset.
	Seek(offset uint32) bool
	Flush()
	Close()
}

// File open modes, as in the Arduino SD library.
const (
	OpenRead     = iota // "r"
	OpenWrite           // "w": create or truncate
	OpenWriteNew        // "wx": create, fail if it exists
)

// Store is a mountable filesystem. Paths passed in are only valid during the
// call (they point into a reused buffer).
type Store interface {
	Connected() bool
	Mount() bool
	Unmount()
	Exists(path string) bool
	Mkdir(path string) bool
	Open(path string, mode int) StoreFile
}

type FileSlots struct {
	store         Store
	file          StoreFile
	folder        [40]byte
	folderLen     int
	prefix        byte
	active        int
	missing       bool
	foreign       bool
	writing       bool
	name          [52]byte
	headerScratch [saveHeaderSize]byte
}

func (f *FileSlots) Init(store Store) {
	*f = FileSlots{}
	f.store, f.prefix, f.active = store, 'N', -1
}

func (f *FileSlots) close() {
	if f.file != nil {
		if f.writing {
			f.file.Flush()
		}
		f.file.Close()
		f.file = nil
	}
	f.active = -1
	f.missing, f.foreign, f.writing = false, false, false
}

func view(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func appendHex8(b []byte, v uint32) []byte {
	const digits = "0123456789abcdef"
	for shift := 28; shift >= 0; shift -= 4 {
		b = append(b, digits[(v>>uint(shift))&15])
	}
	return b
}

func appendUint(b []byte, v uint32) []byte {
	var tmp [10]byte
	i := len(tmp)
	for {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
		if v == 0 {
			break
		}
	}
	return append(b, tmp[i:]...)
}

func (f *FileSlots) path(slot uint32) string {
	b := append(f.name[:0], f.folder[:f.folderLen]...)
	b = append(b, '/', f.prefix)
	b = appendUint(b, slot)
	b = append(b, ".SAV"...)
	return view(b)
}

func (f *FileSlots) seek(offset uint32) bool { return f.file.Seek(offset) }

func (f *FileSlots) openRead(slot uint32) bool {
	if f.active == int(slot) && !f.writing {
		return !f.foreign
	}
	f.close()
	f.active = int(slot)
	name := f.path(slot)
	f.missing = !f.store.Exists(name)
	if f.missing {
		return true
	}
	f.file = f.store.Open(name, OpenRead)
	if f.file == nil || f.file.IsDir() {
		f.foreign = true
		return false
	}
	var h SaveHeader
	size := f.file.Size()
	ok := size <= JournalSlotSize && size >= saveHeaderSize && f.file.Read(f.headerScratch[:]) == saveHeaderSize
	if ok {
		h.decode(&f.headerScratch)
	}
	f.foreign = !ok || h.Magic != JournalMagic || h.Version != 2 || !SupportedSaveSize(h.Size)
	return !f.foreign
}

func (f *FileSlots) Finish()           { f.close() }
func (f *FileSlots) Directory() string { return view(f.folder[:f.folderLen]) }

func (f *FileSlots) Begin(device uint64, review bool) bool {
	f.close()
	f.prefix = 'N'
	if review {
		f.prefix = 'T'
	}
	b := append(f.folder[:0], "/WIOGOTCH/"...)
	b = appendHex8(b, uint32(device>>32))
	parentLen := len(b)
	b = append(b, '/')
	b = appendHex8(b, uint32(device))
	f.folderLen = len(b)
	if !f.store.Mount() {
		return false
	}
	for _, n := range [3]int{len("/WIOGOTCH"), parentLen, f.folderLen} {
		name := view(f.folder[:n])
		if !f.store.Exists(name) && !f.store.Mkdir(name) {
			f.store.Unmount()
			return false
		}
	}
	return true
}

func (f *FileSlots) End() {
	f.close()
	f.store.Unmount()
}

func (f *FileSlots) Read(address uint32, data []byte) bool {
	slot, offset, count := address/JournalSlotSize, address%JournalSlotSize, uint32(len(data))
	if slot >= JournalSlots || count > JournalSlotSize-offset || !f.openRead(slot) {
		return false
	}
	if f.missing {
		for i := range data {
			data[i] = 255
		}
		return true
	}
	size := f.file.Size()
	available := uint32(0)
	if offset < size {
		available = size - offset
	}
	if available > count {
		available = count
	}
	if available != 0 && (!f.seek(offset) || f.file.Read(data[:available]) != int(available)) {
		return false
	}
	for i := available; i < count; i++ {
		data[i] = 255
	}
	return true
}

func (f *FileSlots) Erase(address uint32, count uint32) bool {
	slot := address / JournalSlotSize
	if slot >= JournalSlots || address%JournalSlotSize != 0 || count != JournalSlotSize || !f.openRead(slot) {
		return false
	}
	create := f.missing
	f.close()
	mode := OpenWrite
	if create {
		mode = OpenWriteNew
	}
	f.file = f.store.Open(f.path(slot), mode)
	f.active = int(slot)
	f.writing = true
	return f.file != nil
}

func (f *FileSlots) Write(address uint32, data []byte) bool {
	slot, offset := address/JournalSlotSize, address%JournalSlotSize
	return slot < JournalSlots && uint32(len(data)) <= JournalSlotSize-offset && f.active == int(slot) && f.writing &&
		f.file != nil && f.seek(offset) && f.file.Write(data) == len(data)
}

// SdBackup keeps a second journal on the SD card (SdBackup.h).
type SdBackup struct {
	store                                             Store
	files                                             FileSlots
	journal                                           Journal
	device                                            uint64
	attemptedAt                                       uint32
	review, available, verified, pending, failedWrite bool
	Restored                                          bool
	clock                                             Millis
}

// Millis is the uptime clock the SD backup uses for its retry timing. It is an
// interface rather than a function value so the firmware's stack check can
// follow the call.
type Millis interface{ Millis() uint32 }

func (s *SdBackup) Init(store Store, clock Millis) {
	*s = SdBackup{}
	s.store, s.clock = store, clock
	s.files.Init(store)
	s.journal.Init(&s.files, 0)
}

func (s *SdBackup) mount(ms uint32) {
	s.attemptedAt = ms
	s.available = s.files.Begin(s.device, s.review)
	if s.available {
		s.journal.Reset()
		s.verified = false
		s.pending = true
		s.failedWrite = false
	}
}

func (s *SdBackup) Begin(id uint64, test bool, ms uint32) {
	s.device = id
	s.review = test
	s.mount(ms)
}

func (s *SdBackup) Poll(ms uint32, allowMount bool) {
	if s.available && !s.store.Connected() {
		s.files.End()
		s.available, s.verified, s.pending, s.failedWrite = false, false, false, false
		s.attemptedAt = ms - 30000
	}
	if allowMount && !s.available && s.store.Connected() && Elapsed(ms, s.attemptedAt, 30000) {
		s.mount(ms)
	}
}

func (s *SdBackup) Mounted() bool      { return s.available }
func (s *SdBackup) OK() bool           { return s.verified }
func (s *SdBackup) Failed() bool       { return s.failedWrite }
func (s *SdBackup) Needed() bool       { return s.available && s.pending }
func (s *SdBackup) Error() SaveFailure { return s.journal.Error() }
func (s *SdBackup) Revision() uint32   { return s.journal.Revision() }
func (s *SdBackup) Directory() string  { return s.files.Directory() }

func (s *SdBackup) Load(m *Model) bool {
	s.Restored = s.available && s.journal.Load(m) && m.ID == s.device
	s.files.Finish()
	s.verified = s.Restored
	return s.Restored
}

func (s *SdBackup) Save(m *Model) bool {
	s.Poll(s.clock.Millis(), false)
	if !s.available {
		return false
	}
	s.verified = s.journal.Save(m)
	s.failedWrite = !s.verified
	s.pending = !s.verified
	s.files.Finish()
	if !s.verified {
		s.files.End()
		s.available = false
		s.attemptedAt = s.clock.Millis()
	}
	return s.verified
}
