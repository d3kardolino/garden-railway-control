package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
)

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("Zeitüberschreitung: %s", what)
}

func (m *Manager) logContains(hex string) bool {
	for _, e := range m.Log.Tail(0) {
		if e.Hex == hex {
			return true
		}
	}
	return false
}

// startCoPilot runs the manager the way it ships: transparent. Double
// headers exist only in this mode, the central locks one loco per device.
func startCoPilot(t *testing.T) *Manager {
	t.Helper()
	m := startManager(t)
	m.mu.Lock()
	m.cfg.ExclusiveByDefault = false
	m.mu.Unlock()
	return m
}

func startManager(t *testing.T) *Manager {
	t.Helper()
	layout := state.New()
	m, err := New(nil, nil, layout)
	if err != nil {
		t.Fatal(err)
	}
	// Die Tests prüfen die Telegramme im exklusiven Modus, in dem jede
	// Anmeldung sichtbar ist; die Vorgabe ist Co-Pilot.
	m.cfg.ExclusiveByDefault = true
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); m.Stop() })
	m.Start(ctx)
	waitUntil(t, "Verbindung zum Simulator", func() bool { return m.Status().Connected })
	return m
}

func TestDriveCommandReachesTheBus(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 14, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Fahrbefehl auf dem Bus", func() bool { return m.logContains("01 05 2F 2B") })

	lo := m.Layout.Loco(5)
	if lo.Step != 14 || !lo.Forward {
		t.Fatalf("Zustand der Lok: %+v", lo)
	}
	if lo.Owner.Kind != state.OwnerController || lo.Owner.Controller != 1 {
		t.Fatalf("Besitz nicht gesetzt: %+v", lo.Owner)
	}
}

func TestSecondControllerIsRefused(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 5, Forward: true}); err != nil {
		t.Fatal(err)
	}
	err := m.Execute(2, Command{Type: "speed", Addr: 5, Step: 10, Forward: true})
	if err == nil {
		t.Fatal("zweite Steuerung durfte dieselbe Lok fahren")
	}
	if !strings.Contains(err.Error(), "Steuerung 1") {
		t.Fatalf("unerwartete Meldung: %v", err)
	}
}

func TestQueriesRunOnConnect(t *testing.T) {
	m := startManager(t)
	// Every connect sends a fresh random challenge; the simulator answers it
	// like a genuine 55060, and the manager must pair the two.
	waitUntil(t, "bestandene Echtheitsprüfung", func() bool { return m.Layout.Device().Auth == state.AuthOK })
}

func TestEmergencyStopAll(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 9, Forward: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "estopAll"}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Nothalt auf dem Bus", func() bool { return m.logContains("01 05 21 25") })
	if m.Layout.Loco(5).Step != 0 {
		t.Fatal("Lok steht nach dem Nothalt nicht auf 0")
	}
}

