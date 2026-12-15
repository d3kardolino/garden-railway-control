package state

import (
	"testing"
	"time"
)

func TestClaimAndRelease(t *testing.T) {
	l := New()
	if err := l.Claim(1, 5); err != nil {
		t.Fatalf("Steuerung 1 konnte freie Lok nicht übernehmen: %v", err)
	}
	if err := l.Claim(2, 5); err == nil {
		t.Fatal("Steuerung 2 hat eine fremde Lok übernommen")
	}
	if err := l.Claim(1, 5); err != nil {
		t.Fatalf("erneute Übernahme durch denselben Regler scheiterte: %v", err)
	}
	if !l.Release(1, 5) {
		t.Fatal("Freigabe durch den Besitzer schlug fehl")
	}
	if err := l.Claim(2, 5); err != nil {
		t.Fatalf("nach Freigabe konnte Steuerung 2 nicht übernehmen: %v", err)
	}
}

func TestReleaseByStrangerIsIgnored(t *testing.T) {
	l := New()
	_ = l.Claim(1, 5)
	if l.Release(2, 5) {
		t.Fatal("fremder Regler durfte freigeben")
	}
	if l.Loco(5).Owner.Controller != 1 {
		t.Fatal("Besitz ging verloren")
	}
}

func TestHandheldTakesOverAndExpiresAtStandstill(t *testing.T) {
	l := New()
	l.HandheldIdleRelease = 20 * time.Millisecond

	l.SetDrive(5, 4, true, false, Owner{Kind: OwnerHandheld})
	if l.Loco(5).Owner.Kind != OwnerHandheld {
		t.Fatal("Handy-Besitz wurde nicht übernommen")
	}
	if err := l.Claim(1, 5); err == nil {
		t.Fatal("App übernahm eine Lok, die ein Handy gerade fährt")
	}

	// Still moving: the claim must not expire however long we wait.
	time.Sleep(40 * time.Millisecond)
	if err := l.Claim(1, 5); err == nil {
		t.Fatal("fahrende Handy-Lok wurde freigegeben")
	}

	// At standstill the handheld lets go after a few seconds.
	l.SetDrive(5, 0, true, false, Owner{Kind: OwnerHandheld})
	time.Sleep(40 * time.Millisecond)
	if err := l.Claim(1, 5); err != nil {
		t.Fatalf("stehende Handy-Lok blieb gesperrt: %v", err)
	}
}

func TestReleaseTelegramFreesLocoImmediately(t *testing.T) {
	l := New()
	l.SetDrive(5, 3, true, false, Owner{Kind: OwnerHandheld})
	l.ForceFree(5)
	if l.Loco(5).Owner.Kind != OwnerNone {
		t.Fatal("Freigabe-Telegramm hat den Besitz nicht gelöscht")
	}
}

func TestControllerKeepsAMovingLoco(t *testing.T) {
	// A running train is never taken away from its controller — that is what
	// lets it keep going through a wifi dropout.
	l := New()
	l.ControllerIdleRelease = 10 * time.Millisecond
	_ = l.Claim(1, 5)
	l.SetDrive(5, 7, true, false, Owner{Kind: OwnerController, Controller: 1})
	time.Sleep(30 * time.Millisecond)
	if released := l.Sweep(); len(released) != 0 {
		t.Fatalf("fahrende Lok wurde freigegeben: %v", released)
	}
	if l.Loco(5).Owner.Kind != OwnerController {
		t.Fatal("Steuerung verlor ihre fahrende Lok")
	}
}

func TestControllerReleasesAStandingLoco(t *testing.T) {
	// The universal handheld lets go about five seconds after standstill;
	// the app has to do the same, or a parked engine stays locked against
	// the handhelds for good.
	l := New()
	l.ControllerIdleRelease = 10 * time.Millisecond
	_ = l.Claim(1, 5)
	l.SetDrive(5, 0, true, false, Owner{Kind: OwnerController, Controller: 1})
	time.Sleep(30 * time.Millisecond)

	released := l.Sweep()
	if len(released) != 1 || released[0] != 5 {
		t.Fatalf("Sweep meldete %v, erwartet [5]", released)
	}
	if l.Loco(5).Owner.Kind != OwnerNone {
		t.Fatal("Besitz wurde nicht gelöscht")
	}
	if again := l.Sweep(); len(again) != 0 {
		t.Fatalf("Freigabe wurde erneut gemeldet: %v", again)
	}
}

