package gopher

// The owner's admin screens (AdminArt.h).

func (r *renderer) adminChance(c Pixel, basisPoints uint32, x, y int, color uint16) {
	text(c, r.f().u(basisPoints/100).s(".").u0(basisPoints%100, 2).s("%").str(), x, y, color, 320, 1)
}

func (r *renderer) adminScores(c *SceneCanvas, model *Model, state *AdminState) {
	scores := evolutionScores(&model.Pet, uint32(model.FriendCount))
	if model.Pet.Stage == StageAdult {
		title(c, "かんり しんかずみの しさん")
	} else {
		title(c, "かんり いまのきろくで しんか")
	}
	textInk(c, "すがた", 8, 33)
	textInk(c, "てん", 199, 33)
	textInk(c, "かくりつ", 248, 33)
	for form := uint32(0); form < 8; form++ {
		y := 55 + int(form)*18
		if form == state.Form {
			c.FillRoundRect(3, y-1, 314, 18, 3, Selected)
		}
		color := rgb(104, 123, 145)
		if form == state.Form || form == 7 || scores.Weights[form] != 0 {
			color = Ink
		}
		text(c, formName(Form(form)), 8, y, color, 171, 1)
		var value string
		if form == 7 {
			value = "--"
		} else {
			value = r.f().u(scores.Points[form]).str()
		}
		text(c, value, 244-textWidth(value), y, color, 251, 1)
		r.adminChance(c, uint32(scores.Chance(form)), 250, y, color)
	}
	controls(c, "もどる", "きろく", "もしも", -1)
}

func (r *renderer) adminRecords(c *SceneCanvas, model *Model, state *AdminState) {
	p := &model.Pet
	t := &p.Traits
	scores := evolutionScores(p, uint32(model.FriendCount))
	title(c, "そだちの きろく")
	text(c, r.f().u(state.RecordPage+1).s("/3").str(), 280, 6, White, 320, 1)
	row := func(line int, label string) { text(c, label, 10, 35+line*21, Ink, 317, 1) }
	switch state.RecordPage {
	case 0:
		stage := "そのほか"
		if p.Stage == StageBaby {
			stage = "ベビー"
		} else if p.Stage == StageAdult {
			stage = "おとな"
		}
		row(0, r.f().u(model.Generation).s("せだい  ").s(stage).str())
		age := model.Age()
		row(1, r.f().s("そだてた ").u(age/Day).s("にち ").u(age%Day/Hour).s("じかん").str())
		if p.Stage == StageBaby {
			duration := ActiveTimings().Baby
			var left uint32
			if age < duration {
				left = duration - age
			}
			row(2, r.f().s("しんかまで ").u(left/Hour).s("じかん ").u(left%Hour/Minute).s("ぷん").str())
		} else {
			row(2, "しんかは ベビーの あと")
		}
		row(3, r.f().s("おなか     ").d(int(p.Food)).s(" / 10000").str())
		row(4, r.f().s("ごきげん   ").d(int(p.Joy)).s(" / 10000").str())
		row(5, r.f().s("けんこう   ").d(int(p.Health)).s(" / 10000").str())
		row(6, r.f().s("なつきど   ").d(int(p.Bond)).s(" / 10000").str())
		row(7, r.f().s("バグ ").u(uint32(p.Bugs)).s("ひき  うんち ").u(uint32(p.Poop)).s("こ").str())
	case 1:
		row(0, r.f().s("おきていた ").u(t.Awake).s("ぷん").str())
		var healthy, cheerful uint32
		if t.Awake != 0 {
			healthy = uint32(uint64(t.Healthy) * 100 / uint64(t.Awake))
			cheerful = uint32(uint64(t.Cheerful) * 100 / uint64(t.Awake))
		}
		row(1, r.f().s("げんき ").u(t.Healthy).s("ぷん (").u(healthy).s("%)").str())
		row(2, r.f().s("ごきげんよし ").u(t.Cheerful).s("ぷん (").u(cheerful).s("%)").str())
		row(3, r.f().s("ふちょう ").u(t.Neglected).s("ぷん").str())
		row(4, r.f().s("バグのじかん ").u(t.Buggy).s("ぷん").str())
		row(5, r.f().s("しずかな ねむり ").u(t.Rested).s("ぷん").str())
		row(6, r.f().s("はっしょうの きろく ").u(uint32(p.Risk)).s("/240").str())
		var cooldown uint32
		if model.Now < p.NextDebug {
			cooldown = (p.NextDebug - model.Now + 59) / 60
		}
		row(7, r.f().s("たいじまで ").u(cooldown).s("ぷん").str())
	default:
		row(0, r.f().s("なでる ").u(uint32(t.Pets)).s("  クリア ").u(uint32(t.Plays)).str())
		row(1, r.f().s("まんぷく おやつ ").u(uint32(t.ExcessSnacks)).s("かい").str())
		row(2, r.f().s("あそんだ あいて ").u(scores.People).s("にん").str())
		row(3, r.f().s("こうりゅう ").u(uint32(t.SocialDays)).s("  おでかけ ").u(uint32(t.Outings)).str())
		row(4, r.f().s("うごき ").u(scores.Movement).s("ぷん ").u(scores.ActiveDays).s("にち").str())
		row(5, r.f().s("1にちめ ").u(uint32(t.Movement[0])).s("  2にちめ ").u(uint32(t.Movement[1])).str())
		row(6, r.f().s("3にちめ ").u(uint32(t.Movement[2])).s("  4にちめ ").u(uint32(t.Movement[3])).str())
		row(7, "ゆうこうな かいすうを きろく")
	}
	controls(c, "もどる", "つぎ", "もしも", -1)
}

var forecastCounts = [5]uint32{1, 5, 10, 30, 100}

func (r *renderer) adminForecast(c *SceneCanvas, model *Model, state *AdminState) {
	title(c, "もしも きろくを ふやすと")
	current := evolutionScores(&model.Pet, uint32(model.FriendCount))
	text(c, formName(Form(state.Form)), 8, 35, Ink, 242, 1)
	r.adminChance(c, uint32(current.Chance(state.Form)), 250, 35, Ink)
	textInk(c, forecastName(state.Action), 8, 57)
	textInk(c, "ほかの きろくは そのまま", 8, 78)
	for i := 0; i < 5; i++ {
		count := forecastCounts[i]
		projected := forecast(model, state.Action, count)
		y := 100 + i*18
		unit := "かい"
		if state.Action == uint32(ForecastMovement) {
			unit = "ぷん"
		} else if state.Action >= uint32(ForecastRest) {
			unit = "じかん"
		}
		textInk(c, r.f().s("+").u(count).s(unit).str(), 12, y)
		if !projected.Possible {
			textInk(c, "できない", 183, y)
			textInk(c, "--", 275, y)
			continue
		}
		var value string
		if state.Form == 7 {
			value = "--"
		} else {
			value = r.f().u(projected.Scores.Points[state.Form]).s("てん").str()
		}
		text(c, value, 244-textWidth(value), y, Ink, 251, 1)
		r.adminChance(c, uint32(projected.Scores.Chance(state.Form)), 250, y, Ink)
	}
	textInk(c, "↑↓ すがた  ←→ おせわ", 8, 194)
	controls(c, "もどる", "おせわ", "きろく", -1)
}

func (r *renderer) adminScreen(c *SceneCanvas, model *Model, state *AdminState) {
	switch state.View {
	case AdminScores:
		r.adminScores(c, model, state)
	case AdminRecords:
		r.adminRecords(c, model, state)
	default:
		r.adminForecast(c, model, state)
	}
}