func TestTurnoutCommand(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(0, Command{Type: "turnout", Addr: 1, Branch: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Weichenbefehl auf dem Bus", func() bool { return m.logContains(mzs.EncodeTurnout(1, true).Hex()) })
	if !m.Layout.Turnouts()[0].Branch {
		t.Fatal("Weichenlage nicht gemerkt")
	}
}

func TestRawTelegramIsValidated(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(0, Command{Type: "raw", Hex: "01 05 20 99"}); err == nil {
		t.Fatal("Telegramm mit falscher Prüfsumme wurde angenommen")
	}
	if err := m.Execute(0, Command{Type: "raw", Hex: "070081"}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Rohtelegramm auf dem Bus", func() bool { return m.logContains("07 00 81 86") })
}

// 0x07 is Go and Stop of the whole layout. Connecting must never switch it.
func TestConnectDoesNotTouchTrackPower(t *testing.T) {
	m := startManager(t)
	waitUntil(t, "Echtheitsprüfung", func() bool { return m.Layout.Device().Auth == state.AuthOK })
	for _, hex := range []string{"07 00 80 87", "07 00 81 86"} {
		if m.logContains(hex) {
			t.Fatalf("Verbindungsaufbau hat %s gesendet und damit den Betriebszustand verändert", hex)
		}
	}
	if m.Layout.Power().Known {
		t.Fatal("Betriebszustand gilt als bekannt, obwohl die Zentrale ihn nicht gemeldet hat")
	}
}

func TestTrackPowerCommandAndFeedback(t *testing.T) {
	m := startManager(t)

	if err := m.Execute(0, Command{Type: "power", On: false}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Stop auf dem Bus", func() bool { return m.logContains("07 00 80 87") })
	waitUntil(t, "Zustand Stop übernommen", func() bool {
		p := m.Layout.Power()
		return p.Known && !p.On
	})

	if err := m.Execute(0, Command{Type: "power", On: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Go auf dem Bus", func() bool { return m.logContains("07 00 81 86") })
	waitUntil(t, "Zustand Go übernommen", func() bool { return m.Layout.Power().On })
}

func TestReleaseHandsOverAMovingLoco(t *testing.T) {
	// Deselecting is how a running train is passed on, so the loco keeps
	// its speed and only the claim goes away.
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 9, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Fahrbefehl auf dem Bus", func() bool { return m.logContains("01 05 2A 2E") })

	if err := m.Execute(1, Command{Type: "release", Addr: 5}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Freigabe auf dem Bus", func() bool { return m.logContains("06 05 01 02") })

	if m.logContains("01 05 20 24") {
		t.Fatal("die Lok wurde vor der Freigabe angehalten")
	}
	if !m.Layout.Loco(5).Moving() {
		t.Fatal("die Lok wurde angehalten statt übergeben")
	}
	if m.Layout.Loco(5).Owner.Kind != state.OwnerNone {
		t.Fatal("der Anspruch wurde nicht abgegeben")
	}
	if len(m.Layout.Selection(1)) != 0 {
		t.Fatal("die Lok hängt noch in der Auswahl")
	}
}

func TestDirectionChangeGoesThroughAStop(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Fahrt vorwärts", func() bool { return m.logContains("01 05 27 23") })

	// Asking for speed 6 in the other direction must not put speed 6 on the
	// wire: reversing a turning motor is what trips the central.
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 6, Forward: false}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Halt rückwärts", func() bool { return m.logContains("01 05 00 04") })
	if m.logContains("01 05 07 03") {
		t.Fatal("Fahrstufe 6 rückwärts ging direkt aus der Vorwärtsfahrt heraus auf den Bus")
	}
	if lo := m.Layout.Loco(5); lo.Step != 0 || lo.Forward {
		t.Fatalf("Zustand nach dem Richtungswechsel: %+v", lo)
	}

	// From standstill the new direction is free to go.
	if err := m.Execute(1, Command{Type: "speed", Addr: 5, Step: 6, Forward: false}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Fahrt rückwärts", func() bool { return m.logContains("01 05 07 03") })
}

func TestDeviceIDIsSetAndReportedBack(t *testing.T) {
	m := startManager(t)
	waitUntil(t, "ID-Meldung des Interfaces", func() bool { return m.Layout.Device().Known })
	if m.Layout.Device().Set {
		t.Fatal("frisches Interface meldet bereits eine ID")
	}

	if err := m.Execute(0, Command{Type: "deviceId", ID: 3}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "ID auf dem Bus", func() bool { return m.logContains("15 03 03 15") })

	// The interface only reports the new value after the next connect.
	if d := m.Driver(); d != nil {
		d.AfterConnect()
	}
	waitUntil(t, "ID-Meldung mit dem neuen Wert", func() bool {
		d := m.Layout.Device()
		return d.Set && d.ID == 3
	})
}

func TestDeviceIDIsRangeChecked(t *testing.T) {
	m := startManager(t)
	for _, id := range []int{0, 8, -1} {
		if err := m.Execute(0, Command{Type: "deviceId", ID: id}); err == nil {
			t.Errorf("ID %d wurde angenommen", id)
		}
	}
}

func memberList(addrs ...int) []state.Member {
	out := make([]state.Member, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, state.Member{Addr: a})
	}
	return out
}

func TestSelectClaimsAndDriveAppliesToAll(t *testing.T) {
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	for _, addr := range []int{5, 11} {
		if o := m.Layout.Loco(addr).Owner; o.Kind != state.OwnerController || o.Controller != 1 {
			t.Fatalf("Lok %d gehört nicht Steuerung 1: %+v", addr, o)
		}
	}

	if err := m.Execute(1, Command{Type: "drive", Step: 4, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "beide Loks fahren", func() bool {
		return m.logContains("01 85 25 A1") && m.logContains("01 8B 25 AF")
	})
}

func TestInvertedMemberRunsTheOtherWay(t *testing.T) {
	m := startCoPilot(t)
	members := []state.Member{{Addr: 5}, {Addr: 11, Invert: true}}
	if err := m.Execute(1, Command{Type: "select", Members: members}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 4, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 5 vorwärts", func() bool { return m.logContains("01 85 25 A1") })
	waitUntil(t, "Lok 11 rückwärts", func() bool { return m.logContains("01 8B 05 8F") })
	if m.Layout.Loco(11).Forward {
		t.Fatal("umgekehrt eingebaute Lok fährt vorwärts")
	}
}

func TestOccupiedLocoCanBeSelectedButNotDriven(t *testing.T) {
	// Like the universal handheld: dialling in an address somebody else is
	// working always succeeds, the red lamp simply stays dark. Only the
	// regulator is refused — two cabs of this app share one device ID, so
	// the central cannot keep them apart and we have to.
	// Lok 11 steht am anderen Fahrpult: Eine fahrende Lok ließe sich an den
	// stehenden Zug ohnehin nicht anhängen.
	m := startCoPilot(t)
	if err := m.Execute(2, Command{Type: "select", Members: memberList(11)}); err != nil {
		t.Fatal(err)
	}

	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatalf("belegte Lok ließ sich nicht anwählen: %v", err)
	}
	if len(m.Layout.Selection(1)) != 2 {
		t.Fatal("die Auswahl wurde nicht übernommen")
	}
	if o := m.Layout.Loco(11).Owner; o.Kind != state.OwnerController || o.Controller != 2 {
		t.Fatalf("die fremde Lok wechselte den Besitzer: %+v", o)
	}
	// What was free is taken, so the train is ready the moment the rest
	// comes back.
	if o := m.Layout.Loco(5).Owner; o.Kind != state.OwnerController || o.Controller != 1 {
		t.Fatalf("die freie Lok wurde nicht übernommen: %+v", o)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 3, Forward: true}); err == nil {
		t.Fatal("die fremde Lok ließ sich fahren")
	}

	// Once the other cab lets go, the regulator takes the train.
	if err := m.Execute(2, Command{Type: "select", Members: nil}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 3, Forward: true}); err != nil {
		t.Fatalf("nach der Freigabe ließ sich die Traktion nicht fahren: %v", err)
	}
}

func TestSelectingAnOccupiedLocoSendsNothingForIt(t *testing.T) {
	// No telegram may go out for a loco we did not get: it would either be
	// discarded by the central or disturb the other cab.
	m := startCoPilot(t)
	if err := m.Execute(2, Command{Type: "select", Members: memberList(11)}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 11 angemeldet", func() bool { return m.logContains("01 8B 20 AA") })
	before := len(m.Log.Tail(0))

	if err := m.Execute(1, Command{Type: "select", Members: memberList(11)}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	for _, e := range m.Log.Tail(0)[before:] {
		if e.LocoAddr == 11 && e.Dir == "tx" {
			t.Fatalf("für die fremde Lok ging %s raus", e.Hex)
		}
	}
}

func TestDroppedLocoIsHandedOverNotStopped(t *testing.T) {
	// Dropping an engine from a double header follows the same rule as any
	// other deselection: the claim goes, the engine keeps running, and a
	// handheld can pick it up.
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 11 fährt", func() bool { return m.logContains("01 8B 27 AD") })

	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 11 freigegeben", func() bool { return m.logContains("06 0B 01 0C") })
	if o := m.Layout.Loco(11).Owner; o.Kind != state.OwnerNone {
		t.Fatalf("abgewählte Lok noch belegt: %+v", o)
	}
	if !m.Layout.Loco(11).Moving() {
		t.Fatal("abgewählte Lok wurde angehalten statt übergeben")
	}
	if !m.Layout.Loco(5).Moving() {
		t.Fatal("die verbliebene Lok wurde mit angehalten")
	}
}

func TestDirectionChangeOfAConsistStopsBothFirst(t *testing.T) {
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Traktion fährt", func() bool { return m.logContains("01 85 27 A3") })

	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: false}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "beide halten", func() bool {
		return m.logContains("01 85 00 84") && m.logContains("01 8B 00 8A")
	})
	if m.logContains("01 85 07 83") {
		t.Fatal("Rückwärtsfahrt ging direkt aus der Vorwärtsfahrt heraus raus")
	}
}

func TestFunctionGoesToEveryEngineOfTheConsist(t *testing.T) {
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "fn", Fn: 0}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Licht an beiden Loks", func() bool {
		return m.logContains("02 85 80 07") && m.logContains("02 8B 80 09")
	})
	if !m.Layout.Loco(5).Light || !m.Layout.Loco(11).Light {
		t.Fatal("Lichtzustand nicht für beide Loks gemerkt")
	}
}

func TestCannotCoupleToAMovingTrain(t *testing.T) {
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)})
	if err == nil {
		t.Fatal("Lok wurde an einen fahrenden Zug angehängt")
	}
	if len(m.Layout.Selection(1)) != 1 {
		t.Fatal("Auswahl wurde trotz Fehlschlag geändert")
	}

	// At a standstill it works, and the new engine faces the same way.
	if err := m.Execute(1, Command{Type: "drive", Step: 0, Forward: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	if lo := m.Layout.Loco(11); lo.Step != 0 || !lo.Forward {
		t.Fatalf("angehängte Lok steht falsch: %+v", lo)
	}
}

func TestJoiningEngineTakesTheTrainsDirection(t *testing.T) {
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	// Point the train backwards, then stop it again.
	if err := m.Execute(1, Command{Type: "drive", Step: 3, Forward: false}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 0, Forward: false}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 11)}); err != nil {
		t.Fatal(err)
	}
	if m.Layout.Loco(11).Forward {
		t.Fatal("angehängte Lok zeigt vorwärts, der Zug fährt rückwärts")
	}
}

