// Package app wires the bus, the driver and the layout state together and
// owns their lifecycle, including reconfiguration at runtime.
package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/bus/sim"
	"github.com/d3kardolino/garden-railway-control/internal/config"
	"github.com/d3kardolino/garden-railway-control/internal/media"
	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

// SettingsKeyConnection is where the connection configuration lives in the
// settings table. Exported so that a restored backup can be read back with
// the same key instead of a second copy of the string.
const SettingsKeyConnection = store.SettingsKeyConnection

const settingsKeyConnection = SettingsKeyConnection

// Manager owns the live connection to the command station.
type Manager struct {
	store  *store.Store
	Media  *media.Store
	Layout *state.Layout
	Log    *LogRing

	// Publish is called with messages meant for every connected browser.
	Publish func(msg any)

	mu     sync.RWMutex
	cfg    config.Connection
	link   *bus.Link
	drv    station.CommandStation
	cancel context.CancelFunc
	wg     sync.WaitGroup

	rootCtx context.Context

	// Uncouplers waiting to fall back to rest, by decoder address.
	resetMu sync.Mutex
	resets  map[int]*time.Timer
	// resetUnit is one second of an uncoupler's delay; tests shorten it.
	resetUnit time.Duration
}

// New loads the persisted configuration and prepares the manager. Nothing is
// connected until Start runs.
func New(st *store.Store, pictures *media.Store, layout *state.Layout) (*Manager, error) {
	cfg := config.Default()
	if st != nil {
		if _, err := st.GetJSON(settingsKeyConnection, &cfg); err != nil {
			return nil, err
		}
	}
	cfg.Normalize()
	return &Manager{
		store:   st,
		Media:   pictures,
		Layout:  layout,
		Log:     NewLogRing(2000),
		cfg:     cfg,
		Publish: func(any) {},

		resets:    map[int]*time.Timer{},
		resetUnit: time.Second,
	}, nil
}

// Store gives access to the persisted roster.
func (m *Manager) Store() *store.Store { return m.store }

// Config returns the current connection settings.
func (m *Manager) Config() config.Connection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

// Driver returns the active command station, or nil while disconnected.
func (m *Manager) Driver() station.CommandStation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.drv
}

// Capabilities reports what the configured station can do, even before a
// connection exists, so the UI can lay itself out immediately.
func (m *Manager) Capabilities() station.Caps {
	if d := m.Driver(); d != nil {
		return d.Capabilities()
	}
	return (&mzs.Driver{}).Capabilities()
}

// Status is the live connection state.
func (m *Manager) Status() bus.Status {
	m.mu.RLock()
	l := m.link
	cfg := m.cfg
	m.mu.RUnlock()
	if l == nil {
		return bus.Status{Port: portLabel(cfg), Baud: cfg.Baud, Simulated: cfg.Simulated}
	}
	return l.Status()
}

// Start brings the connection up and keeps the ownership sweeper running.
func (m *Manager) Start(ctx context.Context) {
	m.mu.Lock()
	m.rootCtx = ctx
	m.mu.Unlock()

	go m.sweepLoop(ctx)
	go m.stateLoop(ctx)
	m.restart()
}

// Apply validates, persists and activates a new connection configuration.
func (m *Manager) Apply(cfg config.Connection) error {
	cfg.Normalize()
	if !cfg.Simulated {
		if _, err := cfg.Port.Resolve(); err != nil {
			return err
		}
	}
	if m.store != nil {
		if err := m.store.SetJSON(settingsKeyConnection, cfg); err != nil {
			return err
		}
	}
	m.mu.Lock()
	m.cfg = cfg
	m.mu.Unlock()
	// The cabs need the lock mode: no double header while it is exclusive.
	m.Publish(map[string]any{"type": "connection", "connection": cfg})
	m.restart()
	return nil
}

// Stop tears the connection down.
func (m *Manager) Stop() {
	m.mu.Lock()
	cancel := m.cancel
	m.cancel = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	m.wg.Wait()
	m.mu.Lock()
	m.link = nil
	m.drv = nil
	m.mu.Unlock()
	m.publishStatus(m.Status())
}

func portLabel(cfg config.Connection) string {
	if cfg.Simulated {
		return "Simulator"
	}
	if cfg.Port.Name == "" {
		return "(kein Port gewählt)"
	}
	return cfg.Port.Name
}

// restart rebuilds the link and driver from the current configuration.
func (m *Manager) restart() {
	m.Stop()

	m.mu.RLock()
	cfg := m.cfg
	root := m.rootCtx
	m.mu.RUnlock()
	if root == nil {
		return
	}

	opener := func() (bus.Transport, error) {
		if cfg.Simulated {
			return sim.New(sim.Options{
				HandyLocos:    cfg.SimHandyLocos,
				HandyInterval: 12 * time.Second,
			}), nil
		}
		name, err := cfg.Port.Resolve()
		if err != nil {
			return nil, err
		}
		return bus.OpenSerial(name, cfg.Baud)
	}

	link := bus.NewLink(bus.LinkOptions{
		Open:      opener,
		PortLabel: portLabel(cfg),
		Baud:      cfg.Baud,
		Simulated: cfg.Simulated,
		MinGap:    time.Duration(cfg.MinGapMs) * time.Millisecond,
		OnFrame:   m.onFrame,
		OnStatus:  m.publishStatus,
	})

	drv := mzs.New(link, mzs.Options{
		FunctionsTransparent: cfg.FunctionsTransparent,
		StopRepeats:          cfg.StopRepeats,
	})
	link.SetOnConnect(drv.AfterConnect)

	ctx, cancel := context.WithCancel(root)
	m.mu.Lock()
	m.link = link
	m.drv = drv
	m.cancel = cancel
	m.mu.Unlock()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		link.Run(ctx)
	}()
}

