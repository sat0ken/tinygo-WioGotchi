package gopher

// Visiting rules (Social.h). The radio itself is not ported yet: TinyGo has
// no Bluetooth support for the Wio Terminal's RTL8720DN, so the firmware uses
// a radio that is never available and the visit menu says so. The rules and
// the wire format stay here, tested, for a later BLE port.

// RadioSupported gates the おでかけ menu and its setting. While false, both
// show RadioUnsupported and leave Social.Enabled off, so every visit path
// stays idle. The comparison harness sets it to drive the original rules.
var RadioSupported = false

const RadioUnsupported = "まだ つかえないよ"

// Radio is the transport used by the game loop (Bluetooth.h's interface).
type Radio interface {
	SetEnabled(enabled bool, m *Model)
	Advertise(m *Model)
	Scan(peers *[8]Profile, self uint64) uint8
	Connect(index uint32) bool
	Send(msg *Message) bool
	Receive(msg *Message) bool
	Lost() bool
	Disconnect()
}

// NullRadio never finds, reaches or hears anyone.
type NullRadio struct{}

func (NullRadio) SetEnabled(bool, *Model)        {}
func (NullRadio) Advertise(*Model)               {}
func (NullRadio) Scan(*[8]Profile, uint64) uint8 { return 0 }
func (NullRadio) Connect(uint32) bool            { return false }
func (NullRadio) Send(*Message) bool             { return false }
func (NullRadio) Receive(*Message) bool          { return false }
func (NullRadio) Lost() bool                     { return false }
func (NullRadio) Disconnect()                    {}

type Profile struct {
	ID    uint64
	Name  Name
	Stage Stage
	Form  Form
	Color uint8
}

type MessageKind uint8

const (
	MessageInvite MessageKind = iota + 1
	MessageAccept
	MessageReject
	MessageReady
	MessageBeat
	MessageLeave
)

type Message struct {
	Kind                MessageKind
	Session, Generation uint32
	Host                uint64
	Profile             Profile
}

func newMessage() Message { return Message{Kind: MessageBeat, Profile: Profile{Stage: StageBaby}} }

type VisitPhase uint8

const (
	PhaseIdle VisitPhase = iota
	PhaseOutgoing
	PhaseIncoming
	PhaseConnecting
	PhaseVisiting
)

type Social struct {
	Enabled, Recorded, Guest                         bool
	Phase                                            VisitPhase
	Session, started, heard, invited, peerGeneration uint32
	Peer                                             Profile
}

func profileOf(model *Model) Profile {
	return Profile{ID: model.ID, Name: model.Settings.Username, Stage: model.Pet.Stage, Form: model.Pet.Form, Color: model.Pet.Color}
}

func (s *Social) Packet(model *Model, kind MessageKind) Message {
	m := Message{Kind: kind, Session: s.Session, Generation: model.Generation, Profile: profileOf(model)}
	if s.Guest {
		m.Host = s.Peer.ID
	} else {
		m.Host = model.ID
	}
	return m
}

func (s *Social) invite(model *Model, other *Profile, goOut bool, nonce uint32) bool {
	if !s.Enabled || s.Phase != PhaseIdle || !model.CanSocialize() || other.ID == 0 || other.ID == model.ID || !validName(&other.Name) {
		return false
	}
	s.Peer = *other
	s.Guest = goOut
	s.Session = nonce
	if s.Session == 0 {
		s.Session = 1
	}
	s.Recorded = false
	s.Phase = PhaseOutgoing
	s.invited = model.Now
	s.heard = model.Now
	return true
}

func (s *Social) Receive(model *Model, m *Message) bool {
	if !s.Enabled || !validName(&m.Profile.Name) || m.Profile.ID == model.ID || m.Profile.ID == 0 || m.Kind < 1 || m.Kind > 6 ||
		(m.Profile.Stage != StageBaby && m.Profile.Stage != StageAdult) || m.Profile.Form > 7 || m.Profile.Color > 5 || m.Session == 0 {
		return false
	}
	if m.Kind == MessageInvite {
		if s.Phase != PhaseIdle || !model.CanSocialize() || (m.Host != model.ID && m.Host != m.Profile.ID) {
			return false
		}
		s.Peer = m.Profile
		s.Session = m.Session
		s.Guest = m.Host != model.ID
		s.Recorded = false
		s.invited = model.Now
		s.heard = model.Now
		s.peerGeneration = m.Generation
		s.Phase = PhaseIncoming
		return true
	}
	if s.Phase == PhaseIdle || s.Session != m.Session || s.Peer.ID != m.Profile.ID {
		return false
	}
	s.heard = model.Now
	s.Peer = m.Profile
	if s.peerGeneration != 0 && s.peerGeneration != m.Generation {
		s.End(model)
		return true
	}
	s.peerGeneration = m.Generation
	if m.Kind == MessageLeave || m.Kind == MessageReject {
		s.Tick(model)
		s.End(model)
		return true
	}
	if m.Kind == MessageAccept && s.Phase == PhaseOutgoing {
		s.Phase = PhaseVisiting
		s.started = model.Now
		return true
	}
	if (m.Kind == MessageReady || m.Kind == MessageBeat) && s.Phase == PhaseConnecting {
		s.Phase = PhaseVisiting
		s.started = model.Now
		return true
	}
	return m.Kind == MessageBeat || m.Kind == MessageReady
}

