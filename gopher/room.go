package gopher

// Walking in the room (RoomMotion.h), raised hands (RaisedHands.h) and the
// owner's admin tools (Admin.h).

func roomScale(stage Stage) int {
	if stage == StageBaby {
		return 2
	}
	return 3
}

func roomExtent(stage Stage) int {
	f := 20
	if stage == StageAdult {
		f = 19
	}
	return 50 * roomScale(stage) * f / 20
}

type RoomPose struct {
	X, Y, Scale   int
	Walking, Left bool
}

const RoomBedX, RoomBedY, RoomBedWidth, RoomBedHeight = 8, 164, 104, 40

func sleepingPose(stage Stage) RoomPose {
	return RoomPose{-14, 198 - (50*roomScale(stage)+roomExtent(stage))/2, roomScale(stage), false, false}
}

func sleepBreath(frame uint32) int {
	phase := frame % 48
	if phase < 24 {
		return int(phase / 8)
	}
	return int((47 - phase) / 8)
}

func sickPose(stage Stage) RoomPose {
	scale := roomScale(stage)
	return RoomPose{60 - roomExtent(stage)/2, 186 - roomExtent(stage) + 3*scale, scale, false, false}
}

// RoomMotion is visual only: it has its own random state and never counts as
// physical activity.
type RoomMotion struct {
	X, Feet, goalX, goalY                         float32
	randomState, generation, updatedAt, restUntil uint32
	initialized, Walking, left, resting           bool
}

func newRoomMotion() RoomMotion {
	return RoomMotion{X: 160, Feet: 208, goalX: 160, goalY: 208, randomState: 1}
}

func (r *RoomMotion) random() uint32 {
	v := r.randomState
	v ^= v << 13
	v ^= v >> 17
	v ^= v << 5
	if v == 0 {
		v = 1
	}
	r.randomState = v
	return v
}

func (r *RoomMotion) Update(m *Model, ms uint32, paused bool) {
	if !r.initialized || r.generation != m.Generation {
		r.initialized = true
		r.generation = m.Generation
		r.X, r.goalX = 160, 160
		if m.Pet.Stage == StageBaby {
			r.Feet, r.goalY = 203, 203
		} else {
			r.Feet, r.goalY = 208, 208
		}
		r.randomState = uint32(m.ID) ^ uint32(m.ID>>32) ^ m.Generation*0x9e3779b9 ^ m.Pet.Born
		if r.randomState == 0 {
			r.randomState = 1
		}
		r.updatedAt = ms
		r.restUntil = ms + 700
		r.Walking, r.left, r.resting = false, false, false
	}
	dt := fminf(float32(ms-r.updatedAt)/1000, 0.16)
	r.updatedAt = ms
	half := roomExtent(m.Pet.Stage) / 2
	low, high := half+6, 314-half
	r.X = fmaxf(float32(low), fminf(float32(high), r.X))
	r.goalX = fmaxf(float32(low), fminf(float32(high), r.goalX))
	if m.Alive() && m.Sleeping() {
		pose := sleepingPose(m.Pet.Stage)
		r.X = float32(pose.X + half)
		r.goalX = r.X
		r.Feet = float32(pose.Y + roomExtent(m.Pet.Stage))
		r.goalY = r.Feet
		r.Walking = false
		r.resting = true
		return
	}
	if m.Alive() && m.Pet.Bugs != 0 {
		pose := sickPose(m.Pet.Stage)
		r.X = float32(pose.X + half)
		r.goalX = r.X
		r.Feet = float32(pose.Y + roomExtent(m.Pet.Stage))
		r.goalY = r.Feet
		r.Walking, r.left = false, false
		r.resting = true
		return
	}
	if r.resting {
		r.resting = false
		r.restUntil = ms + 900
	}
	if paused || !m.Alive() || m.Pet.Health < 2500 {
		r.Walking = false
		return
	}
	if int32(ms-r.restUntil) < 0 {
		r.Walking = false
		return
	}
	dx, dy := r.goalX-r.X, r.goalY-r.Feet
	distance := sqrtf(dx*dx + dy*dy)
	if distance < 0.25 {
		r.goalX = float32(uint32(low) + r.random()%uint32(high-low+1))
		r.goalY = float32(206 + r.random()%3)
		if fabsf(r.goalX-r.X) < 40 {
			if r.X < 160 {
				r.goalX = float32(high)
			} else {
				r.goalX = float32(low)
			}
		}
		dx, dy = r.goalX-r.X, r.goalY-r.Feet
		distance = sqrtf(dx*dx + dy*dy)
	}
	var speed float32
	switch {
	case m.Pet.Stage == StageBaby:
		speed = 22
	case m.Pet.Form == FormYaruki:
		speed = 25
	case m.Pet.Form == FormUto:
		speed = 11
	case m.Pet.Form == FormMaru:
		speed = 14
	default:
		speed = 18
	}
	step := fminf(distance, speed*dt)
	if distance > 0 {
		r.X += dx / distance * step
		r.Feet += dy / distance * step
	}
	r.Walking = step > 0
	if fabsf(dx) > 0.25 {
		r.left = dx < 0
	}
	if step >= distance {
		r.Walking = false
		r.restUntil = ms + 900 + r.random()%2200
	}
}

