// Package station defines the command-station abstraction. Everything above
// it — state, API, UI — talks only to this interface, so a second protocol
// (DCC-EX, Z21, XpressNet …) is a new driver and nothing else.
package station

import "github.com/d3kardolino/garden-railway-control/internal/bus"

// Function identifies a loco function. Light is separate from F1..Fn because
// the MZS encodes it differently.
type Function int

const (
	FuncLight Function = 0
)

// F returns the Function for F1..Fn.
func F(n int) Function { return Function(n) }

// Caps describes what a connected command station can do. The UI reads this
// instead of hard-coding MZS limits.
type Caps struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	SpeedSteps    int    `json:"speedSteps"`
	MinLocoAddr   int    `json:"minLocoAddr"`
	MaxLocoAddr   int    `json:"maxLocoAddr"`
	MinTurnout    int    `json:"minTurnoutAddr"`
	MaxTurnout    int    `json:"maxTurnoutAddr"`
	FunctionCount int    `json:"functionCount"` // F1..Fn, light not counted

	// FunctionsAreToggle means a function command is a pulse that flips the
	// decoder's state, so the real state can never be read back and the app
	// can only presume it.
	FunctionsAreToggle bool `json:"functionsAreToggle"`

	// SupportsExclusiveLock means the station can lock a loco against the
	// handhelds (MZS: address bit 7).
	SupportsExclusiveLock bool `json:"supportsExclusiveLock"`

	// ReportsTurnoutFeedback says whether turnouts thrown elsewhere, at a
	// handheld for instance, are reported to the PC. On the MZS they are.
	ReportsTurnoutFeedback bool `json:"reportsTurnoutFeedback"`
}

// EventKind classifies a decoded inbound telegram.
type EventKind string

const (
	EventDrive    EventKind = "drive"
	EventFunction EventKind = "function"
	EventTurnout  EventKind = "turnout"
	EventRelease  EventKind = "release"
	EventOccupied EventKind = "occupied"
	// EventTrackPower reports the Go/Stop state of the central.
	EventTrackPower EventKind = "trackPower"
	// EventDeviceID reports the interface's 0x15 register.
	EventDeviceID EventKind = "deviceId"
	// EventAuthQuery and EventAuthAnswer are the two halves of the
	// interface's authenticity check.
	EventAuthQuery  EventKind = "authQuery"
	EventAuthAnswer EventKind = "authAnswer"
	EventInfo       EventKind = "info"
	EventUnknown    EventKind = "unknown"
)

// Event is a telegram translated into domain terms.
type Event struct {
	Kind  EventKind `json:"kind"`
	Frame bus.Frame `json:"-"`

	LocoAddr  int  `json:"locoAddr,omitempty"`
	Step      int  `json:"step,omitempty"`
	Forward   bool `json:"forward,omitempty"`
	Emergency bool `json:"emergency,omitempty"`

	// Transparent mirrors address bit 7: the loco stays available to the
	// handhelds. A telegram without it either came from a handheld or locks
	// the loco for us.
	Transparent bool `json:"transparent,omitempty"`

	// FromHandheld is true for inbound traffic that a universal handheld put
	// on the bus rather than this application.
	FromHandheld bool `json:"fromHandheld,omitempty"`

	Function    Function `json:"function,omitempty"`
	HasFunction bool     `json:"hasFunction,omitempty"`

	TurnoutAddr int  `json:"turnoutAddr,omitempty"`
	Branch      bool `json:"branch,omitempty"`

	// PowerOn carries the central's Go/Stop state on an EventTrackPower.
	PowerOn bool `json:"powerOn,omitempty"`

	// DeviceID carries the 0x15 register on an EventDeviceID, and
	// DeviceIDSet says whether it holds anything other than FF FF.
	DeviceID    int  `json:"deviceId,omitempty"`
	DeviceIDSet bool `json:"deviceIdSet,omitempty"`

	// Challenge and Expected describe an EventAuthQuery: the value sent and
	// the answer a genuine interface gives. Answer is the value received on
	// an EventAuthAnswer.
	Challenge int `json:"challenge,omitempty"`
	Expected  int `json:"expected,omitempty"`
	Answer    int `json:"answer,omitempty"`

	Text string `json:"text"`
}

// CommandStation is the driver contract. Implementations queue their
// telegrams on the bus link; none of these calls block on the wire.
type CommandStation interface {
	Capabilities() Caps

	// AfterConnect is run after every (re)connect.
	AfterConnect()

	// SetSpeed drives a loco. step is 0..Caps.SpeedSteps, 0 meaning a regular
	// stop with the loco's own deceleration. exclusive locks the loco against
	// the handhelds.
	SetSpeed(addr, step int, forward, exclusive bool)

	// EmergencyStop stops a loco dead, without deceleration.
	EmergencyStop(addr int, forward, exclusive bool)

	// ToggleFunction sends one function pulse.
	ToggleFunction(addr int, f Function)

	// SetTurnout throws a turnout: branch false means straight.
	SetTurnout(addr int, branch bool)

	// Announce tells the central that this loco now belongs to us, without
	// changing how it is running. In exclusive mode this is what switches
	// the handheld LEDs off.
	Announce(addr int, forward, exclusive bool)

	// ReleaseLoco hands a loco back to the handhelds.
	ReleaseLoco(addr int)

	// SetTrackPower switches the central between Go and Stop. This is a
	// deliberate user action, never something a connect does on its own.
	SetTrackPower(on bool)

	// SetDeviceID writes the interface's 0x15 register. Despite the name it
	// is not needed for the lock; see docs/mzs2-protokoll.md.
	SetDeviceID(id int)

	// SendRaw puts an arbitrary telegram on the bus, for the debug page.
	SendRaw(f bus.Frame)

	// Decode turns a telegram into an Event, for state and for the bus log.
	Decode(dir bus.Direction, f bus.Frame) Event
}
