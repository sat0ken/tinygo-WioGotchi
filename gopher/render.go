package gopher

import "unsafe"

// Screens: the room, every page and the toast (Render.h).

// textBuf formats short labels into a fixed array, without allocating. The
// string str returns is a view of that array: use it before the next f().
type textBuf struct {
	b [96]byte
	n int
}

func (t *textBuf) s(v string) *textBuf {
	t.n += copy(t.b[t.n:], v)
	return t
}

func (t *textBuf) u(v uint32) *textBuf { return t.u0(v, 0) }

// u0 is "%0<width>u".
func (t *textBuf) u0(v uint32, width int) *textBuf {
	digits := 1
	for rest := v / 10; rest != 0; rest /= 10 {
		digits++
	}
	for i := digits; i < width && t.n < len(t.b); i++ {
		t.b[t.n] = '0'
		t.n++
	}
	if t.n+digits > len(t.b) {
		return t
	}
	for i := t.n + digits - 1; i >= t.n; i-- {
		t.b[i] = byte('0' + v%10)
		v /= 10
	}
	t.n += digits
	return t
}

func (t *textBuf) d(v int) *textBuf {
	if v < 0 {
		t.s("-")
		return t.u(uint32(-v))
	}
	return t.u(uint32(v))
}

func (t *textBuf) s2(v []byte) *textBuf {
	t.n += copy(t.b[t.n:], v)
	return t
}

func (t *textBuf) str() string {
	if t.n == 0 {
		return ""
	}
	return unsafe.String(&t.b[0], t.n)
}

type renderer struct{ t textBuf }

func (r *renderer) f() *textBuf {
	r.t.n = 0
	return &r.t
}

var screen renderer

func drawRoomForModel(c Canvas, model *Model, mode PcMode, frame uint32, preview *Souvenirs, selected int) {
	date := newClockEditor()
	date.Begin(model.Now)
	drawSeasonalRoom(c, date.Month, date.Day, date.Hour, date.Minute, mode, frame)
	if preview == nil {
		preview = &model.Souvenirs
	}
	windowsill(c, preview, selected)
}

func balanceSky(c Canvas, period SkyPeriod, frame uint32, cleared bool, passed uint32) {
	if period == SkyNight {
		balanceNightSky(c, frame, cleared, passed)
		picture(c, IllMoon, 263, 16, 36, true)
		return
	}
	if period == SkySunset {
		sunsetSky(c, 0, 0, 320, 212)
	} else {
		c.FillRect(0, 0, 320, 212, rgb(186, 218, 230))
	}
	if cleared {
		balanceRainbow(c, passed)
		picture(c, IllCloud, 8, 97, 80, true)
		picture(c, IllCloud, 232, 97, 80, true)
	} else {
		picture(c, IllCloud, 12, 23, 80, true)
		picture(c, IllCloud, 217, 41, 90, true)
	}
}

func egg(c Canvas, x, y int, frame uint32) {
	if frame%38 < 4 {
		x += 2
	}
	c.FillCircle(x, y, 24, Ink)
	c.FillCircle(x, y-13, 18, Ink)
	c.FillCircle(x, y, 21, White)
	c.FillCircle(x, y-13, 15, White)
	heart(c, x-8, y-5, Pink, 2)
	c.FillCircle(x-11, y-19, 3, Selected)
	c.FillCircle(x+12, y+12, 3, Selected)
	c.FillRect(x+9, y-18, 3, 9, Gold)
	c.FillRect(x+6, y-15, 9, 3, Gold)
	c.FillRect(x-12, y+11, 3, 9, Gold)
	c.FillRect(x-15, y+14, 9, 3, Gold)
}

func placementHash(value uint32) uint32 {
	value ^= value >> 16
	value *= 0x7feb352d
	value ^= value >> 15
	value *= 0x846ca68b
	return value ^ (value >> 16)
}

type floorClip struct{ canvas Rect }

func (f *floorClip) FillRect(x, y, w, h int, color uint16) {
	left, top := max(x, 0), max(y, 0)
	right, bottom := min(x+w, 320), min(y+h, 212)
	if right > left && bottom > top {
		f.canvas.FillRect(left, top, right-left, bottom-top, color)
	}
}