func (r *RoomMotion) pose(stage Stage, frame uint32, healthy, allowWalk bool) RoomPose {
	scale := roomScale(stage)
	var base int
	switch {
	case r.initialized:
		base = lroundf(r.Feet)
	case stage == StageBaby:
		base = 203
	default:
		base = 208
	}
	moving := r.Walking && healthy && allowWalk
	bob := 0
	if healthy {
		if moving {
			if (frame/2)%2 != 0 {
				bob = -2
			}
		} else if frame%24 < 12 {
			bob = -2
		}
	}
	return RoomPose{lroundf(r.X) - roomExtent(stage)/2, base - roomExtent(stage) + bob, scale, moving, r.left}
}

// Raised hands: replace the resting palms before drawing the two raised
// palms. Keeping this in sprite coordinates preserves the silhouette at every
// display scale.

type restingPalm struct{ left, right, top, bottom, edgeTop, edgeBottom uint8 }

var restingPalms = [9][2]restingPalm{
	{{12, 18, 39, 43, 14, 16}, {32, 38, 39, 43, 35, 33}},
	{{1, 8, 29, 36, 4, 6}, {41, 48, 29, 36, 44, 43}},
	{{4, 10, 34, 40, 7, 9}, {33, 40, 34, 40, 39, 38}},
	{{10, 16, 31, 36, 12, 13}, {41, 48, 31, 37, 44, 43}},
	{{14, 21, 39, 44, 0, 0}, {29, 36, 39, 44, 49, 49}},
	{{3, 10, 33, 39, 7, 9}, {34, 41, 33, 39, 37, 36}},
	{{5, 11, 34, 40, 9, 11}, {35, 42, 34, 40, 39, 37}},
	{{7, 14, 34, 40, 11, 13}, {35, 42, 34, 40, 39, 37}},
	{{9, 16, 36, 41, 14, 16}, {34, 40, 36, 41, 36, 34}},
}

func raisedHandsPixel(row uint32, x, y int, original uint8) uint8 {
	if row >= 9 {
		return original
	}
	// The affectionate form holds its heart between its resting palms.
	if row == 4 && x >= 14 && x <= 36 && y >= 36 && y <= 45 {
		return 3
	}
	for side := 0; side < 2; side++ {
		p := &restingPalms[row][side]
		if x < int(p.left) || x > int(p.right) || y < int(p.top) || y > int(p.bottom) {
			continue
		}
		edge := int(p.edgeTop) + (int(p.edgeBottom)-int(p.edgeTop))*(y-int(p.top))/(int(p.bottom)-int(p.top))
		inset := x - edge
		if side != 0 {
			inset = edge - x
		}
		switch {
		case inset < 0:
			return 0
		case inset <= 1:
			return 1
		case inset <= 3:
			return 4
		}
		return 3
	}
	return original
}

var raisedPalmPositions = [9][3]uint8{
	{9, 36, 25}, {0, 44, 16}, {2, 36, 20}, {8, 44, 17}, {5, 39, 20},
	{2, 37, 19}, {4, 38, 20}, {6, 38, 20}, {8, 36, 22},
}

var palmPattern = [6]string{"  11  ", " 1661 ", "166661", "166661", " 1661 ", "  11  "}
var palmHeart = [4]string{"pp pp", "ppppp", " ppp ", "  p  "}

func raisedPalms(row uint32, p *gopherPainter) {
	if row >= 9 {
		return
	}
	for side := 0; side < 2; side++ {
		left, top := int(raisedPalmPositions[row][side]), int(raisedPalmPositions[row][2])
		for y := 0; y < 6; y++ {
			for x := 0; x < 6; x++ {
				if c := palmPattern[y][x]; c != ' ' {
					v := uint8(6)
					if c == '1' {
						v = 1
					}
					p.pixel(left+x, top+y, p.palette[v])
				}
			}
		}
	}
	if row == 4 {
		// Keep its heart as a small accessory on the belly, without arm lines.
		for y := 0; y < 4; y++ {
			for x := 0; x < 5; x++ {
				if palmHeart[y][x] == 'p' {
					p.pixel(23+x, 38+y, p.palette[8])
				}
			}
		}
	}
}