func (m *Manager) sweepLoop(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			released := m.Layout.Sweep()
			if drv := m.Driver(); drv != nil {
				for _, addr := range released {
					drv.ReleaseLoco(addr)
				}
			}
		}
	}
}

// onFrame is the single point where bus traffic enters the application.
// stateLoop forwards every layout change to the connected browsers.
func (m *Manager) stateLoop(ctx context.Context) {
	changes, unsubscribe := m.Layout.Subscribe()
	defer unsubscribe()
	for {
		select {
		case <-ctx.Done():
			return
		case c, ok := <-changes:
			if !ok {
				return
			}
			switch {
			case c.Loco != nil:
				m.Publish(map[string]any{"type": "loco", "loco": c.Loco})
			case c.Turnout != nil:
				m.Publish(map[string]any{"type": "turnout", "turnout": c.Turnout})
			case c.Power != nil:
				m.Publish(map[string]any{"type": "power", "power": c.Power})
			case c.Device != nil:
				m.Publish(map[string]any{"type": "device", "device": c.Device})
			case c.Selection != nil:
				m.Publish(map[string]any{"type": "selection", "selection": c.Selection})
			}
		}
	}
}

func (m *Manager) onFrame(dir bus.Direction, f bus.Frame) {
	ev := mzs.Decode(dir, f)
	entry := m.Log.Append(LogEntry{
		Time:         time.Now(),
		Dir:          dir,
		Hex:          f.Hex(),
		Kind:         ev.Kind,
		Text:         ev.Text,
		FromHandheld: ev.FromHandheld,
		LocoAddr:     ev.LocoAddr,
	})
	m.Publish(map[string]any{"type": "bus", "entry": entry})

	if dir != bus.DirRX {
		// Our own telegrams already updated the state when they were issued,
		// except track power: that one we only ever learn from the wire.
		switch ev.Kind {
		case station.EventTrackPower:
			m.Layout.SetPower(ev.PowerOn)
		case station.EventAuthQuery:
			// Pairing needs the challenge, and only the outbound side has it.
			m.Layout.ExpectAuth(ev.Challenge, ev.Expected)
		}
		return
	}
	m.applyInbound(ev)
}

func (m *Manager) applyInbound(ev station.Event) {
	switch ev.Kind {
	case station.EventDrive:
		owner := state.Owner{}
		if ev.FromHandheld {
			owner = state.Owner{Kind: state.OwnerHandheld}
		}
		m.Layout.SetDrive(ev.LocoAddr, ev.Step, ev.Forward, ev.Emergency, owner)
	case station.EventRelease:
		m.Layout.ForceFree(ev.LocoAddr)
		m.returnToCab(ev.LocoAddr)
	case station.EventOccupied:
		if ev.FromHandheld {
			m.Layout.SetDrive(ev.LocoAddr, m.Layout.Loco(ev.LocoAddr).Step, ev.Forward, false,
				state.Owner{Kind: state.OwnerHandheld})
		}
	case station.EventTurnout:
		m.Layout.SetTurnout(ev.TurnoutAddr, ev.Branch)
		m.turnoutSet(ev.TurnoutAddr, ev.Branch)
	case station.EventTrackPower:
		m.Layout.SetPower(ev.PowerOn)
	case station.EventDeviceID:
		m.Layout.SetDevice(ev.DeviceID, ev.DeviceIDSet)
	case station.EventAuthAnswer:
		m.Layout.AnswerAuth(ev.Answer)
	}
}

// returnToCab gives a loco a handheld has let go back to the cab that still
// has it selected. Only our own picture of the layout changes; the next
// command from that cab goes out as usual. Without it, the loco would be up
// for grabs by any other cab in the moment after the handheld's release.
func (m *Manager) returnToCab(addr int) {
	for _, sel := range m.Layout.Selections() {
		for _, mem := range sel.Members {
			if mem.Addr == addr {
				_ = m.Layout.Claim(sel.Controller, addr)
				return
			}
		}
	}
}

func (m *Manager) publishStatus(s bus.Status) {
	m.Publish(map[string]any{"type": "status", "status": s})
}

// Exclusive reports whether locos should be locked against the handhelds.
func (m *Manager) Exclusive() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg.ExclusiveByDefault
}

// ErrNotConnected is returned by command helpers while the bus is down.
var ErrNotConnected = fmt.Errorf("keine Verbindung zur Zentrale")
