package gopher

// Menus, the name keyboard and screen transitions (Ui.h).

type Page uint8

const (
	PageHome Page = iota
	PageMenu
	PageStatus
	PageSettings
	PageName
	PageSleep
	PageMemories
	PageMemoryFriends
	PageFriends
	PagePeers
	PageTarget
	PageIncoming
	PageVisit
	PageActivity
	PagePrologue
	PageSleepPromise
	PageCredits
	PageSprites
	PageSensors
	PageClock
	PageVisitFarewell
	PageAdmin
	PageSouvenirs
	PageSouvenirSlot
	PageGames
)

type Key uint8

const (
	KeyLeft Key = iota
	KeyRight
	KeyUp
	KeyDown
	KeyConfirm
	KeyBack
	KeyMenu
	KeyMiddle
)

type MenuTab uint8

const (
	MenuCare MenuTab = iota
	MenuOther
)

type Intent uint8

const (
	IntentNone Intent = iota
	IntentRadio
	IntentScan
	IntentInvite
	IntentAccept
	IntentReject
	IntentLeave
)

const (
	MenuCount    = 15
	CreditsItem  = 12
	AdminItem    = 13
	SouvenirItem = 14
	MenuColumns  = 3
	PreviewForms = 10

	SensorsSetting = 6
	ClockSetting   = 7
	SpritesSetting = 8
)

// SettingsCount includes the sprite viewer only in the review build.
var SettingsCount = settingsBase()

func settingsBase() int {
	if QuickLifecycle {
		return 9
	}
	return 8
}

func previewStage(row uint32) Stage {
	if row == 9 {
		return StageAngel
	}
	if row != 0 {
		return StageAdult
	}
	return StageBaby
}

func previewForm(row uint32) Form {
	if row != 0 && row < 9 {
		return Form(row - 1)
	}
	return FormMaru
}

func previewName(row uint32) string {
	if row == 9 {
		return "てんし"
	}
	if row != 0 {
		return formName(previewForm(row))
	}
	return "ベビゴーファー"
}

func hasFarewell(m *Model) bool { return m.Pet.Stage == StageAngel && !m.Sleeping() }

func menuCount(m *Model, tab MenuTab) uint32 { return 6 }

func settingsCount(m *Model) int { return SettingsCount + int(b2u(AdminEnabled(m))) }

var careItems = [6]uint32{2, 0, 1, 3, 4, 5}

// Farewell stays on Home; owner diagnostics live in Settings.
var otherItems = [6]uint32{6, 8, 9, 10, SouvenirItem, CreditsItem}

// menuItem maps a grid position to an item; each menu page fits one grid.
func menuItem(position uint32, tab MenuTab) uint32 {
	if tab == MenuCare {
		return careItems[position]
	}
	return otherItems[position]
}

var menuNames = [MenuCount]string{"ごはん", "おやつ", "そうじ", "なでる", "あそぶ", "たいじ", "おでかけ", "じょうたい", "おもいで", "ともだち", "せってい", "みおくる", "クレジット", "かんり", "おたから"}

func menuName(n uint32) string { return menuNames[n%MenuCount] }

func menuNameSocial(n uint32, social *Social) string {
	if n == 6 && social.Phase == PhaseVisiting {
		if social.Guest {
			return "かえる"
		}
		return "またね"
	}
	return menuName(n)
}

type Ui struct {
	Page                                                Page
	Menu                                                MenuTab
	Cursor, Field, memory                               int
	Frame, toastAt                                      uint32
	FoundAt                                             uint32
	FoundItem, FoundCount                               uint8
	souvenirItem, souvenirSlot                          uint8
	souvenirRemove                                      bool
	toast                                               string
	name                                                NameEditor
	RoomMotion                                          RoomMotion
	Sensors                                             Sensors
	Clock                                               ClockEditor
	admin                                               AdminState
	ClockRequired, ClockApply                           bool
	clockReturn                                         Page
	bed, wake                                           uint16
	newGeneration, Dirty, SaveError, SensorOK, Scanning bool
	SDAvailable, SDBackupOK, SDBackupError              bool
	Intent                                              Intent
	Peers                                               [8]Profile
	PeerCount                                           uint8
	ChosenPeer                                          uint32
	prologue                                            uint32
	goOut                                               bool
}