func TestClaimingSendsOneTelegramNotThree(t *testing.T) {
	// Claiming a standing loco is an announcement, not a stop: repeating it
	// three times is noise on a line that carries 4 ms telegrams.
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Anmeldung auf dem Bus", func() bool { return m.logContains("01 05 20 24") })
	time.Sleep(200 * time.Millisecond)

	n := 0
	for _, e := range m.Log.Tail(0) {
		if e.Hex == "01 05 20 24" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("Anmeldung %d mal gesendet, erwartet 1", n)
	}
}

func TestStandingLocoIsHandedBackToTheHandhelds(t *testing.T) {
	m := startManager(t)
	m.Layout.ControllerIdleRelease = 200 * time.Millisecond

	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 4, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok fährt", func() bool { return m.logContains("01 05 25 21") })

	// While it runs, it stays ours however long nobody touches the cab.
	time.Sleep(600 * time.Millisecond)
	if m.Layout.Loco(5).Owner.Kind != state.OwnerController {
		t.Fatal("fahrende Lok wurde freigegeben")
	}

	if err := m.Execute(1, Command{Type: "drive", Step: 0, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Freigabe auf dem Bus", func() bool { return m.logContains("06 05 01 02") })
	waitUntil(t, "Besitz gelöscht", func() bool {
		return m.Layout.Loco(5).Owner.Kind == state.OwnerNone
	})

	// The cab still shows the loco, and driving again simply takes it back.
	if len(m.Layout.Selection(1)) != 1 {
		t.Fatal("Lok ist aus der Auswahl verschwunden")
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 2, Forward: true}); err != nil {
		t.Fatalf("Lok ließ sich nicht wieder aufnehmen: %v", err)
	}
	if m.Layout.Loco(5).Owner.Kind != state.OwnerController {
		t.Fatal("Lok wurde beim Weiterfahren nicht wieder übernommen")
	}
}

func TestReleasedLocoCanBeTakenByAnotherController(t *testing.T) {
	m := startManager(t)
	m.Layout.ControllerIdleRelease = 200 * time.Millisecond
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Besitz verfallen", func() bool {
		return m.Layout.Loco(5).Owner.Kind == state.OwnerNone
	})
	if err := m.Execute(2, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatalf("zweite Steuerung bekam die freigegebene Lok nicht: %v", err)
	}
}

