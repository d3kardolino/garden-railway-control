package app

import (
	"fmt"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
)

// Command is an intent from a controller. Browsers never address the bus
// directly; they say what they want and the server decides what goes on the
// wire.
type Command struct {
	Type    string `json:"type"`
	Addr    int    `json:"addr"`
	Step    int    `json:"step"`
	Forward bool   `json:"forward"`
	Branch  bool   `json:"branch"`
	Fn      int    `json:"fn"`
	Hex     string `json:"hex"`
	On      bool   `json:"on"`
	ID      int    `json:"id"`

	// Members is the controller's selection for "select": one loco, or
	// several running as a double header.
	Members []state.Member `json:"members"`

	// A route to set: which diagram it belongs to, the cells it lights up,
	// what to throw now and what to put back when it is released. The
	// browser works all of that out from the diagram; here it is only
	// played out, one telegram at a time.
	PlanID  int64             `json:"planId"`
	Cells   []state.Cell      `json:"cells"`
	Steps   []state.RouteStep `json:"steps"`
	Release []state.RouteStep `json:"release"`
	RouteID int64             `json:"routeId"`
}

// Execute runs one command on behalf of a controller (1..5; 0 means an
// anonymous client such as the debug page).
func (m *Manager) Execute(controller int, c Command) error {
	drv := m.Driver()
	if drv == nil {
		return ErrNotConnected
	}
	exclusive := m.Exclusive()

	switch c.Type {
	case "select":
		return m.selectLocos(controller, drv, exclusive, c.Members)

	case "drive":
		return m.driveSelection(controller, drv, exclusive, c.Step, c.Forward)

	case "claim":
		if err := m.Layout.Claim(controller, c.Addr); err != nil {
			return err
		}
		// Taking a loco means telling the central about it: the first
		// exclusive telegram is what switches the handheld LEDs off.
		lo := m.Layout.Loco(c.Addr)
		drv.SetSpeed(c.Addr, lo.Step, lo.Forward, exclusive)
		return nil

	case "release":
		m.releaseLoco(controller, drv, exclusive, c.Addr)
		if sel := m.Layout.Selection(controller); len(sel) > 0 {
			kept := sel[:0]
			for _, mem := range sel {
				if mem.Addr != c.Addr {
					kept = append(kept, mem)
				}
			}
			m.Layout.SetSelection(controller, kept)
		}
		return nil

	case "speed":
		if err := m.requireOwnership(controller, c.Addr); err != nil {
			return err
		}
		caps := drv.Capabilities()
		if c.Step < 0 || c.Step > caps.SpeedSteps {
			return fmt.Errorf("Fahrstufe %d außerhalb von 0..%d", c.Step, caps.SpeedSteps)
		}

		// A direction change always goes through a stop, the way the
		// regulator on a universal handheld has to pass through zero. This
		// is a choice for prototype behaviour, not a hardware constraint:
		// reversing a running loco was tried deliberately on 2026-11-03
		// (speed 4 forward straight to speed 4 reverse) and the central did
		// not mind.
		if cur := m.Layout.Loco(c.Addr); cur.Moving() && cur.Forward != c.Forward {
			m.Layout.SetDrive(c.Addr, 0, c.Forward, false,
				state.Owner{Kind: state.OwnerController, Controller: controller})
			drv.SetSpeed(c.Addr, 0, c.Forward, exclusive)
			return nil
		}

		m.Layout.SetDrive(c.Addr, c.Step, c.Forward, false,
			state.Owner{Kind: state.OwnerController, Controller: controller})
		drv.SetSpeed(c.Addr, c.Step, c.Forward, exclusive)
		return nil

	case "estop":
		if c.Addr == 0 && len(m.Layout.Selection(controller)) > 0 {
			for _, mem := range m.Layout.Selection(controller) {
				lo := m.Layout.Loco(mem.Addr)
				m.Layout.SetDrive(mem.Addr, 0, lo.Forward, true, state.Owner{})
				drv.EmergencyStop(mem.Addr, lo.Forward, exclusive)
			}
			return nil
		}
		lo := m.Layout.Loco(c.Addr)
		m.Layout.SetDrive(c.Addr, 0, lo.Forward, true, state.Owner{})
		drv.EmergencyStop(c.Addr, lo.Forward, exclusive)
		return nil

	case "estopAll":
		// Everything that is or might be moving, regardless of who owns it.
		for _, lo := range m.Layout.Locos() {
			if !lo.Moving() && lo.Owner.Kind == state.OwnerNone {
				continue
			}
			m.Layout.SetDrive(lo.Addr, 0, lo.Forward, true, state.Owner{})
			drv.EmergencyStop(lo.Addr, lo.Forward, exclusive)
		}
		return nil

	case "fn":
		caps := drv.Capabilities()
		if c.Fn < 0 || c.Fn > caps.FunctionCount {
			return fmt.Errorf("Funktion %d gibt es nicht", c.Fn)
		}
		// Without an explicit address the function goes to everything the
		// controller holds: in a double header both engines want their
		// lights on.
		targets := []int{c.Addr}
		if c.Addr == 0 {
			if sel := m.Layout.Selection(controller); len(sel) > 0 {
				targets = targets[:0]
				for _, mem := range sel {
					targets = append(targets, mem.Addr)
				}
			}
		}
		for _, addr := range targets {
			if err := m.requireOwnership(controller, addr); err != nil {
				return err
			}
			m.Layout.ToggleFunction(addr, c.Fn)
			drv.ToggleFunction(addr, station.Function(c.Fn))
		}
		return nil

	case "resetFn":
		m.Layout.ResetFunctions(c.Addr)
		return nil

	case "turnout":
		caps := drv.Capabilities()
		if c.Addr < caps.MinTurnout || c.Addr > caps.MaxTurnout {
			return fmt.Errorf("Weichenadresse %d außerhalb von %d..%d", c.Addr, caps.MinTurnout, caps.MaxTurnout)
		}
		m.Layout.SetTurnout(c.Addr, c.Branch)
		drv.SetTurnout(c.Addr, c.Branch)
		m.turnoutSet(c.Addr, c.Branch)
		return nil

	case "route":
		if len(c.Steps) == 0 && len(c.Cells) == 0 {
			return fmt.Errorf("die Fahrstraße ist leer")
		}
		caps := drv.Capabilities()
		for _, st := range c.Steps {
			if st.Addr < caps.MinTurnout || st.Addr > caps.MaxTurnout {
				return fmt.Errorf("Adresse %d außerhalb von %d..%d",
					st.Addr, caps.MinTurnout, caps.MaxTurnout)
			}
		}
		route := state.Route{
			ID:      state.NextRouteID(),
			PlanID:  c.PlanID,
			Cells:   c.Cells,
			Release: c.Release,
			Set:     time.Now(),
		}
		// Was dieselben Gleise belegt, weicht — und gibt vorher seine
		// Signale zurück auf Halt, sonst bliebe eins auf Fahrt stehen.
		replaced := m.Layout.AddRoute(route)
		steps := []state.RouteStep{}
		for _, old := range replaced {
			steps = append(steps, old.Release...)
		}
		steps = append(steps, c.Steps...)
		m.playRoute(steps)
		m.Publish(map[string]any{"type": "routes", "routes": m.Layout.Routes()})
		return nil

	case "routeClear":
		cleared, ok := m.Layout.RemoveRoute(c.RouteID)
		if !ok {
			return nil
		}
		m.playRoute(cleared.Release)
		m.Publish(map[string]any{"type": "routes", "routes": m.Layout.Routes()})
		return nil

	case "raw":
		f, err := bus.ParseHex(c.Hex)
		if err != nil {
			return err
		}
		drv.SendRaw(f)
		return nil

	case "power":
		// Go and Stop are the user's call. The state we record is the one the
		// central confirms on the bus, not the one we asked for.
		drv.SetTrackPower(c.On)
		return nil

	case "deviceId":
		if c.ID < 1 || c.ID > mzs.MaxDeviceID {
			return fmt.Errorf("Wert %d für den Speicher 0x15 liegt außerhalb von 1..%d", c.ID, mzs.MaxDeviceID)
		}
		drv.SetDeviceID(c.ID)
		return nil

	case "clearLog":
		m.Log.Clear()
		m.Publish(map[string]any{"type": "logCleared"})
		return nil
	}
	return fmt.Errorf("unbekannter Befehl %q", c.Type)
}

