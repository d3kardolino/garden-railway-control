package app

import (
	"fmt"

	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// selectLocos puts a new set of locos into a controller's hand. Everything it
// held before and no longer wants is stopped and handed back, so that a
// handheld can pick it up — and so that it is not left running unattended.
func (m *Manager) selectLocos(controller int, drv station.CommandStation, exclusive bool, members []state.Member) error {
	caps := drv.Capabilities()
	seen := map[int]bool{}
	addrs := make([]int, 0, len(members))
	for _, mem := range members {
		if mem.Addr < caps.MinLocoAddr || mem.Addr > caps.MaxLocoAddr {
			return fmt.Errorf("Lokadresse %d liegt außerhalb von %d..%d",
				mem.Addr, caps.MinLocoAddr, caps.MaxLocoAddr)
		}
		if seen[mem.Addr] {
			return fmt.Errorf("Lok %d ist doppelt in der Traktion", mem.Addr)
		}
		seen[mem.Addr] = true
		addrs = append(addrs, mem.Addr)
	}

	previous := m.Layout.Selection(controller)
	held := map[int]bool{}
	for _, prev := range previous {
		held[prev.Addr] = true
	}

	// Whether this selection extends a train the controller already holds,
	// or takes locos over on their own.
	extending := false
	for _, mem := range members {
		if held[mem.Addr] {
			extending = true
			break
		}
	}
	trainMoving, err := m.checkCoupling(exclusive, held, members)
	if err != nil {
		return err
	}

	// Dialling in a loco always works, even one somebody else holds — that
	// is how the universal handheld behaves: the address goes into the
	// display and only the red lamp stays dark. Whatever is free is taken,
	// the rest stays selected but unowned until it comes back.
	for _, addr := range addrs {
		_ = m.Layout.Claim(controller, addr)
	}

	for _, prev := range previous {
		if seen[prev.Addr] {
			continue
		}
		m.releaseLoco(controller, drv, exclusive, prev.Addr)
	}

	// The direction of travel the train already has, so that an engine
	// joining it faces the same way.
	forward := true
	if len(previous) > 0 {
		lead := m.Layout.Loco(previous[0].Addr)
		forward = lead.Forward != previous[0].Invert
	}

	m.Layout.SetSelection(controller, members)

	// Telling the central about each loco is what switches the handheld LEDs
	// off in exclusive mode, so the claim becomes visible at once. Only for
	// the locos we actually got: announcing one that belongs to somebody
	// else would either be discarded by the central or, worse, snatch it
	// from another controller of this same app.
	for _, mem := range members {
		if !m.owns(controller, mem.Addr) {
			continue
		}
		lo := m.Layout.Loco(mem.Addr)
		var step int
		var locoForward bool
		switch {
		case held[mem.Addr]:
			// Already in this controller's hand: nothing changes for it.
			step, locoForward = lo.Step, lo.Forward
		case extending && !trainMoving:
			// Joining a standing train: still at a standstill, now facing
			// the train's way.
			step, locoForward = 0, forward != mem.Invert
		default:
			// Joining a running train, which checkCoupling only allows at
			// the train's own step and direction, or taken over on its own
			// from another cab or a handheld that let go: either way it
			// carries on exactly as it was. Announcing it at step 0 would
			// stop it.
			step, locoForward = lo.Step, lo.Forward
		}
		m.Layout.SetDrive(mem.Addr, step, locoForward, false,
			state.Owner{Kind: state.OwnerController, Controller: controller})
		if step == 0 {
			drv.Announce(mem.Addr, locoForward, exclusive)
		} else {
			drv.SetSpeed(mem.Addr, step, locoForward, exclusive)
		}
	}
	return nil
}

// owns reports whether this controller currently holds the loco.
func (m *Manager) owns(controller, addr int) bool {
	o := m.Layout.Loco(addr).Owner
	return o.Kind == state.OwnerController && o.Controller == controller
}

// releaseLoco hands a loco back, running or not.
//
// Deliberately without stopping it first: deselecting is how a train is
// passed to a handheld mid-journey, and a forced stop would defeat that.
// The cost is real and inherent to the MZS — the moment the loco is free,
// the next handheld to hold it applies its own regulator position, which
// may well point the other way. Only the operator can judge that, so the
// cab says it rather than deciding for them.
func (m *Manager) releaseLoco(controller int, drv station.CommandStation, exclusive bool, addr int) {
	m.Layout.Release(controller, addr)
	drv.ReleaseLoco(addr)
}

// driveSelection applies one regulator position to everything the controller
// holds. forward is the direction of travel of the train; a member marked as
// inverted is sent the opposite direction, because it is coupled the other
// way round.
func (m *Manager) driveSelection(controller int, drv station.CommandStation, exclusive bool, step int, forward bool) error {
	members := m.Layout.Selection(controller)
	if len(members) == 0 {
		return fmt.Errorf("Steuerung %d hat keine Lok gewählt", controller)
	}
	caps := drv.Capabilities()
	if step < 0 || step > caps.SpeedSteps {
		return fmt.Errorf("Fahrstufe %d außerhalb von 0..%d", step, caps.SpeedSteps)
	}

	// A standing loco is handed back after a few seconds, so the selection
	// may well have gone cold while the cab still shows it. Picking the
	// regulator back up takes it again — unless somebody else holds it, and
	// then the refusal is what the dark lamp in the cab already says.
	addrs := make([]int, 0, len(members))
	for _, mem := range members {
		addrs = append(addrs, mem.Addr)
	}
	if err := m.Layout.ClaimAll(controller, addrs); err != nil {
		return err
	}

	// The direction change is decided for the train as a whole, not per
	// engine: half a double header stopping while the other half reverses
	// would be worse than either.
	lead := m.Layout.Loco(members[0].Addr)
	leadDirection := lead.Forward != members[0].Invert
	moving := false
	for _, mem := range members {
		if m.Layout.Loco(mem.Addr).Moving() {
			moving = true
			break
		}
	}
	if moving && leadDirection != forward {
		step = 0
	}

	for _, mem := range members {
		locoForward := forward != mem.Invert
		m.Layout.SetDrive(mem.Addr, step, locoForward, false,
			state.Owner{Kind: state.OwnerController, Controller: controller})
		if step == 0 {
			drv.Announce(mem.Addr, locoForward, exclusive)
		} else {
			drv.SetSpeed(mem.Addr, step, locoForward, exclusive)
		}
	}
	return nil
}

// checkCoupling decides whether the engines new to this selection may join
// the train, and reports whether the train is running.
//
// An engine joins only in the train's own state. Coupled to a running train
// at another speed, it would be dragged along or leap to the regulator's
// step; a running engine coupled to a standing train would have to be
// stopped. So a running train takes only engines at its own speed step and
// direction — a handheld's double header that has been let go, say — and a
// standing train only standing engines, which then turn to face its way.
// The cab greys out every loco that would fail here; the server says why.
//
// Who holds the engine does not matter here: one somebody else drives can
// still be dialled in, as on the handheld, and only driving waits for it.
func (m *Manager) checkCoupling(exclusive bool, held map[int]bool, members []state.Member) (bool, error) {
	if len(members) == 0 {
		return false, nil
	}
	if len(members) > 1 && exclusive {
		return false, fmt.Errorf("Doppeltraktion nur im Co-Pilot-Modus: " +
			"die Zentrale lässt das Interface nur eine Lok sperren")
	}

	// The train: the first engine this controller already holds, or, for a
	// selection made in one go, the first one named.
	lead := members[0]
	for _, mem := range members {
		if held[mem.Addr] {
			lead = mem
			break
		}
	}
	leadLoco := m.Layout.Loco(lead.Addr)
	trainStep := leadLoco.Step
	trainForward := leadLoco.Forward != lead.Invert
	running := leadLoco.Moving()

	for _, mem := range members {
		if mem.Addr == lead.Addr || held[mem.Addr] {
			continue
		}
		lo := m.Layout.Loco(mem.Addr)
		switch {
		case running && (lo.Step != trainStep || (lo.Forward != mem.Invert) != trainForward):
			return false, fmt.Errorf("Lok %d fährt nicht wie der Zug (Stufe %d %s) — "+
				"in Fahrt lässt sich nur eine Lok mit gleicher Fahrstufe und Richtung hinzufügen",
				mem.Addr, trainStep, describeDirection(trainForward))
		case !running && lo.Moving():
			return false, fmt.Errorf("Lok %d fährt — zu einem stehenden Zug lässt sich nur eine stehende Lok hinzufügen",
				mem.Addr)
		}
	}
	return running, nil
}

func describeDirection(forward bool) string {
	if forward {
		return "vorwärts"
	}
	return "rückwärts"
}