func TestRouteThrowsOnePointAfterAnother(t *testing.T) {
	// Eine Fahrstraße darf nicht alle Antriebe gleichzeitig anwerfen: Die
	// würden zusammen zu viel Strom ziehen. Geprüft wird, dass die
	// Telegramme in der Reihenfolge des Weges und mit Abstand rausgehen.
	m := startManager(t)
	before := len(m.Log.Tail(0))

	err := m.Execute(1, Command{
		Type:   "route",
		PlanID: 1,
		Cells:  []state.Cell{{X: 1, Y: 1}, {X: 2, Y: 1}},
		Steps: []state.RouteStep{
			{Addr: 3, Branch: true},
			{Addr: 4, Branch: false},
			{Addr: 5, Branch: true},
		},
		Release: []state.RouteStep{{Addr: 9, Branch: false}},
	})
	if err != nil {
		t.Fatal(err)
	}

	waitUntil(t, "alle drei Weichen gestellt", func() bool {
		n := 0
		for _, e := range m.Log.Tail(0)[before:] {
			if e.Dir == "tx" && strings.HasPrefix(e.Hex, "03 ") {
				n++
			}
		}
		return n >= 3
	})

	var sent []string
	var times []time.Time
	for _, e := range m.Log.Tail(0)[before:] {
		if e.Dir == "tx" && strings.HasPrefix(e.Hex, "03 ") {
			sent = append(sent, e.Hex)
			times = append(times, e.Time)
		}
	}
	want := []string{
		mzs.EncodeTurnout(3, true).Hex(),
		mzs.EncodeTurnout(4, false).Hex(),
		mzs.EncodeTurnout(5, true).Hex(),
	}
	for i, w := range want {
		if i >= len(sent) || sent[i] != w {
			t.Fatalf("Telegramm %d war %q, erwartet %q (alle: %v)", i, sent[i], w, sent)
		}
	}
	if gap := times[1].Sub(times[0]); gap < 300*time.Millisecond {
		t.Fatalf("nur %v zwischen zwei Stellbefehlen — zu dicht", gap)
	}

	routes := m.Layout.Routes()
	if len(routes) != 1 || len(routes[0].Cells) != 2 {
		t.Fatalf("Fahrstraße nicht gemerkt: %+v", routes)
	}
}

