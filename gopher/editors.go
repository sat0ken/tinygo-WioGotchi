package gopher

// Name keyboard (NameEditor.h), build options (Development.h) and credits
// (Credits.h).

type NameFocus uint8

const (
	FocusText NameFocus = iota
	FocusTabs
	FocusKeys
)

var nameGroups = [4]string{"abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "0123456789", "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"}

func nameLetters(group uint32) string {
	if group < 4 {
		return nameGroups[group]
	}
	return ""
}

var nameTabs = [5]string{"abc", "ABC", "123", "!?", "きめる"}

func nameTab(group uint32) string {
	if group < 5 {
		return nameTabs[group]
	}
	return nameTabs[0]
}

type NameEditor struct {
	Value                 Name
	Focus                 NameFocus
	Group, Cell, Position uint32
	Replace               bool
}

func newNameEditor() NameEditor {
	e := NameEditor{Focus: FocusKeys, Replace: true}
	e.Value.Set("gopher")
	return e
}

func (e *NameEditor) Begin(current *Name) {
	*e = newNameEditor()
	e.Value.Set(current.String())
	e.Position = uint32(e.Value.Len())
}

func (e *NameEditor) Move(dx, dy int) {
	if e.Focus == FocusText {
		if dx != 0 {
			e.Replace = false
			e.Position = uint32(clamp(int(e.Position)+dx, 0, e.Value.Len()))
		}
		if dy > 0 {
			e.Focus = FocusTabs
		}
		return
	}
	if e.Focus == FocusTabs {
		const count = 5
		if dx != 0 {
			e.Group = uint32((int(e.Group) + dx + count) % count)
			e.Cell = 0
		}
		if dy < 0 {
			e.Focus = FocusText
		}
		if dy > 0 && e.Group < 4 {
			e.Focus = FocusKeys
		}
		return
	}
	count := uint32(len(nameLetters(e.Group)))
	if count == 0 {
		return
	}
	if dx != 0 {
		e.Cell = uint32((int(e.Cell) + dx + int(count)) % int(count))
	}
	if dy < 0 {
		if e.Cell < 8 {
			e.Focus = FocusTabs
		} else {
			e.Cell -= 8
		}
	}
	if dy > 0 {
		if e.Cell+8 < count {
			e.Cell += 8
		} else if e.Cell%8 < count {
			e.Cell = e.Cell % 8
		} else {
			e.Cell = 0
		}
	}
}

func (e *NameEditor) Insert() bool {
	if e.Group >= 4 || e.Cell >= uint32(len(nameLetters(e.Group))) {
		return false
	}
	if e.Replace {
		e.Value[0] = 0
		e.Position = 0
		e.Replace = false
	}
	length := uint32(e.Value.Len())
	if length >= 16 {
		return false
	}
	copy(e.Value[e.Position+1:length+2], e.Value[e.Position:length+1])
	e.Value[e.Position] = nameLetters(e.Group)[e.Cell]
	e.Position++
	return true
}

func (e *NameEditor) Erase() {
	if e.Replace {
		e.Value[0] = 0
		e.Position = 0
		e.Replace = false
		return
	}
	if e.Position != 0 {
		length := uint32(e.Value.Len())
		copy(e.Value[e.Position-1:length], e.Value[e.Position:length+1])
		e.Position--
	}
}

// QuickLifecycle selects the one-minute review build (Development.h). Set it
// with -tags review.
const QuickLifecycle = quickLifecycle

const (
	NormalSaveBase = 4*1024*1024 - 8*32768
	ReviewSaveBase = NormalSaveBase - 8*32768
)

func ActiveTimings() *LifeTimings {
	if QuickLifecycle {
		return &ReviewTimings
	}
	return &NormalTimings
}

// RestartLifeStage starts a full interval when entering review mode or
// copying its save back.
func RestartLifeStage(m *Model, now uint32, timing *LifeTimings) {
	m.Now = now
	m.lastMinute = now / 60
	switch m.Pet.Stage {
	case StageEgg, StageWaiting:
		m.Pet.Since = now
	case StageBaby:
		m.Pet.Born = now
	case StageAdult:
		m.Pet.Born = now - timing.Baby
	}
}

const CreditsPages = 3
const CreatorName = "avocadoneko"

var creditTitles = [CreditsPages]string{"せいさくしゃ", "げんさくしゃ", "Assets"}

func creditTitle(page uint32) string { return creditTitles[page%CreditsPages] }

// Source: https://go.dev/brand and https://go.dev/blog/gopher
var creditLines = [CreditsPages][8]string{
	{CreatorName, "", "", "", "", "", "", ""},
	{"The Go gopher was designed", "by Renée French.", "", "CC BY 4.0",
		"go.dev/blog/gopher", "creativecommons.org/licenses/", "by/4.0/", ""},
	{"DOT ILLUST / nko", "dot-illust.net", "", "", "", "", "", ""},
}

func creditLine(page, line uint32) string { return creditLines[page%CreditsPages][line%8] }
