// Package state keeps the authoritative picture of the layout: who owns which
// loco, how fast it runs, and how the turnouts lie. Browsers hold no state of
// their own beyond what they render.
package state

import (
	"fmt"
	"sync"
	"time"
)

// OwnerKind says who is currently driving a loco.
type OwnerKind string

const (
	// OwnerNone means the loco is free; any controller may take it and the
	// handheld LED is lit.
	OwnerNone OwnerKind = "none"
	// OwnerController is one of the five app controllers.
	OwnerController OwnerKind = "controller"
	// OwnerHandheld is a universal handheld on the LGB bus.
	OwnerHandheld OwnerKind = "handheld"
)

// Owner is the current claim on a loco.
type Owner struct {
	Kind       OwnerKind `json:"kind"`
	Controller int       `json:"controller,omitempty"`
	Since      time.Time `json:"since"`
}

// Loco is the live state of one locomotive.
type Loco struct {
	Addr      int  `json:"addr"`
	Step      int  `json:"step"`
	Forward   bool `json:"forward"`
	Emergency bool `json:"emergency"`

	// Light and Functions are presumed, never measured: the MZS sends
	// function pulses and never reports a decoder's actual state.
	Light     bool    `json:"light"`
	Functions [8]bool `json:"functions"`

	Owner    Owner     `json:"owner"`
	LastSeen time.Time `json:"lastSeen"`
}

// Moving reports whether the loco is under power.
func (l Loco) Moving() bool { return l.Step > 0 }

// Turnout is the last known position of a solenoid article. Known is false
// until somebody throws it from this application, because a turnout thrown at
// a handheld is invisible on the interface.
type Turnout struct {
	Addr    int       `json:"addr"`
	Branch  bool      `json:"branch"`
	Known   bool      `json:"known"`
	Updated time.Time `json:"updated"`
}

// PowerTripWindow is how soon after a Go a Stop still counts as an overload
// trip rather than an operator's decision.
const PowerTripWindow = 1500 * time.Millisecond

// Power is the central's Go/Stop state. Known stays false until the central
// tells us: there is no telegram to ask it, and connecting must not change it.
type Power struct {
	Known bool      `json:"known"`
	On    bool      `json:"on"`
	Since time.Time `json:"since"`

	// Tripped marks a Stop that followed a Go almost immediately. Measured
	// on 2026-11-03 during a real short circuit: the central went to Go and
	// back to Stop 399 ms later. A deliberate press of the STOP button never
	// looks like that, so this is worth telling the operator about — the
	// telegram itself is identical either way.
	Tripped bool `json:"tripped"`
}

// Device is what the interface reports about itself: the content of its
// 0x15 register and the outcome of the authenticity check. The register was
// once taken for a bus ID the lock depends on; measured on 2026-12-14, it is
// not.
type Device struct {
	Known bool `json:"known"`
	Set   bool `json:"set"`
	ID    int  `json:"id"`

	// Auth is the outcome of the authenticity check: "" before any, then
	// AuthPending until the answer arrives, then AuthOK or AuthWrong.
	Auth      AuthState `json:"auth"`
	Challenge int       `json:"challenge"`
	Expected  int       `json:"expected"`
	Answer    int       `json:"answer"`
}

// AuthState is the progress of the interface's authenticity check.
type AuthState string

const (
	AuthPending AuthState = "pending"
	AuthOK      AuthState = "ok"
	AuthWrong   AuthState = "wrong"
)

// Change is emitted whenever something observable changed.
type Change struct {
	Loco    *Loco    `json:"loco,omitempty"`
	Turnout *Turnout `json:"turnout,omitempty"`
	Power   *Power   `json:"power,omitempty"`
	Device  *Device  `json:"device,omitempty"`

	Selection *Selection `json:"selection,omitempty"`
}

// Layout is the shared state. All access goes through its methods.
type Layout struct {
	mu       sync.RWMutex
	locos    map[int]*Loco
	turnouts map[int]*Turnout

	// HandheldIdleRelease is how long a handheld-owned loco may sit at
	// standstill before the app considers it free again.
	//
	// This is only a fallback. The handheld announces its release itself with
	// 06 <lok> 01, and a measurement on 2026-11-03 put that at 5.03 s after
	// the regulator reached standstill. Expiring at five seconds would race
	// that telegram and let a controller grab a loco the handheld still
	// holds, so the fallback sits well behind it.
	HandheldIdleRelease time.Duration

	// ControllerIdleRelease is how long one of the app's controllers keeps a
	// standing loco before handing it back, mirroring the universal
	// handheld: it lets go about five seconds after the regulator reaches
	// standstill (5.03 s measured on 2026-11-03). Without this an engine
	// parked from the app would stay locked against the handhelds forever.
	//
	// A moving loco is never released, however long the controller has been
	// quiet — that is what keeps a train running through a wifi dropout.
	ControllerIdleRelease time.Duration

	power  Power
	device Device

	// selections maps controller number to what it currently drives.
	selections map[int][]Member

	listeners map[int]chan Change
	nextID    int

	// routes are the paths somebody has set through a track diagram.
	routes []Route
}

