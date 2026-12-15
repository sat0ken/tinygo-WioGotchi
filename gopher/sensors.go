package gopher

// Motion and ambient sensing (Sensors.h).

const (
	MovingSamplesPerMinute         = 25
	MotionThreshold        float32 = 0.10
	ActivityMinuteMillis           = 60000
	MotionGapMillis                = 1500
)

// Motion counts accelerometer movement per minute and continuous activity
// for evolution.
type Motion struct {
	X, Y, Z, Delta                   float32
	initialized, LastMinuteMoving    bool
	MovingSamples, LastMinuteSamples uint16
	activitySince, lastShake         uint32
	ActivityMillis, creditedMinutes  uint32
	pendingMinutes                   uint16
	trackingActivity                 bool
}

func (m *Motion) ResetActivity() {
	m.trackingActivity = false
	m.ActivityMillis = 0
	m.creditedMinutes = 0
}

func (m *Motion) TakeActivityMinutes() uint32 {
	minutes := uint32(m.pendingMinutes)
	m.pendingMinutes = 0
	return minutes
}

func (m *Motion) Sample(a, b, c float32, eligible bool, now uint32, activityEligible bool) {
	if !isfinite(a) || !isfinite(b) || !isfinite(c) {
		return
	}
	if m.initialized {
		m.Delta = fabsf(a-m.X) + fabsf(b-m.Y) + fabsf(c-m.Z)
	} else {
		m.Delta = 0
	}
	if eligible && m.Delta > MotionThreshold && m.MovingSamples < 65535 {
		m.MovingSamples++
	}
	if !eligible || !activityEligible || (m.trackingActivity && now-m.lastShake > MotionGapMillis) {
		m.ResetActivity()
	}
	if eligible && activityEligible && m.Delta > MotionThreshold {
		if !m.trackingActivity {
			m.trackingActivity = true
			m.activitySince = now
		}
		m.lastShake = now
	}
	if m.trackingActivity {
		m.ActivityMillis = now - m.activitySince
		minutes := m.ActivityMillis / ActivityMinuteMillis
		pending := uint32(m.pendingMinutes) + minutes - m.creditedMinutes
		if pending > 65535 {
			pending = 65535
		}
		m.pendingMinutes = uint16(pending)
		m.creditedMinutes = minutes
	}
	// Keep tracking the baseline during games, without counting their motion.
	m.X, m.Y, m.Z = a, b, c
	m.initialized = true
}

// Minute closes the current minute and reports whether it was a moving one.
func (m *Motion) Minute() bool {
	m.LastMinuteSamples = m.MovingSamples
	m.MovingSamples = 0
	m.LastMinuteMoving = m.LastMinuteSamples >= MovingSamplesPerMinute
	return m.LastMinuteMoving
}

type Sensors struct {
	Motion                              Motion
	LightRaw, SoundRaw                  uint16
	MotionLevel, LightLevel, SoundLevel float32
	ambientReady                        bool
}

// Percent converts a level to the 0–100 integer the screens show.
func Percent(value float32) uint32 { return uint32(fmaxf(0, fminf(100, value))) }

func (s *Sensors) SampleMotion(x, y, z float32, eligible bool, now uint32, activityEligible bool) {
	if !isfinite(x) || !isfinite(y) || !isfinite(z) {
		return
	}
	s.Motion.Sample(x, y, z, eligible, now, activityEligible)
	var signal float32
	if s.Motion.Delta > MotionThreshold {
		signal = fminf(100, s.Motion.Delta*200)
	}
	s.MotionLevel = fmaxf(signal, s.MotionLevel*0.84)
	if s.MotionLevel < 1 {
		s.MotionLevel = 0
	}
}

// SampleAmbient takes the 12-bit light reading and the microphone's
// peak-to-peak amplitude.
func (s *Sensors) SampleAmbient(light, sound uint32) {
	if light > 4095 {
		light = 4095
	}
	if sound > 4095 {
		sound = 4095
	}
	s.LightRaw = uint16(light)
	s.SoundRaw = uint16(sound)
	nextLight := float32(s.LightRaw) * 100 / 4095
	if s.ambientReady {
		s.LightLevel = s.LightLevel + (nextLight-s.LightLevel)*0.25
	} else {
		s.LightLevel = nextLight
	}
	s.SoundLevel = fmaxf(fminf(100, float32(s.SoundRaw)*100/1024), s.SoundLevel*0.70)
	s.ambientReady = true
}