// NewUi returns the state the original's default member initializers give.
func NewUi() Ui {
	var u Ui
	u.Init()
	return u
}

// Init resets u in place, as Ui's constructor.
func (u *Ui) Init() {
	*u = Ui{}
	u.bed, u.wake, u.SensorOK, u.goOut = 23*60, 7*60, true, true
	u.FoundItem = NoSouvenir
	u.name = newNameEditor()
	u.RoomMotion = newRoomMotion()
	u.Clock = newClockEditor()
	for i := range u.Peers {
		u.Peers[i].Stage = StageBaby
	}
}

func (u *Ui) Home() {
	u.Page = PageHome
	u.Cursor = 0
}

func (u *Ui) SyncVisit(social *Social) {
	if social.Phase == PhaseVisiting && u.Page == PageHome {
		u.Page = PageVisit
	}
	if social.Phase != PhaseVisiting && u.Page == PageVisitFarewell {
		u.Home()
	}
}

func (u *Ui) openMenu(tab MenuTab) {
	if u.Page != PageMenu || u.Menu != tab {
		u.Cursor = 0
	}
	u.Menu = tab
	u.Page = PageMenu
}

func (u *Ui) Say(text string, now uint32) {
	u.toast = text
	u.toastAt = now
}

func (u *Ui) openSleep(m *Model, next bool) {
	u.bed = m.Settings.Bed
	u.wake = m.Settings.Wake
	u.Field = 0
	u.newGeneration = next
	u.Page = PageSleep
}

func (u *Ui) openName(m *Model) {
	u.name.Begin(&m.Settings.Username)
	u.Page = PageName
}

func (u *Ui) OpenClock(m *Model, candidate uint32) {
	if candidate == 0 {
		candidate = m.Now
	}
	u.Clock.Begin(candidate)
	switch {
	case m.Settings.Configured == 0:
		u.clockReturn = PageSleepPromise
	case u.ClockRequired:
		u.clockReturn = PageHome
	default:
		u.clockReturn = PageSettings
	}
	u.Page = PageClock
}

func (u *Ui) Boot(m *Model, needsClock bool, candidate uint32) {
	u.ClockRequired = needsClock
	if candidate != 0 {
		u.Clock.Begin(candidate)
	} else {
		u.Clock.Begin(m.Now)
	}
	if m.Settings.Configured == 0 {
		u.Page = PagePrologue
		u.prologue = 0
	} else if u.ClockRequired {
		u.OpenClock(m, candidate)
	}
}

func (u *Ui) result(r Result, now uint32) {
	switch r {
	case ResultSleeping:
		u.Say("ねてるよ", now)
	case ResultIll:
		u.Say("バグがいるよ", now)
	case ResultCooldown:
		u.Say("もうすこし まってね", now)
	case ResultOk, ResultFull:
	default:
		u.Say("いまは できないよ", now)
	}
}

func refusal(m *Model) Result {
	if m.Pet.Bugs != 0 {
		return ResultIll
	}
	if m.Sleeping() {
		return ResultSleeping
	}
	return ResultUnavailable
}

func (u *Ui) KeyEnabled(key Key, social *Social) bool {
	if key == KeyConfirm {
		return false
	}
	switch u.Page {
	case PageHome:
		return key == KeyMiddle || key == KeyMenu
	case PageStatus:
		return key == KeyBack
	case PageMenu:
		return key != KeyMenu
	case PagePrologue, PageSleepPromise, PageIncoming, PageSouvenirSlot, PageSleep:
		return key != KeyMenu
	}
	if u.Page == PageGames && key == KeyMenu {
		return false
	}
	if u.Page == PageVisit && social.Phase == PhaseVisiting {
		return key == KeyMenu || (key == KeyBack && !social.Guest)
	}
	if u.Page == PageVisitFarewell {
		return key == KeyBack || key == KeyMiddle
	}
	return true
}