func (r *renderer) floorPoop(c Canvas, m *Model, count, cleanedAfter uint32, sweep int) {
	// Stable per cleaning cycle: adding a pile does not move the existing ones.
	// Use an independent hash so drawing never changes evolution's random state.
	seed := placementHash(uint32(m.ID) ^ uint32(m.ID>>32) ^ m.Generation ^ m.Pet.Born ^ cleanedAfter)
	random := seed
	var slots, ordered [39]uint8
	for i := range slots {
		slots[i] = uint8(i)
	}
	for i := uint32(38); i > 0; i-- {
		random = placementHash(random + 0x9e3779b9)
		at := random % (i + 1)
		slots[i], slots[at] = slots[at], slots[i]
	}
	used := 0
	// First piles use the open floor beside Gopher and in front of the bed.
	for pass := 0; pass < 2; pass++ {
		for _, slot := range slots {
			open := slot%13 >= 10 || (slot/13 == 2 && slot%13 < 4)
			if open == (pass == 0) {
				ordered[used] = slot
				used++
			}
		}
	}
	visible := min(count, 39)
	clipped := &poopClip
	*clipped = floorClip{c}
	for i := uint32(0); i < visible; i++ {
		slot := uint32(ordered[i])
		jitter := placementHash(seed + slot*0x9e3779b9)
		x, bottom := 3+int(slot%13)*24+int(jitter%7), 191+int(slot/13)*8+int((jitter>>8)%5)
		if x < sweep {
			x = sweep
		}
		if x < 320 {
			poopArt(clipped, x, bottom)
		}
	}
	if count > 39 && sweep < 0 {
		total := r.f().s("x").u(count).str()
		width := textWidth(total) + 10
		c.FillRoundRect(315-width, 188, width, 23, 3, Paper)
		textInk(c, total, 320-width, 190)
	}
}

func roomPcMode(model *Model, social *Social) PcMode {
	if social.Phase == PhaseVisiting && social.Guest {
		return PcAway
	}
	if model.Sleeping() {
		return PcSleeping
	}
	return PcCoding
}

func (r *renderer) home(c Canvas, m *Model, ui *Ui, social *Social, activity *Activity, ms uint32, preview *Souvenirs, selected int) {
	drawRoomForModel(c, m, roomPcMode(m, social), ui.Frame, preview, selected)
	if social.Phase == PhaseVisiting {
		if social.Guest {
			awayNote(c)
			return
		}
		st := DefaultGopher
		st.Happy = ui.Frame%60 < 25
		gopherArt(c, 60, 105, 2, m.Pet.Stage, m.Pet.Form, uint32(m.Pet.Color), ui.Frame, st)
		st.Happy = ui.Frame%60 >= 25
		gopherArt(c, 164, 105, 2, social.Peer.Stage, social.Peer.Form, uint32(social.Peer.Color), ui.Frame+18, st)
		return
	}
	if m.Pet.Stage == StageWaiting {
		return
	}
	if m.Pet.Stage == StageEgg {
		egg(c, 161, 169, ui.Frame)
		return
	}
	if activity.Round == RoundClean {
		r.floorPoop(c, m, uint32(activity.cleanedPoop), activity.cleanedAfter, cleaningMopX(ms-activity.Started)+42)
	} else {
		r.floorPoop(c, m, uint32(m.Pet.Poop), m.Pet.LastCare[CareClean], -20)
	}
	if m.Pet.Stage == StageAngel && !m.Sleeping() {
		c.FillRoundRect(98, 32, 207, 29, 4, Paper)
		textInk(c, "おわかれの じかん", 108, 38)
		gopherArt(c, 110, 74, 2, StageAngel, FormMaru, 0, ui.Frame, DefaultGopher)
		return
	}
	sick := m.Pet.Bugs > 0
	finding := ui.Page == PageHome && ui.FoundCount != 0 && !Elapsed(ms, ui.FoundAt, 4000) && !sick
	celebrating := !sick && activity.cleanCelebrating(ms)
	asleep := m.Sleeping()
	happy := celebrating || activity.Round == RoundPet || activity.Round == RoundFeed || activity.Round == RoundSnack ||
		(m.Pet.Joy > 7000 && ui.Frame%160 < 30)
	stage := m.Pet.Stage
	if stage == StageAngel && m.MemoryCount != 0 {
		stage = m.Memories[m.MemoryCount-1].Stage
	}
	if asleep {
		pose := sleepingPose(stage)
		pose.Y -= sleepBreath(ui.Frame)
		body := &sleepingBody
		*body = newCharacterCanvas(c, pose.X, pose.Y, stage == StageAdult)
		st := DefaultGopher
		st.Sleeping, st.Lying = true, true
		gopherArt(body, 0, 0, pose.Scale, stage, m.Pet.Form, uint32(m.Pet.Color), ui.Frame, st)
		sleepingZs(c, pose.X+roomExtent(stage)-17, pose.Y-4, ui.Frame, skyPeriod((m.Now/Hour)%24) == SkyNight)
		return
	}
	var pose RoomPose
	if sick {
		pose = sickPose(stage)
	} else {
		pose = ui.RoomMotion.pose(stage, ui.Frame, m.Pet.Health > 2500, activity.Round == RoundNone)
	}
	if celebrating || finding {
		pose = ui.RoomMotion.pose(stage, ui.Frame, false, false)
	}
	if activity.Round == RoundRefuse {
		if ui.Frame%8 < 4 {
			pose.X -= 4
		} else {
			pose.X += 4
		}
	}
	center, ground := pose.X+roomExtent(stage)/2, pose.Y+roomExtent(stage)
	jump := 0
	if !sick {
		jump = activity.cleanJump(ms, pose.Scale)
	}
	pose.Y -= jump
	feet, shadow := pose.Y+roomExtent(stage), 9*pose.Scale-jump/3
	hour := (m.Now / Hour) % 24
	c.FillRoundRect(center-shadow, ground-2, 2*shadow, 4, 2, pick(hour < 6 || hour >= 19, rgb(72, 87, 104), rgb(184, 146, 113)))
	walkPose := -1
	if pose.Walking {
		walkPose = int((ui.Frame / 3) % 2)
	}
	body := &roomBody
	*body = newCharacterCanvas(c, pose.X, pose.Y, stage == StageAdult)
	st := GopherStyle{Happy: happy, Weak: sick || m.Pet.Health < 2500, PoseOverride: walkPose,
		Mirrored: !finding && pose.Left, Sick: sick, HandsUp: finding}
	gopherArt(body, 0, 0, pose.Scale, stage, m.Pet.Form, uint32(m.Pet.Color), ui.Frame, st)
	if finding {
		first, _ := gopherSprites[gopherRow(stage, m.Pet.Form)*4].run(0)
		top := pose.Y + body.coordinate(int(first/50)*pose.Scale)
		r.found(c, uint32(ui.FoundItem), center, top)
	}
	if sick {
		row := gopherRow(stage, m.Pet.Form)
		first, _ := gopherSprites[row*4+sickSpritePose(row)].run(0)
		sicknessEffects(c, center, pose.Y+body.coordinate(int(first/50)*pose.Scale), pose.Scale, ui.Frame)
	}
	if celebrating {
		heart(c, clamp(center-17*pose.Scale, 0, 311), pose.Y-6, Pink, 1)
		heart(c, clamp(center+17*pose.Scale-9, 0, 311), pose.Y-12, Pink, 1)
	}
	if activity.Round == RoundPet {
		picture(c, IllPet, clamp(center-24+int(sinf(float32(ui.Frame)*0.2)*12), 0, 272), clamp(pose.Y-24, 3, 160), 48, true)
		picture(c, IllHeart, clamp(pose.X+roomExtent(stage)-10, 0, 288), clamp(pose.Y-12, 4, 170), 32, true)
	}
	if activity.Round == RoundFeed {
		picture(c, IllMeal, center-20, feet-40, 40, true)
	}
	if activity.Round == RoundSnack {
		icon(c, 1, center-16, feet-34, true, 32)
	}
	if activity.Round == RoundClean {
		mopClip = floorClip{c}
		mopArt(&mopClip, cleaningMopX(ms-activity.Started), 162, 48, true)
	}
	flies := FlySwarm{seed: uint32(m.ID) ^ m.Pet.Born ^ m.Generation}
	for i := uint32(0); i < uint32(m.Pet.Bugs); i++ {
		point := flies.Position(i, ui.Frame*80)
		flyX, flyY := 174+int((point.X-28)*116/264), 45+int((point.Y-58)*90/102)
		bug(c, flyX-16, flyY-16, 2, ui.Frame+i*3)
	}
}

