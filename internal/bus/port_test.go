package bus

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

// "Permission denied" auf einem seriellen Port ist unter Linux fast immer
// dieselbe Sache: Der Benutzer ist nicht in der Gruppe, der das Gerät
// gehört. Niemand soll danach suchen müssen, also sagt es die Meldung.
func TestFehlermeldungErklaertDieRechte(t *testing.T) {
	got := explainOpenError("/dev/ttyUSB0", fmt.Errorf("open: %w", os.ErrPermission))

	if !strings.Contains(got.Error(), "/dev/ttyUSB0") {
		t.Errorf("die Meldung nennt den Port nicht: %v", got)
	}
	if runtime.GOOS == "linux" && !strings.Contains(got.Error(), "dialout") {
		t.Errorf("die Meldung nennt die Gruppe nicht: %v", got)
	}
	if !errors.Is(got, os.ErrPermission) {
		t.Error("die ursprüngliche Ursache ist verlorengegangen")
	}
}

// Ein Fehler, den wir nicht deuten können, muss unverändert durchgereicht
// werden — eine erfundene Erklärung wäre schlimmer als gar keine.
func TestUnbekannterFehlerBleibtUnveraendert(t *testing.T) {
	orig := errors.New("irgendwas ganz anderes")
	if got := explainOpenError("/dev/ttyUSB0", orig); got != orig {
		t.Fatalf("Fehler wurde verändert: %v", got)
	}
}