// Admin tools for the creator's own device.

func AdminEnabled(m *Model) bool { return m.Settings.Username.String() == "avocadoneko" }

// AdminGrantSouvenirs is an explicit one-time owner setup, never a new-game
// or boot-time reward.
func AdminGrantSouvenirs(m *Model) bool {
	if !AdminEnabled(m) || m.Souvenirs.total() != 0 {
		return false
	}
	m.Souvenirs.Counts[0], m.Souvenirs.Counts[1] = 1, 1
	m.Souvenirs.place(0, 0)
	m.Souvenirs.place(1, 1)
	return true
}

func AdminClearMovement(m *Model) bool {
	if !AdminEnabled(m) {
		return false
	}
	m.Pet.Traits.Movement = [4]uint16{}
	return true
}

type AdminView uint8

const (
	AdminScores AdminView = iota
	AdminRecords
	AdminForecast
)

type ForecastAction uint8

const (
	ForecastPet ForecastAction = iota
	ForecastPlay
	ForecastExcessSnack
	ForecastMovement
	ForecastFirstVisit
	ForecastVisitDay
	ForecastRest
	ForecastHealthyHour
)

const ForecastActions, AdminRecordPages = 8, 3

type AdminState struct {
	View                     AdminView
	Form, Action, RecordPage uint32
}

var forecastLabels = [ForecastActions]string{"なでる (30ぷんごと)", "クリア (30ぷんごと)", "まんぷくおやつ (30ぷんごと)", "うごきを 1ぷん きろく",
	"あたらしい あいてへ おでかけ", "べつのひに おでかけ", "しずかに 1じかん ねる", "げんきに 1じかん すごす"}

func forecastName(action uint32) string { return forecastLabels[action%ForecastActions] }

type ForecastResult struct {
	Scores   EvolutionScores
	Possible bool
}

// forecastPet is the scratch copy forecast works on (kept off the stack).
var forecastPet Pet

// forecast works on a small, isolated snapshot: never a copy of the 20 KB
// Model.
func forecast(model *Model, action, count uint32) ForecastResult {
	forecastPet = model.Pet
	pet := &forecastPet
	friends := uint32(model.FriendCount)
	result := ForecastResult{Possible: true}
	for i := uint32(0); i < count; i++ {
		switch ForecastAction(action % ForecastActions) {
		case ForecastPet:
			pet.Traits.Pets++
			pet.Bond = clamp32(pet.Bond+300, 0, 10000)
		case ForecastPlay:
			if pet.Bugs != 0 {
				result.Possible = false
				break
			}
			pet.Traits.Plays++
			pet.Bond = clamp32(pet.Bond+250, 0, 10000)
		case ForecastExcessSnack:
			if pet.Bugs != 0 || pet.Health <= 400 {
				result.Possible = false
				break
			}
			pet.Traits.ExcessSnacks++
			pet.Health -= 400
		case ForecastMovement:
			var day uint32
			if model.Now >= pet.Born {
				day = (model.Now - pet.Born) / Day
			}
			if day > 3 {
				day = 3
			}
			if pet.Traits.Movement[day] < 65535 {
				pet.Traits.Movement[day]++
			}
		case ForecastFirstVisit:
			if pet.Bugs != 0 {
				result.Possible = false
				break
			}
			index := uint32(0)
			for index < friends && pet.Visits[index] != 0 {
				index++
			}
			if index >= FriendLimit {
				result.Possible = false
				break
			}
			if index == friends {
				friends++
			}
			pet.Visits[index] = 1
			pet.Traits.SocialDays++
			pet.Traits.Outings++
		case ForecastVisitDay:
			if pet.Bugs != 0 {
				result.Possible = false
				break
			}
			index := uint32(0)
			for index < friends && pet.Visits[index] == 0 {
				index++
			}
			if index == friends {
				if friends == 0 {
					friends = 1
				}
				pet.Visits[0] = 1
			}
			pet.Traits.SocialDays++
			pet.Traits.Outings++
		case ForecastRest:
			pet.Traits.Rested += 60
		case ForecastHealthyHour:
			pet.Traits.Awake += 60
			pet.Traits.Healthy += 60
		}
		if !result.Possible {
			break
		}
	}
	result.Scores = evolutionScores(pet, friends)
	return result
}