func TestANewRouteReleasesTheOneItReplaces(t *testing.T) {
	// Legt jemand eine Fahrstraße über dieselben Gleise, muss die alte
	// zuerst ihre Signale zurücknehmen — sonst bliebe eines auf Fahrt.
	m := startManager(t)
	if err := m.Execute(1, Command{
		Type: "route", PlanID: 1,
		Cells:   []state.Cell{{X: 1, Y: 1}},
		Steps:   []state.RouteStep{{Addr: 3, Branch: true}},
		Release: []state.RouteStep{{Addr: 20, Branch: false}},
	}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "erste Fahrstraße gestellt", func() bool { return m.logContains(mzs.EncodeTurnout(3, true).Hex()) })

	before := len(m.Log.Tail(0))
	if err := m.Execute(1, Command{
		Type: "route", PlanID: 1,
		Cells: []state.Cell{{X: 1, Y: 1}, {X: 2, Y: 1}},
		Steps: []state.RouteStep{{Addr: 6, Branch: true}},
	}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "zweite Fahrstraße gestellt", func() bool { return m.logContains(mzs.EncodeTurnout(6, true).Hex()) })

	var sent []string
	for _, e := range m.Log.Tail(0)[before:] {
		if e.Dir == "tx" && strings.HasPrefix(e.Hex, "03 ") {
			sent = append(sent, e.Hex)
		}
	}
	if len(sent) < 2 || sent[0] != mzs.EncodeTurnout(20, false).Hex() {
		t.Fatalf("die abgelöste Fahrstraße gab ihr Signal nicht zurück: %v", sent)
	}
	if n := len(m.Layout.Routes()); n != 1 {
		t.Fatalf("%d Fahrstraßen aktiv, erwartet 1", n)
	}
}

