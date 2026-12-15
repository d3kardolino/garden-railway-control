package mzs

import (
	"testing"

	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Die Beispieltelegramme aus docs/mzs2-protokoll.md. Beim Schreiben der
// Dokumentation waren zwei davon von Hand ausgerechnet und beide falsch;
// seitdem stehen sie hier und müssen stimmen, sonst schlägt der Test fehl.
func TestBeispieleAusDerProtokolldoku(t *testing.T) {
	cases := []struct {
		was   string
		frame interface{ Hex() string }
		want  string
	}{
		{"Lok 5 exklusiv vorwärts Stufe 6", EncodeDrive(5, 6, true, true), "01 05 27 23"},
		{"Lok 5 transparent rückwärts Stufe 5", EncodeDrive(5, 5, false, false), "01 85 06 82"},
		{"Lok 5 Halt mit Auslauf", EncodeDrive(5, 0, true, true), "01 05 20 24"},
		{"Lok 5 Nothalt", EncodeEmergencyStop(5, true, true), "01 05 21 25"},
		{"Lok 5 Licht", EncodeFunction(5, station.FuncLight, true), "02 05 80 87"},
		{"Lok 5 F3", EncodeFunction(5, station.F(3), true), "02 05 13 14"},
		{"Weiche 1 Abzweig", EncodeTurnout(1, true), "03 01 00 02"},
		{"Weiche 1 gerade", EncodeTurnout(1, false), "03 01 01 03"},
		{"Speicher 0x15 auf 3", EncodeDeviceID(3), "15 03 03 15"},
		{"Lok 5 freigeben", EncodeRelease(5), "06 05 01 02"},
	}
	for _, c := range cases {
		if got := c.frame.Hex(); got != c.want {
			t.Errorf("%s: %s, in der Doku steht %s", c.was, got, c.want)
		}
	}
}
