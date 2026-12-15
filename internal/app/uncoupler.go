package app

import (
	"log"
	"time"
)

// turnoutSet hears about every solenoid that changed, whether a cab, a
// route or a handheld switched it. If the address belongs to an uncoupler
// that falls back by itself, its timer starts on "uncouple" (again, if it
// was running) and stops on "rest".
//
// The timer lives here on the server rather than in a browser, so the ramp
// goes down even when nobody has the interlocking open.
func (m *Manager) turnoutSet(addr int, branch bool) {
	if m.store == nil {
		return
	}
	tile, ok, err := m.store.Uncoupler(addr)
	if err != nil {
		log.Printf("Entkuppler %d: %v", addr, err)
	}

	m.resetMu.Lock()
	defer m.resetMu.Unlock()
	if old := m.resets[addr]; old != nil {
		old.Stop()
		delete(m.resets, addr)
	}
	if !ok || branch == tile.Invert {
		return // no self-resetting uncoupler, or already at rest
	}

	rest := tile.Invert
	var timer *time.Timer
	timer = time.AfterFunc(time.Duration(tile.ResetAfter())*m.resetUnit, func() {
		m.resetMu.Lock()
		current := m.resets[addr] == timer
		if current {
			delete(m.resets, addr)
		}
		m.resetMu.Unlock()
		if !current {
			return // replaced or cancelled after it had already fired
		}
		drv := m.Driver()
		if drv == nil {
			return
		}
		m.Layout.SetTurnout(addr, rest)
		drv.SetTurnout(addr, rest)
	})
	m.resets[addr] = timer
}