// New creates an empty layout state.
func New() *Layout {
	return &Layout{
		locos:                 map[int]*Loco{},
		turnouts:              map[int]*Turnout{},
		HandheldIdleRelease:   8 * time.Second,
		ControllerIdleRelease: 5 * time.Second,
		selections:            map[int][]Member{},
		listeners:             map[int]chan Change{},
	}
}

// Subscribe returns a channel of changes and a function to unsubscribe.
func (l *Layout) Subscribe() (<-chan Change, func()) {
	ch := make(chan Change, 64)
	l.mu.Lock()
	id := l.nextID
	l.nextID++
	l.listeners[id] = ch
	l.mu.Unlock()
	return ch, func() {
		l.mu.Lock()
		if c, ok := l.listeners[id]; ok {
			delete(l.listeners, id)
			close(c)
		}
		l.mu.Unlock()
	}
}

// emit must be called with the lock held.
func (l *Layout) emit(c Change) {
	for _, ch := range l.listeners {
		select {
		case ch <- c:
		default: // a slow client misses a delta and resyncs on its next snapshot
		}
	}
}

func (l *Layout) loco(addr int) *Loco {
	lo, ok := l.locos[addr]
	if !ok {
		lo = &Loco{Addr: addr, Forward: true, Owner: Owner{Kind: OwnerNone}}
		l.locos[addr] = lo
	}
	return lo
}

// Locos returns a copy of every known loco state.
func (l *Layout) Locos() []Loco {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Loco, 0, len(l.locos))
	for _, lo := range l.locos {
		out = append(out, *lo)
	}
	return out
}

// Power returns the central's Go/Stop state.
func (l *Layout) Power() Power {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.power
}

// SetPower records the central's Go/Stop state.
func (l *Layout) SetPower(on bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.power.Known && l.power.On == on {
		return
	}
	tripped := !on && l.power.Known && l.power.On &&
		time.Since(l.power.Since) < PowerTripWindow
	l.power = Power{Known: true, On: on, Since: time.Now(), Tripped: tripped}
	cp := l.power
	l.emit(Change{Power: &cp})

	// The locos' speed steps stay as they are. Stop only cuts the track
	// power; the central keeps every step and the trains carry on with it
	// after Go. Zeroing them here once made a takeover during the stop
	// announce step 0, which overwrote the remembered speed with a halt.
}

// Device returns what the interface last reported about its own bus ID.
func (l *Layout) Device() Device {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.device
}

// SetDevice records an ID report from the interface.
func (l *Layout) SetDevice(id int, set bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.device
	d.Known, d.Set, d.ID = true, set, id
	l.setDevice(d)
}

// ExpectAuth records a challenge that went out, with the answer a genuine
// interface gives to it.
func (l *Layout) ExpectAuth(challenge, expected int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.device
	d.Auth, d.Challenge, d.Expected, d.Answer = AuthPending, challenge, expected, 0
	l.setDevice(d)
}

// AnswerAuth checks an answer against the last challenge. An answer nobody
// asked for is ignored.
func (l *Layout) AnswerAuth(answer int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.device
	if d.Auth == "" {
		return
	}
	d.Answer = answer
	d.Auth = AuthWrong
	if answer == d.Expected {
		d.Auth = AuthOK
	}
	l.setDevice(d)
}

// setDevice stores and announces a changed device record. Callers hold mu.
func (l *Layout) setDevice(d Device) {
	if l.device == d {
		return
	}
	l.device = d
	cp := d
	l.emit(Change{Device: &cp})
}

// Turnouts returns a copy of every known turnout state.
func (l *Layout) Turnouts() []Turnout {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Turnout, 0, len(l.turnouts))
	for _, t := range l.turnouts {
		out = append(out, *t)
	}
	return out
}

// Loco returns a copy of one loco's state.
func (l *Layout) Loco(addr int) Loco {
	l.mu.Lock()
	defer l.mu.Unlock()
	return *l.loco(addr)
}

// ErrOccupied is returned when a loco belongs to somebody else.
type ErrOccupied struct {
	Addr  int
	Owner Owner
}