func TestClearingARouteSwitchesItBack(t *testing.T) {
	m := startManager(t)
	if err := m.Execute(1, Command{
		Type: "route", PlanID: 1,
		Cells:   []state.Cell{{X: 4, Y: 4}},
		Steps:   []state.RouteStep{{Addr: 7, Branch: true}},
		Release: []state.RouteStep{{Addr: 7, Branch: false}},
	}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Fahrstraße gestellt", func() bool { return m.logContains(mzs.EncodeTurnout(7, true).Hex()) })

	id := m.Layout.Routes()[0].ID
	if err := m.Execute(1, Command{Type: "routeClear", RouteID: id}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Signal zurück auf Halt", func() bool { return m.logContains(mzs.EncodeTurnout(7, false).Hex()) })
	if n := len(m.Layout.Routes()); n != 0 {
		t.Fatalf("%d Fahrstraßen übrig, erwartet 0", n)
	}
}

// txFor lists the telegrams sent to one loco since the log held n entries.
func txFor(m *Manager, since int, addr int) []string {
	var out []string
	for _, e := range m.Log.Tail(0)[since:] {
		if e.Dir == "tx" && e.LocoAddr == addr {
			out = append(out, e.Hex)
		}
	}
	return out
}

func TestTakeoverFromAnotherCabKeepsTheSpeed(t *testing.T) {
	// Fahrpult 1 lässt eine fahrende Lok los, Fahrpult 2 wählt sie an. Bisher
	// ging dabei als Erstes ein Halt hinaus, und der Zug blieb stehen.
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "select", Members: nil}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 5 freigegeben", func() bool { return m.logContains("06 05 01 02") })

	before := len(m.Log.Tail(0))
	if err := m.Execute(2, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	want := mzs.EncodeDrive(5, 6, true, true).Hex()
	waitUntil(t, "Anmeldung durch Fahrpult 2", func() bool { return len(txFor(m, before, 5)) > 0 })
	if got := txFor(m, before, 5); got[0] != want {
		t.Fatalf("Fahrpult 2 sandte %v, erwartet zuerst %s — die Lok wurde angehalten", got, want)
	}
	lo := m.Layout.Loco(5)
	if lo.Step != 6 || !lo.Forward {
		t.Fatalf("Lok 5 steht jetzt bei Stufe %d, vorwärts=%v — erwartet 6 vorwärts", lo.Step, lo.Forward)
	}
	if lo.Owner.Kind != state.OwnerController || lo.Owner.Controller != 2 {
		t.Fatalf("Lok 5 gehört %+v, erwartet Fahrpult 2", lo.Owner)
	}
}

func TestTakeoverFromAHandheldKeepsTheSpeed(t *testing.T) {
	// Ein Handy fährt Lok 21 rückwärts mit Stufe 5 und wechselt dann die
	// Adresse; die Zentrale meldet die Freigabe, die Lok rollt weiter. Wählt
	// die App sie jetzt an, muss sie weiterrollen.
	m := startManager(t)
	m.Layout.SetDrive(21, 5, false, false, state.Owner{Kind: state.OwnerHandheld})
	m.Layout.ForceFree(21)

	before := len(m.Log.Tail(0))
	if err := m.Execute(3, Command{Type: "select", Members: memberList(21)}); err != nil {
		t.Fatal(err)
	}
	want := mzs.EncodeDrive(21, 5, false, true).Hex()
	waitUntil(t, "Anmeldung durch Fahrpult 3", func() bool { return len(txFor(m, before, 21)) > 0 })
	if got := txFor(m, before, 21); got[0] != want {
		t.Fatalf("die App sandte %v, erwartet zuerst %s — die Lok wurde angehalten", got, want)
	}
}

func TestHandheldTakeoverBlocksTheCabUntilReleased(t *testing.T) {
	// Fahrpult 1 fährt Lok 5, ein Handy greift ein. Solange es die Lok hält,
	// verwirft die Zentrale jeden Befehl der App; nach seiner Freigabe gehört
	// die Lok wieder dem Fahrpult, mit der Fahrstufe, die das Handy ließ.
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}

	m.applyInbound(station.Event{Kind: station.EventDrive, LocoAddr: 5, Step: 3, Forward: false, FromHandheld: true})
	if o := m.Layout.Loco(5).Owner; o.Kind != state.OwnerHandheld {
		t.Fatalf("Lok 5 gehört %+v, erwartet dem Handy", o)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 8, Forward: true}); err == nil {
		t.Fatal("Fahrbefehl während der Handy-Sperre angenommen")
	}

	m.applyInbound(station.Event{Kind: station.EventRelease, LocoAddr: 5, FromHandheld: true})
	lo := m.Layout.Loco(5)
	if lo.Owner.Kind != state.OwnerController || lo.Owner.Controller != 1 {
		t.Fatalf("nach der Freigabe gehört Lok 5 %+v, erwartet Fahrpult 1", lo.Owner)
	}
	if lo.Step != 3 || lo.Forward {
		t.Fatalf("Lok 5 steht bei Stufe %d vorwärts=%v, erwartet die Handy-Werte 3 rückwärts", lo.Step, lo.Forward)
	}

	// Ein anderes Fahrpult kommt in dieser Lücke nicht an die Lok.
	if err := m.Execute(2, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if o := m.Layout.Loco(5).Owner; o.Controller != 1 {
		t.Fatalf("Fahrpult 2 hat Lok 5 bekommen: %+v", o)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 4, Forward: false}); err != nil {
		t.Fatalf("Fahrpult 1 kann nach der Freigabe nicht fahren: %v", err)
	}
}

