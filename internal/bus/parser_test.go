package bus

import (
	"testing"
	"time"
)

func bytesOf(fs ...Frame) []byte {
	var out []byte
	for _, f := range fs {
		out = append(out, f.Bytes()...)
	}
	return out
}

func TestParserCleanStream(t *testing.T) {
	a := Frame{0x01, 0x05, 0x22}
	b := Frame{0x03, 0x01, 0x01}
	var p Parser
	got := p.Feed(bytesOf(a, b))
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("erwartet 2 Telegramme, bekommen %v", got)
	}
}

func TestParserByteAtATime(t *testing.T) {
	a := Frame{0x01, 0x05, 0x22}
	b := Frame{0x01, 0x05, 0x23}
	var p Parser
	var got []Frame
	for _, c := range bytesOf(a, b) {
		got = append(got, p.Feed([]byte{c})...)
	}
	if len(got) != 2 {
		t.Fatalf("erwartet 2 Telegramme, bekommen %d", len(got))
	}
}

func TestParserResyncsAfterGarbage(t *testing.T) {
	a := Frame{0x01, 0x05, 0x22}
	b := Frame{0x01, 0x05, 0x23}
	stream := append([]byte{0xFF, 0x13, 0x07}, bytesOf(a, b)...)
	var p Parser
	got := p.Feed(stream)
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("Resync fehlgeschlagen: %v (verworfen %d)", got, p.Dropped)
	}
	if p.Dropped != 3 {
		t.Errorf("verworfen %d Bytes, erwartet 3", p.Dropped)
	}
}

func TestParserWaitsForSecondFrameBeforeLocking(t *testing.T) {
	// A lone quadruple that happens to validate must not be emitted until a
	// second telegram confirms the alignment.
	var p Parser
	if got := p.Feed(Frame{0x01, 0x05, 0x22}.Bytes()); len(got) != 0 {
		t.Fatalf("einzelnes Telegramm vorzeitig ausgegeben: %v", got)
	}
	if got := p.Feed(Frame{0x01, 0x05, 0x23}.Bytes()); len(got) != 2 {
		t.Fatalf("nach Bestätigung erwartet 2 Telegramme, bekommen %v", got)
	}
}

func TestParserDropsUnboundedGarbage(t *testing.T) {
	var p Parser
	junk := make([]byte, 500)
	for i := range junk {
		junk[i] = byte(i)
	}
	p.Feed(junk)
	if len(p.buf) > maxResyncBuffer {
		t.Fatalf("Puffer wächst unbegrenzt: %d Bytes", len(p.buf))
	}
}

func TestFlushIdleReleasesLoneFrame(t *testing.T) {
	a := Frame{0x03, 0x01, 0x01}
	var p Parser
	if got := p.Feed(a.Bytes()); len(got) != 0 {
		t.Fatalf("vorzeitig ausgegeben: %v", got)
	}
	got := p.FlushIdle(time.Now())
	if len(got) != 1 || got[0] != a {
		t.Fatalf("FlushIdle lieferte %v", got)
	}
	if got := p.FlushIdle(time.Now()); len(got) != 0 {
		t.Fatalf("FlushIdle doppelt ausgegeben: %v", got)
	}
}

func hexBytes(t *testing.T, s ...string) []byte {
	t.Helper()
	var out []byte
	for _, h := range s {
		f, err := ParseHex(h)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, f.Bytes()...)
	}
	return out
}

// Nachgestellt nach der Anlage am 13. Dezember 2026: Drei Bytes eines
// abgebrochenen Telegramms lagen minutenlang im Puffer. Die beiden
// Weichenbefehle eines Handys wurden dann um drei Bytes versetzt gelesen,
// und weil beide mit 03 beginnen, stimmte jede Prüfsumme.
func TestStaleBytesAreDroppedAfterSilence(t *testing.T) {
	var p Parser
	p.Feed(hexBytes(t, "11 00 76 67", "13 00 20 33"))
	p.Feed([]byte{0x03, 0x03, 0x03})
	if got := p.FlushIdle(time.Now().Add(StaleGap)); len(got) != 0 {
		t.Fatalf("FlushIdle lieferte %v", got)
	}
	if p.Dropped != 3 {
		t.Fatalf("verworfene Bytes: %d, erwartet 3", p.Dropped)
	}

	got := p.Feed(hexBytes(t, "03 01 01 03", "03 01 00 02"))
	if len(got) != 2 || got[0].Hex() != "03 01 01 03" || got[1].Hex() != "03 01 00 02" {
		t.Fatalf("Weichenbefehle falsch gelesen: %v", got)
	}
}

// Ohne die Stille-Grenze wäre genau das herausgekommen; der Test hält fest,
// warum die Prüfsumme allein den Versatz nicht bemerkt.
func TestShiftedSameCommandTelegramsPassTheChecksum(t *testing.T) {
	stream := append([]byte{0x03, 0x03, 0x03}, hexBytes(t, "03 01 01 03", "03 01 00 02")...)
	for off := 0; off+FrameLen <= 8; off += FrameLen {
		if _, ok := Decode(stream[off:]); !ok {
			t.Fatalf("versetztes Fenster bei %d sollte zufällig gültig sein", off)
		}
	}
}

// Der USB-Adapter liefert ein Telegramm manchmal in zwei Stücken mit gut
// 50 ms Abstand (gemessen: 53 und 56 ms). Das darf nicht als Bruch gelten.
func TestSplitTelegramSurvivesShortGap(t *testing.T) {
	var p Parser
	p.Feed(hexBytes(t, "11 00 76 67", "13 00 20 33"))
	p.Feed([]byte{0x03, 0x01})
	p.FlushIdle(time.Now().Add(56 * time.Millisecond))
	got := p.Feed([]byte{0x00, 0x02})
	if len(got) != 1 || got[0].Hex() != "03 01 00 02" {
		t.Fatalf("geteiltes Telegramm verloren: %v", got)
	}
	if p.Dropped != 0 {
		t.Fatalf("verworfene Bytes: %d", p.Dropped)
	}
}

// Auch ohne Ausrichtung blockieren alte Reste nach einer Pause die Suche
// nicht: Ein einzelnes neues Telegramm wird danach sofort ausgegeben.
func TestStaleBytesDoNotDelayNextLoneFrame(t *testing.T) {
	var p Parser
	p.Feed([]byte{0x55, 0xAA})
	p.FlushIdle(time.Now().Add(StaleGap))
	p.Feed(hexBytes(t, "03 02 01 00"))
	got := p.FlushIdle(time.Now())
	if len(got) != 1 || got[0].Hex() != "03 02 01 00" {
		t.Fatalf("einzelnes Telegramm nach Pause nicht ausgegeben: %v", got)
	}
}
