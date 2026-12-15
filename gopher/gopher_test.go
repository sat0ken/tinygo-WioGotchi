package gopher

import (
	"testing"
)

type testFlash struct{ b []byte }

func newTestFlash() *testFlash {
	f := &testFlash{make([]byte, JournalSlots*JournalSlotSize)}
	for i := range f.b {
		f.b[i] = 0xff
	}
	return f
}
func (f *testFlash) Read(a uint32, p []byte) bool { copy(p, f.b[a:]); return int(a)+len(p) <= len(f.b) }
func (f *testFlash) Write(a uint32, p []byte) bool {
	for i, v := range p {
		f.b[int(a)+i] &= v
	}
	return true
}
func (f *testFlash) Erase(a, n uint32) bool {
	for i := a; i < a+n; i++ {
		f.b[i] = 0xff
	}
	return true
}

func baby() *Model {
	m := &Model{}
	m.Reset()
	m.Begin(20000*Day+8*Hour, 12345, 1)
	m.Settings.Configured = 1
	m.Pet.Stage = StageBaby
	m.Pet.Born = m.Now
	return m
}

func TestJournalRoundTripAndRotation(t *testing.T) {
	flash := newTestFlash()
	var j Journal
	j.Init(flash, 0)
	m := baby()
	for i := 0; i < 20; i++ {
		m.Pet.Food = int32(100 * i)
		if !j.Save(m) {
			t.Fatalf("save %d failed: %d", i, j.Error())
		}
	}
	var loaded Model
	var k Journal
	k.Init(flash, 0)
	if !k.Load(&loaded) || loaded.Pet.Food != 1900 || k.Revision() != 20 {
		t.Fatalf("load: food %d revision %d", loaded.Pet.Food, k.Revision())
	}
	// A torn write (no commit word) in the newest slot falls back to the previous save.
	slot := (k.current + 1) % JournalSlots
	m.Pet.Food = 5000
	if !k.Save(m) {
		t.Fatal("save")
	}
	commit := uint32(slot)*JournalSlotSize + saveHeaderSize + ModelSize
	for i := uint32(0); i < 4; i++ {
		flash.b[commit+i] = 0xff
	}
	var again Journal
	again.Init(flash, 0)
	if !again.Load(&loaded) || loaded.Pet.Food != 1900 {
		t.Fatalf("torn save not skipped: food %d", loaded.Pet.Food)
	}
}

func TestLegacySchemaFiveLoads(t *testing.T) {
	m := baby()
	m.Generation = 15
	m.Pet.Traits.Movement[1] = 2
	payload := append([]byte(nil), m.Bytes()[:LegacyModelSize]...)
	put32(payload, 5)
	flash := newTestFlash()
	h := SaveHeader{JournalMagic, 2, 42, LegacyModelSize, ^crcUpdate(0xffffffff, payload)}
	var hb [saveHeaderSize]byte
	h.encode(&hb)
	flash.Write(0, hb[:])
	flash.Write(saveHeaderSize, payload)
	var c [4]byte
	put32(c[:], JournalCommit)
	flash.Write(saveHeaderSize+LegacyModelSize, c[:])
	var j Journal
	j.Init(flash, 0)
	var loaded Model
	if !j.Load(&loaded) || loaded.Schema != 7 || loaded.Generation != 15 || loaded.Pet.Traits.Movement[1] != 2 {
		t.Fatalf("schema %d generation %d", loaded.Schema, loaded.Generation)
	}
}

var benchFrame Frame

func TestRenderDoesNotAllocate(t *testing.T) {
	m := baby()
	ui := NewUi()
	ui.Page = PageHome
	var social Social
	activity := NewActivity()
	m.Pet.Poop = 3
	m.Pet.Bugs = 2
	for page := PageHome; page <= PageGames; page++ {
		for _, round := range []Round{RoundNone, RoundBalance, RoundDebug, RoundPet, RoundFeed, RoundClean, RoundEvolution, RoundCatch, RoundCatchResult} {
			ui.Page = page
			activity = NewActivity()
			activity.Start(round, 0)
			allocs := testing.AllocsPerRun(5, func() {
				ui.Frame++
				Render(&benchFrame, m, &ui, &social, &activity, ui.Frame*80)
			})
			if allocs != 0 {
				t.Errorf("page %d round %d: Render allocates %.1f times per frame", page, round, allocs)
			}
		}
	}
}