var prologueLines = [3]string{"あるひ いえに かえると", "たまごが ひとつ", "いっしょに げんきに くらそう"}
var statusLabels = [4]string{"おなか", "けんこう", "なつきど", "ごきげん"}
var statusIcons = [4]Illustration{IllMeal, IllStatus, IllHeart, IllPlay}
var clockXs, clockYs, clockWidths = [5]int{16, 136, 224, 68, 180}, [5]int{63, 63, 63, 137, 137}, [5]int{104, 72, 72, 72, 72}
var clockLabels = [5]string{"ねん", "つき", "ひ", "じ", "ふん"}
var settingLabels = [9]string{"なまえ", "ねるじかん", "おと", "しょうとう", "あかるさ", "つうしん", "センサー", "とけい", "すがたをみる"}
var sensorLabels = [3]string{"うごき", "あかるさ", "おと"}
var spritePoses = [5]string{"じどう", "ふだん", "しぐさ", "うれしい", "おやすみ"}
var sleepLabels = [2]string{"ねる", "おきる"}

func (r *renderer) scene(c *SceneCanvas, m *Model, ui *Ui, social *Social, activity *Activity, ms uint32) {
	c.FillRect(0, 0, 320, 240, Paper)
	switch {
	case ui.Page == PagePrologue:
		drawRoomForModel(c, m, roomPcMode(m, social), ui.Frame, nil, -1)
		if ui.prologue != 0 {
			egg(c, 161, 140, ui.Frame)
		}
		if ui.prologue == 2 {
			picture(c, IllHeart, 216, 74, 32, true)
		}
		c.FillRoundRect(10, 172, 300, 35, 5, Paper)
		textInk(c, prologueLines[ui.prologue%3], 22, 182)
		for i := uint32(0); i < 3; i++ {
			c.FillCircle(272+int(i)*13, 14, 3, pick(i == ui.prologue, Blue, Panel))
		}
		left, middle := "", "つぎへ"
		if ui.prologue != 0 {
			left = "まえへ"
		}
		if ui.prologue == 2 {
			middle = "はじめる"
		}
		controls(c, left, middle, "", -1)
	case ui.Page == PageSleepPromise:
		title(c, "いっしょに やくそく")
		picture(c, IllMoon, 64, 45, 52, true)
		picture(c, IllSun, 201, 45, 52, true)
		egg(c, 160, 92, ui.Frame)
		textInk(c, "やくそくの じかんに ねて", 24, 133)
		textInk(c, "いっしょに おきよう", 24, 158)
		textInk(c, "げんきな まいにちに しよう", 24, 183)
		controls(c, "もどる", "つぎへ", "", -1)
	case ui.Page == PageGames:
		playMenu(c.Canvas, m, uint32(ui.Cursor))
	case ui.Page == PageActivity && activity.Catching():
		r.catchGame(c, m, activity, ui.Frame, ms)
	case ui.Page == PageActivity && activity.Game():
		period := skyPeriod((m.Now / Hour) % 24)
		balanceSky(c, period, ui.Frame, false, 0)
		counting := activity.Round == RoundBalanceCountdown
		var angle, control float32
		if !counting {
			angle, control = activity.Balance.angle, activity.Balance.filteredTilt
		}
		balanceArt(c, m, angle, ui.Frame, 0, 0, control, 0)
		var buf string
		if counting {
			buf = r.f().d(clamp(3-int((ms-activity.Started)/1000), 1, 3)).str()
		} else {
			buf = r.f().s("あと ").u(activity.Balance.remaining()).str()
		}
		text(c, buf, (320-textWidth(buf)*2)/2, 15, pick(period == SkyNight, White, Ink), 320, 2)
		controls(c, "やめる", "", "へや", -1)
	case ui.Page == PageActivity && activity.Round == RoundResult && activity.balanceResult:
		period := skyPeriod((m.Now / Hour) % 24)
		passed := ms - activity.Started
		balanceSky(c, period, ui.Frame, activity.BalanceCleared, passed)
		labelColor := pick(period == SkyNight, White, Ink)
		if activity.BalanceCleared {
			colors := [4]uint16{Pink, Gold, Blue, White}
			for i := uint32(0); period != SkyNight && i < 18; i++ {
				x, y := int((i*47+5)%308), 8+int((passed/15+i*31)%190)
				c.FillRect(x, y, 3+int(i%2)*2, 3+int(i%3), colors[i%4])
			}
			balanceArt(c, m, 0, ui.Frame, 2, activity.balanceClearJump(ms), 0, 0)
			label := "クリア!"
			if passed < 400 {
				label = "0"
			}
			text(c, label, (320-textWidth(label)*2)/2, 10, labelColor, 320, 2)
		} else {
			var fall uint32
			if activity.Balance.fallen {
				fall = passed
			}
			balanceArt(c, m, activity.Balance.angle, ui.Frame, 0, 0, activity.Balance.filteredTilt, fall)
			text(c, "ざんねん", 104, 10, labelColor, 320, 2)
			buf := r.f().s("あと ").u(activity.Result).s("びょう").str()
			text(c, buf, (320-textWidth(buf))/2, 50, labelColor, 320, 1)
		}
		controls(c, "もどる", "", "へや", -1)
	case ui.Page == PageActivity && activity.Debugging():
		c.FillRect(0, 0, 320, 212, Paper)
		title(c, "たいじ")
		c.FillCircle(160, 100, 44, White)
		c.FillCircle(160, 100, 42, Panel)
		c.FillCircle(160, 100, 13, rgb(150, 218, 166))
		seconds := float32(ms-activity.Started) / 1000
		for i := uint32(0); i < uint32(m.Pet.Bugs); i++ {
			point := activity.Flies.Position(i, ms)
			bug(c, int(point.X)-16, int(point.Y)-16, 2, ui.Frame+i*3)
		}
		if activity.Counting() {
			text(c, r.f().d(clamp(3-int(seconds), 1, 3)).str(), 152, 85, Ink, 320, 2)
		} else {
			text(c, r.f().s("あと ").d(clamp(10-int(seconds), 0, 10)).str(), 240, 6, White, 320, 1)
		}
		instruction := "まるに　はいったら　ふきとばせ！"
		textInk(c, instruction, (320-textWidth(instruction))/2, 185)
		controls(c, "やめる", "", "へや", -1)
	case ui.Page == PageActivity && activity.Round == RoundResult && !activity.balanceResult:
		title(c, "たいじ")
		var buf string
		switch {
		case activity.Result == 0 && activity.debugTimedOut:
			buf = "じかんぎれ"
		case activity.Result == 0:
			buf = "ミス"
		case activity.Result == 1:
			buf = r.f().u(activity.Result).s("ぴき たいじ！").str()
		default:
			buf = r.f().u(activity.Result).s("ひき たいじ！").str()
		}
		text(c, buf, (320-textWidth(buf)*2)/2, 104, Ink, 320, 2)
		controls(c, "もどる", "", "へや", -1)
	case ui.Page == PageVisitFarewell:
		r.home(c, m, ui, social, activity, ms, nil, -1)
		c.FillRoundRect(16, 64, 288, 64, 6, Panel)
		question := "かえってもらいますか？"
		textInk(c, question, (320-textWidth(question))/2, 87)
		controls(c, "やめる", "はい", "", -1)
	case ui.Page == PageHome || ui.Page == PageVisit || ui.Page == PageIncoming || ui.Page == PageActivity:
		r.home(c, m, ui, social, activity, ms, nil, -1)
		if ui.Page == PageVisit && social.Phase != PhaseVisiting {
			c.FillRoundRect(22, 84, 276, 60, 7, Paper)
			textInk(c, "おへんじを まってるよ", 38, 105)
		}
		if ui.Page == PageIncoming {
			c.FillRoundRect(14, 66, 292, 100, 7, Paper)
			textInk(c, social.Peer.Name.String(), 30, 79)
			textInk(c, "いっしょに あそぶ？", 30, 107)
			controls(c, "またね", "いいよ", "", -1)
		}
		if ui.Page == PageVisit {
			if social.Phase == PhaseVisiting {
				left := "またね"
				if social.Guest {
					left = ""
				}
				controls(c, left, "", "メニュー", -1)
			} else {
				controls(c, "やめる", "", "", -1)
			}
		}
		if ui.Page == PageHome {
			if hasFarewell(m) {
				controls(c, "", "みおくる", "", -1)
			} else {
				controls(c, "", "ようす", "メニュー", -1)
			}
		}
		if ui.Page == PageActivity {
			seconds := float32(ms-activity.Started) / 1000
			if activity.Round == RoundEvolution {
				if seconds < 1.0 && (ms/160)%2 == 0 {
					c.FillRect(72, 38, 180, 177, Paper)
				} else if seconds > 1.2 {
					c.FillRoundRect(14, 5, 292, 26, 5, Paper)
					name := "ベビゴーファー"
					if m.Pet.Stage != StageBaby {
						name = formName(m.Pet.Form)
					}
					textInk(c, name, 20, 10)
				}
			}
			left := "もどる"
			if activity.Game() || activity.Debugging() {
				left = "やめる"
			}
			controls(c, left, "", "へや", -1)
		}
	case ui.Page == PageMenu:
		count := menuCount(m, ui.Menu)
		for j := uint32(0); j < count; j++ {
			item := menuItem(j, ui.Menu)
			x, y := 8+int(j%MenuColumns)*105, 20+int(j/MenuColumns)*91
			c.FillRoundRect(x, y, 96, 82, 6, pick(int(j) == ui.Cursor, Selected, Panel))
			label := menuNameSocial(item, social)
			icon(c, item, x+32, y+10, true, 32)
			text(c, label, x+(96-textWidth(label))/2, y+55, Ink, x+95, 1)
		}
		section := "そのた"
		page := uint32(2)
		if ui.Menu == MenuCare {
			section, page = "おせわ", 1
		}
		var buf string
		if social.Phase == PhaseVisiting {
			buf = section
		} else {
			buf = r.f().s(section).s("  ").u(page).s("/2").str()
		}
		textInk(c, buf, (320-textWidth(buf))/2, 197)
		controls(c, "もどる", "きめる", "", -1)
	case ui.Page == PageSouvenirs:
		r.inventory(c, &m.Souvenirs, uint32(ui.souvenirItem))
	case ui.Page == PageSouvenirSlot:
		preview := &souvenirPreview
		*preview = m.Souvenirs
		kind := uint32(ui.souvenirItem)
		if ui.souvenirRemove {
			kind = NoSouvenir
		}
		preview.place(uint32(ui.souvenirSlot), kind)
		r.home(c, m, ui, social, activity, ms, preview, int(ui.souvenirSlot))
		placement(c, &m.Souvenirs, uint32(ui.souvenirItem), int(ui.souvenirSlot), ui.souvenirRemove)
	case ui.Page == PageAdmin:
		if AdminEnabled(m) {
			r.adminScreen(c, m, &ui.admin)
		} else {
			r.home(c, m, ui, social, activity, ms, nil, -1)
			controls(c, "", "ようす", "メニュー", -1)
		}
	case ui.Page == PageStatus:
		r.home(c, m, ui, social, activity, ms, nil, -1)
		c.FillRect(0, 0, 320, 90, Panel)
		c.FillRect(0, 89, 320, 3, Blue)
		values := [4]int32{m.Pet.Food, m.Pet.Health, m.Pet.Bond, m.Pet.Joy}
		for i := 0; i < 4; i++ {
			x, y := 12+(i%2)*160, 3+(i/2)*43
			textInk(c, statusLabels[i], x, y)
			for j := 0; j < 4; j++ {
				fill := uint32(clamp(int(level(values[i]))-j*2, 0, 2))
				statusIcon(c, statusIcons[i], x+j*32, y+16, fill)
			}
		}
		controls(c, "もどる", "", "", -1)
	case ui.Page == PageCredits:
		page := uint32(ui.Cursor) % CreditsPages
		title(c, creditTitle(page))
		if page == 0 {
			x := (320 - creatorIconSize) / 2
			for i := 0; i+2 < len(creatorIconRuns); i += 3 {
				at, length, color := int(creatorIconRuns[i]), int(creatorIconRuns[i+1]), creatorIconRuns[i+2]
				c.FillRect(x+at%creatorIconSize, 33+at/creatorIconSize, length, 1, color)
			}
			text(c, CreatorName, (320-textWidth(CreatorName)*2)/2, 174, Ink, 320, 2)
		} else {
			for i := uint32(0); i < 8; i++ {
				line := creditLine(page, i)
				textInk(c, line, (320-textWidth(line))/2, 38+int(i)*21)
			}
		}
		controls(c, "もどる", "つぎへ", "へや", -1)
		textInk(c.Canvas, r.f().u(uint32(ui.Cursor)+1).s("/").u(CreditsPages).str(), 245, 5)
	case ui.Page == PageClock:
		title(c, "とけいあわせ")
		textInk(c, "ひづけと じかんを あわせてね", 14, 36)
		values := [5]uint32{ui.Clock.Year, ui.Clock.Month, ui.Clock.Day, ui.Clock.Hour, ui.Clock.Minute}
		for i := 0; i < 5; i++ {
			c.FillRoundRect(clockXs[i], clockYs[i], clockWidths[i], 35, 4, pick(ui.Clock.Field == uint32(i), Selected, Panel))
			width := 4
			if i != 0 {
				width = 2
			}
			buf := r.f().u0(values[i], width).str()
			text(c, buf, clockXs[i]+(clockWidths[i]-textWidth(buf)*2)/2, clockYs[i]+3, Ink, 320, 2)
			textInk(c, clockLabels[i], clockXs[i]+(clockWidths[i]-textWidth(clockLabels[i]))/2, clockYs[i]+39)
		}
		left, right := "やめる", "へや"
		if ui.ClockRequired {
			right = ""
			left = "もどる"
			if m.Settings.Configured != 0 {
				left = ""
			}
		}
		controls(c, left, "きめる", right, -1)
	case ui.Page == PageSettings:
		title(c, "せってい")
		sd := "SD --"
		switch {
		case ui.SDBackupOK:
			sd = "SD OK"
		case ui.SDBackupError:
			sd = "SD !"
		case ui.SDAvailable:
			sd = "SD..."
		}
		text(c, sd, 244, 6, White, 320, 1)
		n := settingsCount(m)
		for i := 0; i < n; i++ {
			compact := n > 8
			spacing, y := 22, 35+i*22
			if compact {
				spacing = 19
				if n > 9 {
					spacing = 18
				}
				y = 30 + i*spacing
			}
			if ui.Cursor == i {
				c.FillRoundRect(8, y-2, 304, spacing-1, 3, Selected)
			}
			if i == SettingsCount {
				textInk(c, "かんり", 18, y)
			} else {
				textInk(c, settingLabels[i], 18, y)
			}
			switch {
			case i == 0:
				text(c, m.Settings.Username.String(), 171, y, Ink, 311, 1)
			case i == 1:
				s := &m.Settings
				textInk(c, r.f().u0(uint32(s.Bed/60), 2).s(":").u0(uint32(s.Bed%60), 2).s("-").
					u0(uint32(s.Wake/60), 2).s(":").u0(uint32(s.Wake%60), 2).str(), 177, y)
			case i == 4:
				textInk(c, r.f().u(uint32(m.Settings.Brightness)).s("%").str(), 240, y)
			case i < 6:
				on := social.Enabled
				if i == 2 {
					on = m.Settings.Sound != 0
				} else if i == 3 {
					on = m.Settings.AutoOff != 0
				}
				label := "OFF"
				if on {
					label = "ON"
				}
				textInk(c, label, 246, y)
			case i == ClockSetting:
				textInk(c, r.f().u0(m.Now/3600%24, 2).s(":").u0(m.Now/60%60, 2).str(), 240, y)
			}
		}
		controlsDefault(c)
	case ui.Page == PageSensors:
		var total uint32
		for _, v := range m.Pet.Traits.Movement {
			total += uint32(v)
		}
		if ui.Field == 0 {
			title(c, "センサー")
			text(c, "めやす 0-100", 220, 6, White, 320, 1)
			values := [3]float32{ui.Sensors.MotionLevel, ui.Sensors.LightLevel, ui.Sensors.SoundLevel}
			for i := 0; i < 3; i++ {
				y := 38 + i*47
				available := ui.Sensors.ambientReady
				if i == 0 {
					available = ui.SensorOK && ui.Sensors.Motion.initialized
				}
				value := Percent(values[i])
				textInk(c, sensorLabels[i], 14, y)
				if available {
					textInk(c, r.f().u(value).str(), 278, y)
				} else {
					textInk(c, "--", 278, y)
				}
				c.FillRoundRect(14, y+21, 292, 13, 3, Panel)
				if available && value != 0 {
					c.FillRoundRect(15, y+22, 6+int(value)*284/100, 11, 3, Blue)
				}
			}
			state := "センサーなし"
			if ui.SensorOK {
				state = "じっとしてる"
				if ui.Sensors.MotionLevel >= 20 {
					state = "うごいてる"
				}
			}
			textInk(c, state, 130, 38)
		} else {
			title(c, "うごきの きろく")
			textInk(c, "ベビーの あいだ", 14, 36)
			for i := uint32(0); i < 3; i++ {
				y := 65 + int(i)*32
				c.FillRoundRect(12, y-3, 296, 27, 4, Panel)
				textInk(c, r.f().u(i+1).s("にちめ").str(), 24, y)
				buf := r.f().u(uint32(m.Pet.Traits.Movement[i])).s("ふん").str()
				textInk(c, buf, 303-textWidth(buf), y)
			}
			c.FillRect(14, 165, 292, 2, Blue)
			textInk(c, "ごうけい", 24, 179)
			buf := r.f().u(total).s("ふん").str()
			textInk(c, buf, 303-textWidth(buf), 179)
		}
		middle := "きろく"
		if ui.Field != 0 {
			middle = "いま"
		}
		controls(c, "もどる", middle, "へや", -1)
	case ui.Page == PageSprites:
		title(c, spritePoses[ui.Field%5])
		row := uint32(ui.Cursor) % PreviewForms
		st := DefaultGopher
		st.PoseOverride = ui.Field - 1
		gopherArt(c, 85, 32, 3, previewStage(row), previewForm(row), 0, ui.Frame, st)
		name := previewName(row)
		textInk(c, name, (320-textWidth(name))/2, 190)
		controls(c, "もどる", "しぐさ", "へや", -1)
		textInk(c.Canvas, r.f().u(row+1).s("/").u(PreviewForms).str(), 245, 5)
	case ui.Page == PageName:
		title(c, "おなまえは？")
		editor := &ui.name
		c.FillRoundRect(10, 44, 300, 32, 4, pick(editor.Replace || editor.Focus == FocusText, Selected, Panel))
		length := editor.Value.Len()
		for i := 0; i < length; i++ {
			textInk(c, unsafe.String(&editor.Value[i], 1), 20+i*13, 49)
		}
		if !editor.Replace {
			c.FillRect(20+int(editor.Position)*13, 70, 10, 2, Blue)
		}
		textInk(c, r.f().u(uint32(length)).s("/16").str(), 260, 49)
		const tabs = 5
		for i := uint32(0); i < tabs; i++ {
			x, width := 10+int(i)*300/tabs, 300/tabs-3
			c.FillRoundRect(x, 90, width, 20, 3, pick(editor.Group == i, Blue, Panel))
			label := nameTab(i)
			text(c, label, x+(width-textWidth(label))/2, 92, pick(editor.Group == i, White, Ink), 320, 1)
			if editor.Focus == FocusTabs && editor.Group == i {
				c.FillRect(x, 111, width, 2, Ink)
			}
		}
		letters := nameLetters(editor.Group)
		for i := 0; i < len(letters); i++ {
			x, y := 7+(i%8)*39, 120+(i/8)*22
			selected := editor.Focus == FocusKeys && editor.Cell == uint32(i)
			c.FillRoundRect(x, y, 33, 20, 3, pick(selected, Blue, Panel))
			text(c, letters[i:i+1], x+12, y+3, pick(selected, White, Ink), 320, 1)
		}
		left := "もどる"
		if m.Settings.Configured != 0 {
			left = "やめる"
		}
		middle := "えらぶ"
		if editor.Focus == FocusTabs && editor.Group == 4 {
			middle = "きめる"
		} else if editor.Focus == FocusKeys {
			middle = "いれる"
		}
		right := ""
		if editor.Value[0] != 0 {
			right = "けす"
		}
		controls(c, left, middle, right, -1)
	case ui.Page == PageSleep:
		title(c, "ねるじかんの やくそく")
		for i := 0; i < 2; i++ {
			y := 65 + i*57
			if ui.Field == i {
				c.FillRoundRect(22, y-8, 276, 40, 6, Selected)
			}
			textInk(c, sleepLabels[i], 40, y)
			value := uint32(ui.bed)
			if i != 0 {
				value = uint32(ui.wake)
			}
			textInk(c, r.f().u0(value/60, 2).s(":").u0(value%60, 2).str(), 196, y)
		}
		textInk(c, "↑↓ じかん  ←→ いどう", 15, 184)
		controls(c, "もどる", "やくそく", "", -1)
	case ui.Page == PageMemories:
		title(c, "おもいで")
		if m.MemoryCount == 0 {
			textInk(c, "まだ きろくは ないよ", 25, 100)
		} else {
			memory := &m.Memories[ui.memory]
			gopherArt(c, 16, 56, 2, memory.Stage, memory.Form, uint32(memory.Color), ui.Frame, DefaultGopher)
			name := "ベビゴーファー"
			if memory.Stage == StageAdult {
				name = formName(memory.Form)
			}
			text(c, name, 131, 55, Ink, 318, 1)
			textInk(c, r.f().u(memory.Generation).s("せだい").str(), 139, 89)
			textInk(c, r.f().u(memory.Lived/Day).s("にち ").u(memory.Lived%Day/Hour).s("じかん").str(), 139, 118)
			textInk(c, causeName(memory.Cause), 139, 149)
		}
		textInk(c, "←→ えらぶ", 12, 190)
		middle := ""
		if m.MemoryCount != 0 {
			middle = "ともだち"
		}
		controls(c, "もどる", middle, "へや", -1)
	case ui.Page == PageFriends || ui.Page == PageMemoryFriends:
		title(c, "ともだち")
		shown := 0
		for offset := 0; offset < int(m.FriendCount) && shown < 5; offset++ {
			index := (ui.Cursor + offset) % int(m.FriendCount)
			count := m.Friends[index].Total
			if ui.Page != PageFriends {
				count = uint32(m.Memories[ui.memory].Visits[index])
			}
			if count == 0 {
				continue
			}
			y := 43 + shown*30
			shown++
			text(c, m.Friends[index].Name.String(), 15, y, Ink, 225, 1)
			textInk(c, r.f().u(count).s("かい").str(), 238, y)
		}
		if shown == 0 {
			textInk(c, "まだ きろくは ないよ", 25, 100)
		}
		textInk(c, "↑↓ えらぶ", 12, 190)
		right := "へや"
		if ui.Page == PageMemoryFriends {
			right = "もどる"
		}
		controls(c, "もどる", "", right, -1)
	case ui.Page == PagePeers:
		title(c, "おでかけ")
		if ui.PeerCount == 0 {
			if ui.Scanning {
				textInk(c, "さがしてる", 34, 96)
			} else {
				textInk(c, "ちかくに いるかな？", 34, 96)
			}
		}
		start := uint32(ui.Cursor) / 5 * 5
		for i := start; i < uint32(ui.PeerCount) && i < start+5; i++ {
			y := 40 + int(i-start)*32
			if ui.Cursor == int(i) {
				c.FillRoundRect(12, y-3, 296, 28, 4, Selected)
			}
			textInk(c, ui.Peers[i].Name.String(), 28, y)
		}
		middle := "さがす"
		if ui.PeerCount != 0 {
			middle = "きめる"
		}
		controls(c, "もどる", middle, "へや", -1)
	case ui.Page == PageTarget:
		title(c, ui.Peers[ui.ChosenPeer].Name.String())
		x := 170
		if ui.goOut {
			x = 20
		}
		c.FillRoundRect(x, 88, 130, 55, 6, Selected)
		textInk(c, "いく", 69, 106)
		textInk(c, "よぶ", 219, 106)
		controlsDefault(c)
	}
	if ui.toast != "" && !Elapsed(ms, ui.toastAt, 2800) {
		c.FillRoundRect(7, 181, 306, 33, 5, Ink)
		text(c, ui.toast, 15, 190, Paper, 313, 1)
	}
	if ui.SaveError {
		c.FillRect(304, 3, 12, 12, Pink)
		textInk(c, "!", 307, 1)
	}
}

// souvenirPreview is the windowsill preview on the placement page (kept off
// the stack).
var souvenirPreview Souvenirs

// Render draws the whole screen for the current state.
// Wrapper canvases live in package variables: a wrapper converted to an
// interface would otherwise be allocated on every frame under TinyGo.
var (
	sceneCanvas  SceneCanvas
	sleepingBody characterCanvas
	roomBody     characterCanvas
	mopClip      floorClip
	poopClip     floorClip
	pcShell      pcCaseCanvas
	windowGlass  windowClip
	weatherGlass windowClip
)

func Render(canvas Canvas, m *Model, ui *Ui, social *Social, activity *Activity, ms uint32) {
	sceneCanvas = SceneCanvas{canvas}
	screen.scene(&sceneCanvas, m, ui, social, activity, ms)
}