func (s *Social) accept(model *Model) bool {
	if s.Phase != PhaseIncoming || !model.CanSocialize() {
		return false
	}
	s.Phase = PhaseConnecting
	s.heard = model.Now
	return true
}

func (s *Social) Tick(model *Model) {
	if s.Phase == PhaseIdle {
		return
	}
	if s.Phase == PhaseVisiting && !s.Recorded && model.Now-s.started >= 30 && model.Now-s.heard <= 5 {
		s.Recorded = model.recordVisit(s.Peer.ID, &s.Peer.Name, s.Guest)
	}
	if !s.Enabled || !model.CanSocialize() || model.Now-s.heard > 6 ||
		((s.Phase == PhaseOutgoing || s.Phase == PhaseIncoming || s.Phase == PhaseConnecting) && model.Now-s.invited >= 30) ||
		(s.Phase == PhaseVisiting && model.Now-s.started >= 180) {
		s.End(model)
	}
}

func (s *Social) End(model *Model) {
	if s.Phase == PhaseVisiting && !s.Recorded && model.Now-s.started >= 30 && model.Now-s.heard <= 5 {
		s.Recorded = model.recordVisit(s.Peer.ID, &s.Peer.Name, s.Guest)
	}
	if s.Phase == PhaseVisiting && s.Recorded && model.Alive() {
		model.Pet.Joy = clamp32(model.Pet.Joy+1500, 0, 10000)
	}
	s.Phase = PhaseIdle
	s.Session = 0
	s.Recorded = false
	s.peerGeneration = 0
}

// WireSize is the length of an encoded Message. The explicit byte encoding
// keeps padding, native enum layout and pointers off the air.
const WireSize = 45

func Encode(m *Message, b *[WireSize]byte) {
	*b = [WireSize]byte{}
	b[0], b[1], b[2] = 0x47, 2, byte(m.Kind)
	for i := 0; i < 4; i++ {
		b[3+i] = byte(m.Session >> (i * 8))
		b[7+i] = byte(m.Generation >> (i * 8))
	}
	for i := 0; i < 8; i++ {
		b[11+i] = byte(m.Host >> (i * 8))
		b[19+i] = byte(m.Profile.ID >> (i * 8))
	}
	copy(b[27:43], m.Profile.Name[:16])
	// Color needs three bits, so pack form and color separately in the name
	// terminator's guaranteed zero byte. Names are at most sixteen characters.
	b[43] = m.Profile.Color
	b[44] = byte(m.Profile.Stage) | byte(m.Profile.Form)<<3
}

func Decode(b []byte, m *Message) bool {
	if len(b) != WireSize || b[0] != 0x47 || b[1] != 2 || b[2] < 1 || b[2] > 6 {
		return false
	}
	*m = newMessage()
	m.Kind = MessageKind(b[2])
	for i := 0; i < 4; i++ {
		m.Session |= uint32(b[3+i]) << (i * 8)
		m.Generation |= uint32(b[7+i]) << (i * 8)
	}
	for i := 0; i < 8; i++ {
		m.Host |= uint64(b[11+i]) << (i * 8)
		m.Profile.ID |= uint64(b[19+i]) << (i * 8)
	}
	copy(m.Profile.Name[:16], b[27:43])
	m.Profile.Name[16] = 0
	m.Profile.Stage = Stage(b[44] & 7)
	m.Profile.Form = Form((b[44] >> 3) & 7)
	m.Profile.Color = b[43]
	return m.Session != 0 && m.Profile.ID != 0 && validName(&m.Profile.Name) &&
		(m.Profile.Stage == StageBaby || m.Profile.Stage == StageAdult) && m.Profile.Color < 6
}