func TestFunctionTogglesArePresumed(t *testing.T) {
	l := New()
	l.ToggleFunction(5, 0)
	l.ToggleFunction(5, 3)
	lo := l.Loco(5)
	if !lo.Light || !lo.Functions[2] {
		t.Fatal("Funktionszustand wurde nicht gemerkt")
	}
	l.ToggleFunction(5, 0)
	if l.Loco(5).Light {
		t.Fatal("zweiter Impuls hat das Licht nicht wieder ausgeschaltet")
	}
	l.ResetFunctions(5)
	if l.Loco(5).Functions[2] {
		t.Fatal("Zurücksetzen hat die Annahme nicht gelöscht")
	}
}

func TestSubscribersSeeChanges(t *testing.T) {
	l := New()
	ch, stop := l.Subscribe()
	defer stop()
	l.SetTurnout(7, true)
	select {
	case c := <-ch:
		if c.Turnout == nil || c.Turnout.Addr != 7 || !c.Turnout.Branch {
			t.Fatalf("falsche Änderung geliefert: %+v", c)
		}
	case <-time.After(time.Second):
		t.Fatal("keine Änderung zugestellt")
	}
}

func TestStopKeepsTheSpeedOfRunningLocos(t *testing.T) {
	// Stop cuts the track power, but the central remembers every loco's
	// speed step and resumes it after Go. Forgetting it here made a takeover
	// during the stop announce step 0, so the train stood after Go.
	l := New()
	l.SetDrive(5, 12, true, false, Owner{Kind: OwnerController, Controller: 1})
	l.SetPower(false)
	if lo := l.Loco(5); lo.Step != 12 || !lo.Forward {
		t.Fatalf("nach Stop Stufe %d vorwärts=%v, erwartet 12 vorwärts", lo.Step, lo.Forward)
	}
	if l.Loco(5).Owner.Kind != OwnerController {
		t.Fatal("Stop hat den Besitz gelöscht, das soll er nicht")
	}
}

func TestStopRightAfterGoIsFlaggedAsTrip(t *testing.T) {
	// A real short circuit on 2026-11-03 produced Go followed by Stop 399 ms
	// later. The telegrams are identical to a hand-operated stop, so the
	// timing is the only clue we have.
	l := New()
	l.SetPower(true)
	l.SetPower(false)
	if !l.Power().Tripped {
		t.Fatal("sofortiger Stop nach Go nicht als Überlast erkannt")
	}
}

func TestDeliberateStopIsNotFlagged(t *testing.T) {
	l := New()
	l.SetPower(true)
	l.mu.Lock()
	l.power.Since = time.Now().Add(-10 * time.Second)
	l.mu.Unlock()
	l.SetPower(false)
	if l.Power().Tripped {
		t.Fatal("regulärer Stop fälschlich als Überlast gemeldet")
	}
}

func TestAuthenticityCheck(t *testing.T) {
	l := New()
	l.AnswerAuth(0x28)
	if l.Device().Auth != "" {
		t.Fatal("eine Antwort ohne Herausforderung wurde gewertet")
	}

	l.ExpectAuth(0xCB, 0x28)
	if d := l.Device(); d.Auth != AuthPending || d.Challenge != 0xCB {
		t.Fatalf("nach der Herausforderung: %+v", d)
	}
	l.AnswerAuth(0x28)
	if d := l.Device(); d.Auth != AuthOK || d.Answer != 0x28 {
		t.Fatalf("richtige Antwort nicht erkannt: %+v", d)
	}

	l.ExpectAuth(0x01, 0x5A)
	l.AnswerAuth(0x5B)
	if d := l.Device(); d.Auth != AuthWrong {
		t.Fatalf("falsche Antwort nicht erkannt: %+v", d)
	}

	// Die ID-Meldung darf das Ergebnis der Prüfung nicht überschreiben.
	l.SetDevice(3, true)
	if d := l.Device(); d.Auth != AuthWrong || d.ID != 3 {
		t.Fatalf("ID-Meldung hat die Prüfung verloren: %+v", d)
	}
}
