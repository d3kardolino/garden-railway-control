package mzs

import (
	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"testing"

	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Golden tests against every worked example in the protocol documentation.
func TestEncodeDriveMatchesDocumentation(t *testing.T) {
	cases := []struct {
		step    int
		forward bool
		want    string
		note    string
	}{
		{0, true, "01 05 20 24", "Halt vorwärts"},
		{1, true, "01 05 22 26", "Fahrstufe 1 vorwärts"},
		{2, true, "01 05 23 27", "Fahrstufe 2 vorwärts"},
		{3, true, "01 05 24 20", "Fahrstufe 3 vorwärts"},
		{14, true, "01 05 2F 2B", "Fahrstufe 14 vorwärts"},
		{0, false, "01 05 00 04", "Halt rückwärts"},
		{14, false, "01 05 0F 0B", "Fahrstufe 14 rückwärts"},
	}
	for _, c := range cases {
		if got := EncodeDrive(5, c.step, c.forward, true).Hex(); got != c.want {
			t.Errorf("%s: %s, erwartet %s", c.note, got, c.want)
		}
	}
	if got := EncodeEmergencyStop(5, true, true).Hex(); got != "01 05 21 25" {
		t.Errorf("Nothalt: %s, erwartet 01 05 21 25", got)
	}
}

func TestExclusiveAndTransparentAddressing(t *testing.T) {
	if got := EncodeDrive(5, 1, true, true).Adr; got != 0x05 {
		t.Errorf("exklusiv: Adresse %02X, erwartet 05", got)
	}
	if got := EncodeDrive(5, 1, true, false).Adr; got != 0x85 {
		t.Errorf("transparent: Adresse %02X, erwartet 85", got)
	}
}

func TestEncodeFunctionMatchesDocumentation(t *testing.T) {
	cases := []struct {
		f    station.Function
		want string
	}{
		{station.FuncLight, "02 85 80 07"},
		{station.F(1), "02 85 11 96"},
		{station.F(2), "02 85 12 95"},
		{station.F(3), "02 85 13 94"},
		{station.F(8), "02 85 18 9F"},
	}
	for _, c := range cases {
		if got := EncodeFunction(5, c.f, false).Hex(); got != c.want {
			t.Errorf("Funktion %d: %s, erwartet %s", c.f, got, c.want)
		}
	}
}

func TestEncodeTurnoutMatchesDocumentation(t *testing.T) {
	cases := []struct {
		addr   int
		branch bool
		want   string
	}{
		{1, false, "03 01 01 03"},
		{2, false, "03 02 01 00"},
		{1, true, "03 01 00 02"},
		{2, true, "03 02 00 01"},
	}
	for _, c := range cases {
		if got := EncodeTurnout(c.addr, c.branch).Hex(); got != c.want {
			t.Errorf("Weiche %d: %s, erwartet %s", c.addr, got, c.want)
		}
	}
}

func TestEncodeRelease(t *testing.T) {
	if got := EncodeRelease(5).Hex(); got != "06 05 01 02" {
		t.Errorf("Freigabe: %s, erwartet 06 05 01 02", got)
	}
}

func TestDriveRoundTrip(t *testing.T) {
	for step := 0; step <= MaxSpeedStep; step++ {
		for _, fwd := range []bool{true, false} {
			f := EncodeDrive(7, step, fwd, true)
			gotStep, gotFwd, emerg := DecodeDriveData(f.Data)
			if gotStep != step || gotFwd != fwd || emerg {
				t.Fatalf("Fahrstufe %d/%v: zurück als %d/%v (Nothalt %v)", step, fwd, gotStep, gotFwd, emerg)
			}
		}
	}
	_, _, emerg := DecodeDriveData(EncodeEmergencyStop(7, true, true).Data)
	if !emerg {
		t.Fatal("Nothalt wurde beim Dekodieren nicht erkannt")
	}
}

func TestDecodeDescribesDocumentedTelegrams(t *testing.T) {
	cases := []struct {
		hex  string
		dir  string
		kind station.EventKind
		text string
	}{
		{"01 05 2F 2B", "rx", station.EventDrive, "Lok 5 Fahrstufe 14 vorwärts (exklusiv)"},
		{"01 85 21 A5", "tx", station.EventDrive, "Lok 5 Nothalt vorwärts (transparent)"},
		{"02 85 80 07", "tx", station.EventFunction, "Lok 5 Licht umschalten"},
		{"02 85 18 9F", "tx", station.EventFunction, "Lok 5 F8 umschalten"},
		{"03 01 00 02", "tx", station.EventTurnout, "Weiche 1 Abzweig"},
		{"03 01 01 03", "rx", station.EventTurnout, "Weiche 1 gerade"},
		{"06 05 01 02", "rx", station.EventRelease, "Lok 5 freigegeben"},
		{"06 05 20 23", "rx", station.EventOccupied, "Lok 5 belegt vorwärts"},
		{"11 00 28 39", "rx", station.EventAuthAnswer, "Echtheitsprüfung: Antwort 28"},
	}
	for _, c := range cases {
		f, err := bus.ParseHex(c.hex)
		if err != nil {
			t.Fatalf("%s: %v", c.hex, err)
		}
		ev := Decode(bus.Direction(c.dir), f)
		if ev.Kind != c.kind {
			t.Errorf("%s: Art %q, erwartet %q", c.hex, ev.Kind, c.kind)
		}
		if ev.Text != c.text {
			t.Errorf("%s: Text %q, erwartet %q", c.hex, ev.Text, c.text)
		}
	}
}

func TestDecodeMarksHandheldTraffic(t *testing.T) {
	// Both addressing modes count: the sender is told apart by direction
	// alone, never by bit 7.
	for _, hex := range []string{"01 05 22 26", "01 85 22 A6", "06 05 01 02"} {
		f, _ := bus.ParseHex(hex)
		if !Decode(bus.DirRX, f).FromHandheld {
			t.Errorf("empfangenes %s nicht als fremdes Telegramm erkannt", hex)
		}
		if Decode(bus.DirTX, f).FromHandheld {
			t.Errorf("gesendetes %s fälschlich als fremd markiert", hex)
		}
	}
}

func TestCentralTrafficIsNotHandheldTraffic(t *testing.T) {
	for _, hex := range []string{"07 00 81 86", "11 00 28 39", "13 00 20 33"} {
		f, _ := bus.ParseHex(hex)
		if Decode(bus.DirRX, f).FromHandheld {
			t.Errorf("%s fälschlich als Handy-Telegramm markiert", hex)
		}
	}
}

func TestTrackPowerTelegrams(t *testing.T) {
	cases := []struct {
		hex     string
		powerOn bool
		text    string
	}{
		{"07 00 81 86", true, "Zentrale: Fahrbetrieb (Go)"},
		{"07 00 80 87", false, "Zentrale: Stop"},
	}
	for _, c := range cases {
		f, err := bus.ParseHex(c.hex)
		if err != nil {
			t.Fatal(err)
		}
		ev := Decode(bus.DirRX, f)
		if ev.Kind != station.EventTrackPower {
			t.Errorf("%s: Art %q, erwartet trackPower", c.hex, ev.Kind)
		}
		if ev.PowerOn != c.powerOn || ev.Text != c.text {
			t.Errorf("%s: %v / %q, erwartet %v / %q", c.hex, ev.PowerOn, ev.Text, c.powerOn, c.text)
		}
	}
}

func TestDeviceIDRegister(t *testing.T) {
	// Verified at the layout: the interface stores what 0x15 carries and
	// reports it back; FF FF is its empty state.
	if got := EncodeDeviceID(3).Hex(); got != "15 03 03 15" {
		t.Errorf("ID 3: %s, erwartet 15 03 03 15", got)
	}

	unset, _ := bus.ParseHex("15 FF FF 15")
	if _, ok := DecodeDeviceID(unset); ok {
		t.Error("FF FF wurde als gesetzte ID gelesen")
	}
	ev := Decode(bus.DirRX, unset)
	if ev.Kind != station.EventDeviceID || ev.DeviceIDSet {
		t.Errorf("Meldung ohne ID falsch gedeutet: %+v", ev)
	}

	set, _ := bus.ParseHex("15 03 03 15")
	if id, ok := DecodeDeviceID(set); !ok || id != 3 {
		t.Errorf("ID gelesen als %d (ok=%v), erwartet 3", id, ok)
	}
	if ev := Decode(bus.DirRX, set); ev.DeviceID != 3 || !ev.DeviceIDSet {
		t.Errorf("Meldung mit ID falsch gedeutet: %+v", ev)
	}
}
