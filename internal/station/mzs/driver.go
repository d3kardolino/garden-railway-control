package mzs

import (
	"fmt"
	"math/rand/v2"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Options tunes behaviour that could not be pinned down from the bus traces
// alone and may need adjusting against real hardware.
type Options struct {
	// FunctionsTransparent sends function pulses with address bit 7 set, the
	// way the documented examples do (02 85 11 96 for loco 5). Turning it off
	// sends them on the exclusive address instead.
	FunctionsTransparent bool

	// StopRepeats is how often a stop or emergency stop goes on the wire. A
	// lost stop telegram is the one failure worth paying for three times.
	StopRepeats int
}

// DefaultOptions mirrors the documented, hardware-verified behaviour.
func DefaultOptions() Options {
	return Options{FunctionsTransparent: true, StopRepeats: 3}
}

// Driver speaks MZS I/II through the 55060.
type Driver struct {
	link *bus.Link
	opt  Options
}

// New binds a driver to a bus link.
func New(link *bus.Link, opt Options) *Driver {
	if opt.StopRepeats < 1 {
		opt.StopRepeats = 1
	}
	return &Driver{link: link, opt: opt}
}

var _ station.CommandStation = (*Driver)(nil)

// Capabilities reports the limits of the MZS II.
func (d *Driver) Capabilities() station.Caps {
	return station.Caps{
		ID:                    "lgb-mzs2",
		Name:                  "LGB MZS II (55060)",
		SpeedSteps:            MaxSpeedStep,
		MinLocoAddr:           MinLocoAddr,
		MaxLocoAddr:           MaxLocoAddr,
		MinTurnout:            MinTurnout,
		MaxTurnout:            MaxTurnout,
		FunctionCount:         FunctionsF,
		FunctionsAreToggle:    true,
		SupportsExclusiveLock: true,
		// A turnout thrown at a universal handheld shows up on the interface
		// as the same 03 telegram — measured at the layout on 2026-12-13.
		// The central itself never reports a position.
		ReportsTurnoutFeedback: true,
	}
}

// AfterConnect runs after every connect. It puts the interface through the
// authenticity check with a fresh random challenge and asks for the
// hardware revision. It never sends 0x07: that is Go and
// Stop of the whole layout, and whether the trains run is the user's
// decision.
func (d *Driver) AfterConnect() {
	d.link.Send(bus.Job{Frame: EncodeAuthQuery(randomChallenge()), Prio: bus.PrioQuery})
	d.link.Send(bus.Job{Frame: bus.Frame{Cmd: CmdHardwareQ, Adr: 0x00, Data: 0x00}, Prio: bus.PrioQuery})
}

// randomChallenge picks 1..254. The interface answers 00 and FF as well
// (measured 2026-12-13); the two edge values are simply left out.
func randomChallenge() byte {
	return byte(1 + rand.IntN(254))
}

// Track power telegrams.
const (
	dataGo   byte = 0x81
	dataStop byte = 0x80
)

// SetTrackPower switches the central between Go and Stop.
func (d *Driver) SetTrackPower(on bool) {
	data := dataStop
	prio := bus.PrioEmergency // Stop must overtake everything queued.
	if on {
		data = dataGo
		prio = bus.PrioTurnout
	}
	d.link.Send(bus.Job{
		Frame: bus.Frame{Cmd: CmdPower, Adr: 0x00, Data: data},
		Prio:  prio,
		Key:   "trackPower",
	})
}

// SetSpeed drives a loco. A stop is repeated and jumps the queue, because it
// must not sit behind a backlog of acceleration telegrams.
func (d *Driver) SetSpeed(addr, step int, forward, exclusive bool) {
	f := EncodeDrive(addr, step, forward, exclusive)
	if step <= 0 {
		d.link.Send(bus.Job{Frame: f, Prio: bus.PrioEmergency, Repeats: d.opt.StopRepeats})
		return
	}
	d.link.Send(bus.Job{
		Frame: f,
		Prio:  bus.PrioDrive,
		Key:   fmt.Sprintf("drive:%d", addr),
	})
}

// Announce claims a standing loco with a single telegram.
//
// SetSpeed would do the same thing, but it repeats a stop three times for
// safety — sensible for an actual stop, pointless noise for a claim, and
// multiplied by every engine of a double header.
func (d *Driver) Announce(addr int, forward, exclusive bool) {
	d.link.Send(bus.Job{
		Frame: EncodeDrive(addr, 0, forward, exclusive),
		Prio:  bus.PrioDrive,
		Key:   fmt.Sprintf("drive:%d", addr),
	})
}

// EmergencyStop stops the loco dead.
func (d *Driver) EmergencyStop(addr int, forward, exclusive bool) {
	d.link.Send(bus.Job{
		Frame:   EncodeEmergencyStop(addr, forward, exclusive),
		Prio:    bus.PrioEmergency,
		Repeats: d.opt.StopRepeats,
	})
}

// ToggleFunction sends one function pulse. Pulses are never coalesced: two
// presses must reach the decoder as two telegrams.
func (d *Driver) ToggleFunction(addr int, f station.Function) {
	d.link.Send(bus.Job{
		Frame: EncodeFunction(addr, f, !d.opt.FunctionsTransparent),
		Prio:  bus.PrioFunction,
	})
}

// SetTurnout throws a turnout.
func (d *Driver) SetTurnout(addr int, branch bool) {
	d.link.Send(bus.Job{
		Frame: EncodeTurnout(addr, branch),
		Prio:  bus.PrioTurnout,
		Key:   fmt.Sprintf("turnout:%d", addr),
	})
}

// ReleaseLoco gives up this interface's claim on a loco.
//
// It frees our own hold, not somebody else's: tried at the layout on
// 2026-11-03, a release sent while a handheld held the loco changed
// nothing at all.
func (d *Driver) ReleaseLoco(addr int) {
	d.link.Send(bus.Job{Frame: EncodeRelease(addr), Prio: bus.PrioDrive})
}

// SetDeviceID writes the interface's 0x15 register. Nothing is
// acknowledged; the new value shows up in the report after the next connect.
// It has no bearing on the lock (measured 2026-12-14).
func (d *Driver) SetDeviceID(id int) {
	d.link.Send(bus.Job{Frame: EncodeDeviceID(id), Prio: bus.PrioQuery, Key: "deviceId"})
}

// SendRaw is the escape hatch used by the bus debug page.
func (d *Driver) SendRaw(f bus.Frame) {
	d.link.Send(bus.Job{Frame: f, Prio: bus.PrioQuery})
}
