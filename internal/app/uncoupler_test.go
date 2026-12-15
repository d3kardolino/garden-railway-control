package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

// startWithUncoupler runs a manager whose diagram has an uncoupler on
// decoder 7 that falls back after 3 "seconds" of 20 ms each.
func startWithUncoupler(t *testing.T, invert bool) *Manager {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	p, err := st.CreateTrackPlan("Test", 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	p.Tiles = []store.Tile{{X: 1, Y: 1, Kind: store.TileUncoupler, Address: 7,
		Invert: invert, AutoReset: true, ResetSeconds: 3}}
	if err := st.SaveTrackPlan(p); err != nil {
		t.Fatal(err)
	}

	m, err := New(st, nil, state.New())
	if err != nil {
		t.Fatal(err)
	}
	m.resetUnit = 20 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); m.Stop() })
	m.Start(ctx)
	waitUntil(t, "Verbindung zum Simulator", func() bool { return m.Status().Connected })
	return m
}

func countTx(m *Manager, hex string) int {
	n := 0
	for _, e := range m.Log.Tail(0) {
		if e.Dir == "tx" && e.Hex == hex {
			n++
		}
	}
	return n
}

func TestUncouplerFallsBackByItself(t *testing.T) {
	m := startWithUncoupler(t, false)
	if err := m.Execute(1, Command{Type: "turnout", Addr: 7, Branch: true}); err != nil {
		t.Fatal(err)
	}
	rest := mzs.EncodeTurnout(7, false).Hex()
	time.Sleep(30 * time.Millisecond)
	if countTx(m, rest) != 0 {
		t.Fatal("Entkuppler ging sofort zurück statt nach 3 Sekunden")
	}
	waitUntil(t, "Entkuppler zurück in Ruhe", func() bool { return countTx(m, rest) == 1 })
	for _, tu := range m.Layout.Turnouts() {
		if tu.Addr == 7 && tu.Branch {
			t.Fatal("Stellwerk zeigt den Entkuppler noch auf Entkuppeln")
		}
	}
}

func TestUncouplerSetToRestByHandCancelsTheTimer(t *testing.T) {
	m := startWithUncoupler(t, false)
	if err := m.Execute(1, Command{Type: "turnout", Addr: 7, Branch: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "turnout", Addr: 7, Branch: false}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if n := countTx(m, mzs.EncodeTurnout(7, false).Hex()); n != 1 {
		t.Fatalf("Ruhestellung %d mal gesendet, erwartet nur das eine Mal von Hand", n)
	}
}

func TestUncouplerSetAgainRestartsTheTimer(t *testing.T) {
	m := startWithUncoupler(t, false)
	rest := mzs.EncodeTurnout(7, false).Hex()
	if err := m.Execute(1, Command{Type: "turnout", Addr: 7, Branch: true}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	if err := m.Execute(1, Command{Type: "turnout", Addr: 7, Branch: true}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond) // 80 ms nach dem ersten Stellen
	if countTx(m, rest) != 0 {
		t.Fatal("der erste Timer lief weiter, obwohl neu gestellt wurde")
	}
	waitUntil(t, "Entkuppler zurück in Ruhe", func() bool { return countTx(m, rest) == 1 })
}

func TestUncouplerSetByAHandheldFallsBackToo(t *testing.T) {
	// Invertiert: Für diesen Decoder heißt "gerade" entkuppeln.
	m := startWithUncoupler(t, true)
	m.applyInbound(station.Event{Kind: station.EventTurnout, TurnoutAddr: 7, Branch: false, FromHandheld: true})
	waitUntil(t, "Entkuppler zurück in Ruhe", func() bool {
		return countTx(m, mzs.EncodeTurnout(7, true).Hex()) == 1
	})
}

func TestTurnoutIsNotResetLikeAnUncoupler(t *testing.T) {
	m := startWithUncoupler(t, false)
	if err := m.Execute(1, Command{Type: "turnout", Addr: 8, Branch: true}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if n := countTx(m, mzs.EncodeTurnout(8, false).Hex()); n != 0 {
		t.Fatal("eine gewöhnliche Weiche wurde zurückgestellt")
	}
}
