package app

import (
	"strings"
	"testing"

	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
)

// runningTrain lets controller 1 drive loco 5 at step 3 forward, and puts
// loco addr on the track running at step/forward, free for anyone.
func runningTrain(t *testing.T, addr, step int, forward bool) *Manager {
	t.Helper()
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	if err := m.Execute(1, Command{Type: "drive", Step: 3, Forward: true}); err != nil {
		t.Fatal(err)
	}
	m.Layout.SetDrive(addr, step, forward, false, state.Owner{Kind: state.OwnerHandheld})
	m.Layout.ForceFree(addr)
	return m
}

func TestEngineRunningLikeTheTrainJoinsInMotion(t *testing.T) {
	// Lok 5 fährt Stufe 3 vorwärts, Lok 21 ebenso — etwa aus einer
	// Handy-Doppeltraktion, die das Handy losgelassen hat. Sie darf
	// angehängt werden und fährt dabei unverändert weiter.
	m := runningTrain(t, 21, 3, true)
	before := len(m.Log.Tail(0))
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 21)}); err != nil {
		t.Fatalf("Anhängen in Fahrt abgelehnt: %v", err)
	}
	want := mzs.EncodeDrive(21, 3, true, false).Hex()
	waitUntil(t, "Anmeldung von Lok 21", func() bool { return len(txFor(m, before, 21)) > 0 })
	if got := txFor(m, before, 21); got[0] != want {
		t.Fatalf("Lok 21 bekam %v, erwartet %s — sie darf weder halten noch springen", got, want)
	}

	// Ab jetzt hören beide auf denselben Regler.
	if err := m.Execute(1, Command{Type: "drive", Step: 5, Forward: true}); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "beide Loks auf Stufe 5", func() bool {
		return m.logContains(mzs.EncodeDrive(5, 5, true, false).Hex()) &&
			m.logContains(mzs.EncodeDrive(21, 5, true, false).Hex())
	})
}

func TestEngineNotRunningLikeTheTrainCannotJoinInMotion(t *testing.T) {
	cases := []struct {
		name    string
		step    int
		forward bool
	}{
		{"andere Fahrstufe", 4, true},
		{"Gegenrichtung", 3, false},
		{"steht", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := runningTrain(t, 21, c.step, c.forward)
			before := len(m.Log.Tail(0))
			err := m.Execute(1, Command{Type: "select", Members: memberList(5, 21)})
			if err == nil {
				t.Fatal("Lok angehängt, obwohl sie nicht wie der Zug fährt")
			}
			if len(m.Layout.Selection(1)) != 1 {
				t.Fatal("Auswahl trotz Ablehnung geändert")
			}
			if got := txFor(m, before, 21); len(got) != 0 {
				t.Fatalf("an die abgelehnte Lok ging trotzdem %v", got)
			}
		})
	}
}

func TestRunningEngineCannotJoinAStandingTrain(t *testing.T) {
	// Früher wurde sie dabei angehalten. Jetzt gilt in beide Richtungen:
	// Angehängt wird nur, was im selben Zustand ist wie der Zug.
	m := startCoPilot(t)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	m.Layout.SetDrive(21, 4, true, false, state.Owner{Kind: state.OwnerHandheld})
	m.Layout.ForceFree(21)
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 21)}); err == nil {
		t.Fatal("fahrende Lok an stehenden Zug gehängt")
	}
	if !m.Layout.Loco(21).Moving() {
		t.Fatal("die abgelehnte Lok wurde angehalten")
	}
}

func TestOccupiedEngineRunningLikeTheTrainCanBeSelected(t *testing.T) {
	// Wie bisher lässt sich eine belegte Lok wählen. Passt sie zum Zug,
	// steht sie in der Traktion, und nach der Freigabe durch das Handy
	// gehört sie dem Fahrpult.
	m := runningTrain(t, 21, 3, true)
	m.Layout.SetDrive(21, 3, true, false, state.Owner{Kind: state.OwnerHandheld})
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5, 21)}); err != nil {
		t.Fatalf("passende, aber belegte Lok abgelehnt: %v", err)
	}
	if o := m.Layout.Loco(21).Owner; o.Kind != state.OwnerHandheld {
		t.Fatalf("Lok 21 dem Handy weggenommen: %+v", o)
	}
	m.Layout.ForceFree(21)
	m.returnToCab(21)
	if o := m.Layout.Loco(21).Owner; o.Kind != state.OwnerController || o.Controller != 1 {
		t.Fatalf("nach der Freigabe gehört Lok 21 %+v, erwartet Fahrpult 1", o)
	}
}

func TestNoDoubleHeaderInExclusiveMode(t *testing.T) {
	// Die Zentrale lässt das Interface nur eine Lok sperren; die zweite
	// bliebe stumm. Lieber gleich ablehnen, mit dem Grund.
	m := startManager(t) // exklusiv
	if err := m.Execute(1, Command{Type: "select", Members: memberList(5)}); err != nil {
		t.Fatal(err)
	}
	err := m.Execute(1, Command{Type: "select", Members: memberList(5, 21)})
	if err == nil || !strings.Contains(err.Error(), "Co-Pilot") {
		t.Fatalf("Doppeltraktion im exklusiven Modus: %v", err)
	}
	if len(m.Layout.Selection(1)) != 1 {
		t.Fatal("Auswahl trotz Ablehnung geändert")
	}
}