// requireOwnership claims the loco on the fly if it is free, so that picking
// a loco and pushing the regulator is one gesture rather than two.
func (m *Manager) requireOwnership(controller, addr int) error {
	lo := m.Layout.Loco(addr)
	if lo.Owner.Kind == state.OwnerController && lo.Owner.Controller == controller {
		return nil
	}
	return m.Layout.Claim(controller, addr)
}

// playRoute throws one solenoid after another, with a pause in between.
// Firing them all at once would brown out the supply, and the universal
// handheld works through a route the same way: "Diese werden einzeln
// abgearbeitet, so dass es etwas dauern kann."
//
// It runs in the background so that the cab that set the route is not left
// waiting for the last point to move.
func (m *Manager) playRoute(steps []state.RouteStep) {
	if len(steps) == 0 {
		return
	}
	gap := time.Duration(m.Config().RouteGapMs) * time.Millisecond
	if gap <= 0 {
		gap = 400 * time.Millisecond
	}
	go func() {
		for i, st := range steps {
			if i > 0 {
				time.Sleep(gap)
			}
			drv := m.Driver()
			if drv == nil {
				return
			}
			m.Layout.SetTurnout(st.Addr, st.Branch)
			drv.SetTurnout(st.Addr, st.Branch)
		}
	}()
}