func TestFreshInstallationRunsAsCoPilot(t *testing.T) {
	// Die Zentrale lässt das Interface nur eine Lok sperren; exklusiv taugt
	// deshalb nicht als Vorgabe für mehrere Fahrpulte und Doppeltraktionen.
	m, err := New(nil, nil, state.New())
	if err != nil {
		t.Fatal(err)
	}
	if m.Exclusive() {
		t.Fatal("neue Installation sperrt Loks exklusiv")
	}
}

func TestTakeoverDuringStopKeepsTheSpeed(t *testing.T) {
	// Fahrpult 1 fährt Lok 5 mit Stufe 6, die Anlage geht auf Stop, die Lok
	// wechselt das Fahrpult. Nach Go fährt die Zentrale mit Stufe 6 weiter —
	// die Übernahme darf das nicht mit einem Halt überschreiben.
	m := startManager(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 6, Forward: true}); err != nil {
		t.Fatal(err)
	}
	m.applyInbound(station.Event{Kind: station.EventTrackPower, PowerOn: false})
	if err := m.Execute(1, Command{Type: "select", Members: nil}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "Lok 5 freigegeben", func() bool { return m.logContains("06 05 01 02") })

	before := len(m.Log.Tail(0))
	if err := m.Execute(2, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	want := mzs.EncodeDrive(5, 6, true, true).Hex()
	waitUntil(t, "Anmeldung durch Fahrpult 2", func() bool { return len(txFor(m, before, 5)) > 0 })
	if got := txFor(m, before, 5); got[0] != want {
		t.Fatalf("Fahrpult 2 sandte %v, erwartet %s — die Lok stünde nach Go", got, want)
	}
}
