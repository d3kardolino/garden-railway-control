package bus

import "testing"

// Every telegram printed in the LGB 55060 protocol documentation. If one of
// these ever fails, the wire format has drifted away from the verified
// hardware behaviour.
var docTelegrams = []struct {
	hex   string
	frame Frame
	note  string
}{
	{"01 05 20 24", Frame{0x01, 0x05, 0x20}, "Lok 5 Halt vorwärts, exklusiv"},
	{"01 05 21 25", Frame{0x01, 0x05, 0x21}, "Lok 5 Nothalt vorwärts"},
	{"01 05 22 26", Frame{0x01, 0x05, 0x22}, "Lok 5 Fahrstufe 1"},
	{"01 05 23 27", Frame{0x01, 0x05, 0x23}, "Lok 5 Fahrstufe 2"},
	{"01 05 24 20", Frame{0x01, 0x05, 0x24}, "Lok 5 Fahrstufe 3"},
	{"01 05 2F 2B", Frame{0x01, 0x05, 0x2F}, "Lok 5 Fahrstufe 14"},
	{"02 85 80 07", Frame{0x02, 0x85, 0x80}, "Licht umschalten"},
	{"02 85 11 96", Frame{0x02, 0x85, 0x11}, "F1"},
	{"02 85 12 95", Frame{0x02, 0x85, 0x12}, "F2"},
	{"02 85 13 94", Frame{0x02, 0x85, 0x13}, "F3"},
	{"02 85 18 9F", Frame{0x02, 0x85, 0x18}, "F8"},
	{"03 01 00 02", Frame{0x03, 0x01, 0x00}, "Weiche 1 Abzweig"},
	{"03 02 00 01", Frame{0x03, 0x02, 0x00}, "Weiche 2 Abzweig"},
	{"03 01 01 03", Frame{0x03, 0x01, 0x01}, "Weiche 1 gerade"},
	{"03 02 01 00", Frame{0x03, 0x02, 0x01}, "Weiche 2 gerade"},
	{"07 00 81 86", Frame{0x07, 0x00, 0x81}, "Go"},
	{"07 00 80 87", Frame{0x07, 0x00, 0x80}, "Stop"},
	{"10 CB 00 DB", Frame{0x10, 0xCB, 0x00}, "Firmware-Abfrage"},
	{"11 00 28 39", Frame{0x11, 0x00, 0x28}, "Firmware-Antwort v4.0"},
	{"12 00 00 12", Frame{0x12, 0x00, 0x00}, "Hardware-Abfrage"},
	{"13 00 20 33", Frame{0x13, 0x00, 0x20}, "Hardware-Antwort"},
	{"14 00 01 15", Frame{0x14, 0x00, 0x01}, "P-Modus aktivieren"},
	{"16 00 00 16", Frame{0x16, 0x00, 0x00}, "0x16"},
}

func TestDocumentedTelegramsRoundTrip(t *testing.T) {
	for _, tc := range docTelegrams {
		if got := tc.frame.Hex(); got != tc.hex {
			t.Errorf("%s: kodiert %s, erwartet %s", tc.note, got, tc.hex)
		}
		got, err := ParseHex(tc.hex)
		if err != nil {
			t.Errorf("%s: %v", tc.note, err)
			continue
		}
		if got != tc.frame {
			t.Errorf("%s: dekodiert %+v, erwartet %+v", tc.note, got, tc.frame)
		}
	}
}

func TestParseHexRejectsBadChecksum(t *testing.T) {
	if _, err := ParseHex("01 05 20 25"); err == nil {
		t.Fatal("falsche Prüfsumme wurde akzeptiert")
	}
}

func TestParseHexAcceptsThreeBytes(t *testing.T) {
	f, err := ParseHex("010520")
	if err != nil {
		t.Fatal(err)
	}
	if f.XOR() != 0x24 {
		t.Fatalf("XOR %02X, erwartet 24", f.XOR())
	}
}

func TestAddressLockBit(t *testing.T) {
	exclusive := Frame{0x01, 0x05, 0x20}
	transparent := Frame{0x01, 0x85, 0x20}
	if exclusive.Transparent() || exclusive.LocoAddr() != 5 {
		t.Error("exklusive Adresse falsch interpretiert")
	}
	if !transparent.Transparent() || transparent.LocoAddr() != 5 {
		t.Error("transparente Adresse falsch interpretiert")
	}
}