func (e ErrOccupied) Error() string {
	if e.Owner.Kind == OwnerHandheld {
		return fmt.Sprintf("Lok %d wird gerade von einem Handy gefahren", e.Addr)
	}
	return fmt.Sprintf("Lok %d ist auf Steuerung %d", e.Addr, e.Owner.Controller)
}

// Claim gives a loco to a controller. It fails while somebody else holds it.
func (l *Layout) Claim(controller, addr int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	l.expireOwner(lo)
	switch {
	case lo.Owner.Kind == OwnerNone,
		lo.Owner.Kind == OwnerController && lo.Owner.Controller == controller:
	default:
		return ErrOccupied{Addr: addr, Owner: lo.Owner}
	}
	lo.Owner = Owner{Kind: OwnerController, Controller: controller, Since: time.Now()}
	lo.LastSeen = time.Now()
	l.emit(Change{Loco: copyLoco(lo)})
	return nil
}

// Release drops a controller's claim. Releasing a loco somebody else holds is
// a no-op rather than an error.
func (l *Layout) Release(controller, addr int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	if lo.Owner.Kind != OwnerController || lo.Owner.Controller != controller {
		return false
	}
	lo.Owner = Owner{Kind: OwnerNone, Since: time.Now()}
	l.emit(Change{Loco: copyLoco(lo)})
	return true
}

// ForceFree drops any claim, used when the bus reports a release telegram.
func (l *Layout) ForceFree(addr int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	if lo.Owner.Kind == OwnerNone {
		return
	}
	lo.Owner = Owner{Kind: OwnerNone, Since: time.Now()}
	l.emit(Change{Loco: copyLoco(lo)})
}

// expireOwner must be called with the lock held. A handheld that has left its
// loco at standstill long enough counts as gone.
func (l *Layout) expireOwner(lo *Loco) {
	if lo.Owner.Kind != OwnerHandheld || lo.Moving() {
		return
	}
	if time.Since(lo.LastSeen) > l.HandheldIdleRelease {
		lo.Owner = Owner{Kind: OwnerNone, Since: time.Now()}
	}
}

// SetDrive records a driving command, whoever it came from.
func (l *Layout) SetDrive(addr, step int, forward, emergency bool, owner Owner) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	lo.Step = step
	lo.Forward = forward
	lo.Emergency = emergency
	lo.LastSeen = time.Now()
	if owner.Kind != "" && owner.Kind != OwnerNone {
		if lo.Owner.Kind != owner.Kind || lo.Owner.Controller != owner.Controller {
			owner.Since = time.Now()
			lo.Owner = owner
		}
	}
	l.emit(Change{Loco: copyLoco(lo)})
}

// ToggleFunction flips the presumed state of a function. Index 0 is the
// light, 1..8 are F1..F8.
func (l *Layout) ToggleFunction(addr, fn int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	if fn == 0 {
		lo.Light = !lo.Light
	} else if fn >= 1 && fn <= len(lo.Functions) {
		lo.Functions[fn-1] = !lo.Functions[fn-1]
	}
	lo.LastSeen = time.Now()
	l.emit(Change{Loco: copyLoco(lo)})
}

// ResetFunctions clears the presumed function state, for when the app and the
// decoder have drifted apart.
func (l *Layout) ResetFunctions(addr int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lo := l.loco(addr)
	lo.Light = false
	lo.Functions = [8]bool{}
	l.emit(Change{Loco: copyLoco(lo)})
}

// SetTurnout records a turnout position.
func (l *Layout) SetTurnout(addr int, branch bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.turnouts[addr]
	if !ok {
		t = &Turnout{Addr: addr}
		l.turnouts[addr] = t
	}
	t.Branch = branch
	t.Known = true
	t.Updated = time.Now()
	cp := *t
	l.emit(Change{Turnout: &cp})
}

// Sweep expires stale ownership and returns the locos a controller has let
// go, so the caller can tell the central about them. Handheld claims need no
// telegram from us; they expire only in our own picture of the layout.
func (l *Layout) Sweep() (released []int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, lo := range l.locos {
		before := lo.Owner
		switch lo.Owner.Kind {
		case OwnerHandheld:
			l.expireOwner(lo)
		case OwnerController:
			if !lo.Moving() && time.Since(lo.LastSeen) > l.ControllerIdleRelease {
				lo.Owner = Owner{Kind: OwnerNone, Since: time.Now()}
				released = append(released, lo.Addr)
			}
		}
		if lo.Owner != before {
			l.emit(Change{Loco: copyLoco(lo)})
		}
	}
	return released
}

func copyLoco(lo *Loco) *Loco {
	cp := *lo
	return &cp
}