func (u *Ui) Key(key Key, m *Model, social *Social, activity *Activity, ms uint32) {
	if !u.KeyEnabled(key, social) {
		return
	}
	if u.Page == PageAdmin {
		if !AdminEnabled(m) {
			u.Home()
			return
		}
		a := &u.admin
		switch key {
		case KeyBack:
			if a.View == AdminScores {
				u.Page = PageSettings
				u.Cursor = SettingsCount
			} else {
				a.View = AdminScores
			}
		case KeyMenu:
			if a.View == AdminForecast {
				a.View = AdminRecords
			} else {
				a.View = AdminForecast
			}
		case KeyMiddle:
			switch a.View {
			case AdminScores:
				a.View = AdminRecords
			case AdminRecords:
				a.RecordPage = (a.RecordPage + 1) % AdminRecordPages
			default:
				a.Action = (a.Action + 1) % ForecastActions
			}
		default:
			direction := 0
			if key == KeyLeft || key == KeyUp {
				direction = -1
			} else if key == KeyRight || key == KeyDown {
				direction = 1
			}
			if a.View == AdminRecords {
				a.RecordPage = uint32((int(a.RecordPage) + direction + AdminRecordPages) % AdminRecordPages)
			} else if a.View == AdminForecast && (key == KeyLeft || key == KeyRight) {
				a.Action = uint32((int(a.Action) + direction + ForecastActions) % ForecastActions)
			} else {
				a.Form = uint32((int(a.Form) + direction + 8) % 8)
			}
		}
		return
	}
	if u.Page == PageSouvenirs {
		switch key {
		case KeyBack:
			u.openMenu(MenuOther)
			u.Cursor = 4
		case KeyMenu:
			u.Home()
			u.SyncVisit(social)
		case KeyLeft, KeyRight, KeyUp, KeyDown:
			position := int(souvenirPosition(uint32(u.souvenirItem)))
			if key == KeyLeft || key == KeyRight {
				d := 1
				if key == KeyLeft {
					d = -1
				}
				position = (position + d + SouvenirCount) % SouvenirCount
			}
			if key == KeyUp && position >= 4 {
				position -= 4
			}
			if key == KeyDown && position+4 < SouvenirCount {
				position += 4
			}
			u.souvenirItem = SouvenirOrder[position]
		case KeyMiddle:
			if m.Souvenirs.Counts[u.souvenirItem] == 0 {
				u.Say("まだ もってないよ", ms)
			} else {
				u.souvenirSlot = 0
				u.souvenirRemove = false
				u.Page = PageSouvenirSlot
			}
		}
		return
	}
	if u.Page == PageSouvenirSlot {
		switch {
		case key == KeyBack:
			u.Page = PageSouvenirs
		case key == KeyLeft || key == KeyRight:
			d := 1
			if key == KeyLeft {
				d = -1
			}
			u.souvenirSlot = uint8((int(u.souvenirSlot) + d + SouvenirSlots) % SouvenirSlots)
			u.souvenirRemove = false
		case (key == KeyUp || key == KeyDown) && m.Souvenirs.Displayed[u.souvenirSlot] != NoSouvenir:
			u.souvenirRemove = !u.souvenirRemove
		case key == KeyMiddle:
			kind := uint32(u.souvenirItem)
			if u.souvenirRemove {
				kind = NoSouvenir
			}
			if m.Souvenirs.place(uint32(u.souvenirSlot), kind) {
				u.Dirty = true
				u.Page = PageSouvenirs
			} else {
				u.Say("かざるぶんが ないよ", ms)
			}
		}
		return
	}
	if u.Page == PageHome {
		if hasFarewell(m) {
			if key == KeyMiddle {
				u.openSleep(m, true)
			}
			return
		}
		if key == KeyMiddle {
			u.Page = PageStatus
		} else if key == KeyMenu {
			u.openMenu(MenuCare)
		}
		return
	}
	if u.Page == PageStatus {
		if key == KeyBack {
			u.Home()
		}
		return
	}
	if u.Page == PageMenu && key == KeyBack {
		u.Home()
		u.SyncVisit(social)
		return
	}
	if u.Page == PageVisit && social.Phase == PhaseVisiting {
		if key == KeyMenu {
			u.openMenu(MenuOther)
		} else if key == KeyBack && !social.Guest {
			u.Page = PageVisitFarewell
		}
		return
	}
	if u.Page == PageVisitFarewell {
		if social.Phase != PhaseVisiting {
			u.Home()
			return
		}
		if key == KeyBack {
			u.Page = PageVisit
		} else if key == KeyMiddle {
			u.Intent = IntentLeave
		}
		return
	}
	// Only the labelled top middle button confirms; joystick presses are disabled.
	if key == KeyMiddle {
		key = KeyConfirm
	}
	confirm := key == KeyConfirm
	direction := 0
	if key == KeyLeft || key == KeyUp {
		direction = -1
	} else if key == KeyRight || key == KeyDown {
		direction = 1
	}
	switch u.Page {
	case PagePrologue:
		if key == KeyBack && u.prologue != 0 {
			u.prologue--
		}
		if confirm && u.prologue == 2 {
			u.openName(m)
		} else if confirm {
			u.prologue++
		}
		return
	case PageSleepPromise:
		if confirm {
			u.Page = PageSleep
		}
		if key == KeyBack {
			u.openName(m)
		}
		return
	case PageName:
		dx, dy := 0, 0
		switch key {
		case KeyLeft:
			dx = -1
		case KeyRight:
			dx = 1
		case KeyUp:
			dy = -1
		case KeyDown:
			dy = 1
		}
		u.name.Move(dx, dy)
		if key == KeyBack {
			if m.Settings.Configured != 0 {
				u.Page = PageSettings
				u.Cursor = 0
			} else {
				u.Page = PagePrologue
				u.prologue = 2
			}
			return
		}
		if key == KeyMenu {
			u.name.Erase()
		}
		if confirm {
			switch u.name.Focus {
			case FocusText:
				u.name.Focus = FocusKeys
			case FocusTabs:
				if u.name.Group < 4 {
					u.name.Focus = FocusKeys
				}
			default:
				if !u.name.Insert() {
					u.Say("16もじまでだよ", ms)
				}
			}
		}
		if confirm && u.name.Focus == FocusTabs && u.name.Group == 4 {
			if !validName(&u.name.Value) {
				u.Say("なまえを いれてね", ms)
			} else {
				m.Settings.Username = u.name.Value
				u.Dirty = true
				if m.Settings.Configured == 0 {
					u.openSleep(m, false)
					u.Page = PageSleepPromise
					if u.ClockRequired {
						u.OpenClock(m, u.Clock.Timestamp())
					}
				} else {
					u.Page = PageSettings
					u.Cursor = 0
					u.Intent = IntentRadio
				}
			}
		}
		return
	case PageClock:
		if key == KeyLeft || key == KeyRight {
			if key == KeyLeft {
				u.Clock.Move(-1)
			} else {
				u.Clock.Move(1)
			}
		}
		if key == KeyUp || key == KeyDown {
			if key == KeyUp {
				u.Clock.Adjust(1)
			} else {
				u.Clock.Adjust(-1)
			}
		}
		if confirm {
			u.ClockApply = true
			u.Page = u.clockReturn
			if u.Page == PageSettings {
				u.Cursor = ClockSetting
			}
		} else if key == KeyBack && (!u.ClockRequired || m.Settings.Configured == 0) {
			if m.Settings.Configured == 0 {
				u.openName(m)
			} else {
				u.Page = PageSettings
				u.Cursor = ClockSetting
			}
		} else if key == KeyMenu && !u.ClockRequired {
			u.Home()
		}
		return
	case PageSleep:
		if key == KeyLeft || key == KeyRight {
			u.Field = 1 - u.Field
		}
		if key == KeyUp || key == KeyDown {
			step := -15
			if key == KeyUp {
				step = 15
			}
			if u.Field == 0 {
				offset := (int(u.bed) + 1440 - 1200) % 1440
				offset = (offset + step + 315) % 315
				u.bed = uint16((1200 + offset) % 1440)
			} else {
				u.wake = uint16(240 + (int(u.wake)-240+step+315)%315)
			}
		}
		if confirm {
			if e := sleepError(u.bed, u.wake); e != SleepOK {
				u.Say(sleepErrorText(e), ms)
			} else {
				m.setSleep(u.bed, u.wake)
				m.Settings.Configured = 1
				if u.newGeneration {
					m.nextGeneration()
				}
				u.newGeneration = false
				u.Dirty = true
				u.Home()
				m.DiscoverEgg()
			}
		}
		if key == KeyBack {
			if m.Settings.Configured != 0 {
				u.newGeneration = false
				u.Home()
			} else {
				u.Page = PageSleepPromise
			}
		}
		return
	case PageActivity:
		if activity.Catching() {
			if key == KeyBack {
				activity.FinishCatch(m, ms)
				*activity = NewActivity()
				u.Page = PageGames
				u.Cursor = 1
				u.Dirty = true
			} else if confirm && activity.Round == RoundCatchResult {
				if !m.CanSocialize() {
					u.result(refusal(m), ms)
				} else if !u.SensorOK {
					u.Say("センサーを たしかめてね", ms)
				} else {
					activity.startCatch(m, ms)
				}
			}
			return
		}
		if key == KeyBack || key == KeyMenu {
			if activity.Round == RoundDebug {
				m.debugHit(0)
			}
			if activity.Round == RoundBalance {
				m.played(0)
			}
			balance := activity.Game() || activity.balanceResult
			debugging := activity.Debugging() || activity.Round == RoundResult
			previous := activity.Round
			*activity = NewActivity()
			u.Home()
			u.Dirty = true
			if key == KeyBack {
				if balance {
					u.Page = PageGames
					u.Cursor = 0
				} else if previous != RoundEvolution {
					u.openMenu(MenuCare)
					switch {
					case debugging:
						u.Cursor = 5
					case previous == RoundPet:
						u.Cursor = 3
					case previous == RoundSnack:
						u.Cursor = 2
					case previous == RoundFeed:
						u.Cursor = 1
					default:
						u.Cursor = 0
					}
				}
			}
		}
		return
	case PageGames:
		if key == KeyBack {
			u.openMenu(MenuCare)
			u.Cursor = 4
		} else if direction != 0 {
			u.Cursor = 1 - u.Cursor
		} else if confirm {
			if !m.CanSocialize() {
				u.result(refusal(m), ms)
				return
			}
			if !u.SensorOK {
				u.Say("センサーを たしかめてね", ms)
				return
			}
			if u.Cursor != 0 {
				activity.startCatch(m, ms)
			} else {
				activity.Start(RoundBalanceCountdown, ms)
			}
			u.Page = PageActivity
		}
		return
	case PageIncoming:
		if confirm && social.accept(m) {
			u.Intent = IntentAccept
			u.Page = PageVisit
		}
		if key == KeyBack || key == KeyMenu {
			u.Intent = IntentReject
			u.Home()
		}
		return
	case PageVisit:
		if key == KeyBack {
			u.Intent = IntentLeave
		}
		return
	case PageCredits:
		if key == KeyBack {
			u.openMenu(MenuOther)
			u.Cursor = int(menuCount(m, u.Menu)) - 1
		} else if key == KeyMenu {
			u.Home()
		} else if direction != 0 || confirm {
			d := direction
			if d == 0 {
				d = 1
			}
			u.Cursor = (u.Cursor + d + CreditsPages) % CreditsPages
		}
		return
	case PageSprites:
		if key == KeyBack {
			u.Page = PageSettings
			u.Cursor = SpritesSetting
		} else if key == KeyMenu {
			u.Home()
		} else if direction != 0 {
			u.Cursor = (u.Cursor + direction + PreviewForms) % PreviewForms
		} else if confirm {
			u.Field = (u.Field + 1) % 5
		}
		return
	case PageSensors:
		if key == KeyBack {
			u.Page = PageSettings
			u.Cursor = SensorsSetting
		} else if key == KeyMenu {
			u.Home()
		} else if direction != 0 || confirm {
			u.Field = 1 - u.Field
		}
		return
	}
	if key == KeyBack || key == KeyMenu {
		switch {
		case u.Page == PageMemoryFriends:
			u.Page = PageMemories
		case key == KeyMenu:
			u.Home()
		case u.Page == PageTarget:
			u.Page = PagePeers
			u.Cursor = int(u.ChosenPeer)
		case u.Page == PageSettings || u.Page == PageMemories || u.Page == PageFriends || u.Page == PagePeers:
			previous := u.Page
			u.openMenu(MenuOther)
			switch previous {
			case PageSettings:
				u.Cursor = 3
			case PageMemories:
				u.Cursor = 1
			case PageFriends:
				u.Cursor = 2
			default:
				u.Cursor = 0
			}
		default:
			u.Home()
		}
		return
	}
	if u.Page == PageMenu {
		count := int(menuCount(m, u.Menu))
		if key == KeyUp || key == KeyDown {
			next := u.Cursor + MenuColumns
			if key == KeyUp {
				next = u.Cursor - MenuColumns
			}
			if next >= 0 && next < count {
				u.Cursor = next
			}
		} else if key == KeyLeft || key == KeyRight {
			column, row := u.Cursor%MenuColumns, u.Cursor/MenuColumns
			next := column + direction
			if next < 0 || next >= MenuColumns {
				if social.Phase != PhaseVisiting {
					if u.Menu == MenuCare {
						u.Menu = MenuOther
					} else {
						u.Menu = MenuCare
					}
				}
				next = (next + MenuColumns) % MenuColumns
			}
			u.Cursor = row*MenuColumns + next
		}
		if !confirm {
			return
		}
		item := menuItem(uint32(u.Cursor), u.Menu)
		switch {
		case item < 4:
			poop := m.Pet.Poop
			cleanedAfter := m.Pet.LastCare[CareClean]
			r := m.care(Care(item))
			u.result(r, ms)
			if r == ResultOk || r == ResultFull {
				var kind Round
				switch {
				case r == ResultFull:
					kind = RoundRefuse
				case item == 3:
					kind = RoundPet
				case item == 2:
					kind = RoundClean
				case item == 1:
					kind = RoundSnack
				default:
					kind = RoundFeed
				}
				activity.Start(kind, ms)
				if item == 2 {
					activity.cleanedPoop = poop
					activity.cleanedAfter = cleanedAfter
				}
				u.Page = PageActivity
				u.Dirty = true
			}
		case item == 4:
			if !m.CanSocialize() {
				u.result(refusal(m), ms)
				return
			}
			if !u.SensorOK {
				u.Say("センサーを たしかめてね", ms)
				return
			}
			u.Page = PageGames
			u.Cursor = 0
		case item == 5:
			if !m.Alive() || m.Pet.Bugs == 0 {
				u.Say("バグは いないよ", ms)
				return
			}
			if m.Sleeping() {
				u.result(ResultSleeping, ms)
				return
			}
			if m.Now < m.Pet.NextDebug {
				u.result(ResultCooldown, ms)
				return
			}
			activity.Start(RoundDebugCountdown, ms)
			u.Page = PageActivity
		case item == 6:
			if social.Phase == PhaseVisiting {
				if social.Guest {
					u.Intent = IntentLeave
				} else {
					u.Page = PageVisitFarewell
				}
				return
			}
			if !m.CanSocialize() {
				u.result(refusal(m), ms)
				return
			}
			if !RadioSupported {
				u.Say(RadioUnsupported, ms)
				return
			}
			if !social.Enabled {
				social.Enabled = true
				u.Intent = IntentRadio
			} else {
				u.Intent = IntentScan
			}
			u.Page = PagePeers
			u.Cursor = 0
			u.Scanning = true
		case item == 8:
			u.Page = PageMemories
			if m.MemoryCount != 0 {
				u.memory = int(m.MemoryCount) - 1
			} else {
				u.memory = 0
			}
		case item == 9:
			u.Page = PageFriends
			u.Cursor = 0
		case item == 10:
			u.Page = PageSettings
			u.Cursor = 0
		case item == CreditsItem:
			u.Page = PageCredits
			u.Cursor = 0
		case item == SouvenirItem:
			u.Page = PageSouvenirs
			u.souvenirItem = 0
		case item == AdminItem && AdminEnabled(m):
			u.Page = PageAdmin
			u.admin = AdminState{}
		default:
			u.openSleep(m, true)
		}
		return
	}
	if u.Page == PageSettings {
		n := settingsCount(m)
		if u.Cursor >= n {
			u.Cursor = n - 1
		}
		if direction != 0 {
			u.Cursor = (u.Cursor + direction + n) % n
		}
		if !confirm {
			return
		}
		if u.Cursor == SettingsCount && AdminEnabled(m) {
			u.Page = PageAdmin
			u.admin = AdminState{}
			return
		}
		if u.Cursor == SensorsSetting {
			u.Page = PageSensors
			u.Field = 0
			return
		}
		if u.Cursor == ClockSetting {
			if social.Phase == PhaseVisiting {
				u.Say("こうりゅうの あとで", ms)
			} else {
				u.OpenClock(m, 0)
			}
			return
		}
		if u.Cursor == SpritesSetting && QuickLifecycle {
			u.Page = PageSprites
			u.Cursor = 0
			u.Field = 0
			return
		}
		switch u.Cursor {
		case 0:
			u.openName(m)
		case 1:
			u.Say("つぎのせだいで", ms)
		case 2:
			m.Settings.Sound ^= 1
		case 3:
			m.Settings.AutoOff ^= 1
		case 4:
			levels := [4]uint8{100, 60, 30, 10}
			i := 0
			for i < 3 && levels[i] != m.Settings.Brightness {
				i++
			}
			m.Settings.Brightness = levels[(i+1)%4]
		case 5:
			if !RadioSupported {
				u.Say(RadioUnsupported, ms)
				return
			}
			social.Enabled = !social.Enabled
			u.Intent = IntentRadio
		}
		u.Dirty = true
		return
	}
	switch u.Page {
	case PageMemories:
		if direction != 0 && m.MemoryCount != 0 {
			u.memory = (u.memory + direction + int(m.MemoryCount)) % int(m.MemoryCount)
		}
		if confirm && m.MemoryCount != 0 {
			u.Page = PageMemoryFriends
			u.Cursor = 0
		}
	case PageFriends, PageMemoryFriends:
		if direction != 0 && m.FriendCount != 0 {
			u.Cursor = (u.Cursor + direction + int(m.FriendCount)) % int(m.FriendCount)
		}
	case PagePeers:
		if direction != 0 && u.PeerCount != 0 {
			u.Cursor = (u.Cursor + direction + int(u.PeerCount)) % int(u.PeerCount)
		}
		if confirm && u.PeerCount != 0 {
			u.ChosenPeer = uint32(u.Cursor)
			u.goOut = true
			u.Page = PageTarget
		}
		if confirm && u.PeerCount == 0 {
			u.Intent = IntentScan
			u.Scanning = true
		}
	case PageTarget:
		if direction != 0 {
			u.goOut = !u.goOut
		}
		if confirm && social.invite(m, &u.Peers[u.ChosenPeer], u.goOut, m.random()) {
			u.Intent = IntentInvite
			u.Page = PageVisit
		}
	}
}
