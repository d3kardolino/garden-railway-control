package mzs

import (
	"testing"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Gemessen an der Anlage am 13. Dezember 2026: acht Herausforderungen über
// die Bus-Debug-Seite, jede Antwort kam wie hier vom echten 55060.
func TestAuthAnswerMatchesMeasurement(t *testing.T) {
	cases := []struct {
		query, answer string
	}{
		{"10 CB 00 DB", "11 00 28 39"},
		{"10 01 00 11", "11 00 5A 4B"},
		{"10 2A 00 3A", "11 00 43 52"},
		{"10 7F 00 6F", "11 00 DC CD"},
		{"10 80 00 90", "11 00 DD CC"},
		{"10 FE 00 EE", "11 00 F7 E6"},
		{"10 00 00 10", "11 00 5D 4C"},
		{"10 FF 00 EF", "11 00 5C 4D"},
	}
	for _, c := range cases {
		q, err := bus.ParseHex(c.query)
		if err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if got := EncodeAuthQuery(q.Adr).Hex(); got != c.query {
			t.Errorf("Abfrage %s, erwartet %s", got, c.query)
		}
		a := bus.Frame{Cmd: CmdAuthR, Adr: 0x00, Data: AuthAnswer(q.Adr)}
		if got := a.Hex(); got != c.answer {
			t.Errorf("auf %s: %s, gemessen %s", c.query, got, c.answer)
		}
	}
}

func TestDecodeAuth(t *testing.T) {
	q := Decode(bus.DirTX, EncodeAuthQuery(0xCB))
	if q.Kind != station.EventAuthQuery || q.Challenge != 0xCB || q.Expected != 0x28 {
		t.Errorf("Abfrage falsch gedeutet: %+v", q)
	}
	a := Decode(bus.DirRX, bus.Frame{Cmd: CmdAuthR, Data: 0x28})
	if a.Kind != station.EventAuthAnswer || a.Answer != 0x28 {
		t.Errorf("Antwort falsch gedeutet: %+v", a)
	}
}

func TestRandomChallengeStaysInRange(t *testing.T) {
	for i := 0; i < 2000; i++ {
		if c := randomChallenge(); c == 0x00 || c == 0xFF {
			t.Fatalf("Herausforderung %02X außerhalb von 01..FE", c)
		}
	}
}
