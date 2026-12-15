// Package bus implements the physical layer of the LGB MZS bus as exposed by
// the 55060 PC interface: fixed 4-byte telegrams at 9600 8N1, XOR-checksummed.
package bus

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// FrameLen is the fixed telegram length on the wire.
const FrameLen = 4

// Frame is one MZS telegram. The fourth wire byte is the XOR checksum and is
// derived, never stored.
type Frame struct {
	Cmd  byte
	Adr  byte
	Data byte
}

// XOR returns the checksum byte: CMD ^ ADR ^ DATA.
func (f Frame) XOR() byte { return f.Cmd ^ f.Adr ^ f.Data }

// Bytes returns the four bytes as they go on the wire.
func (f Frame) Bytes() []byte { return []byte{f.Cmd, f.Adr, f.Data, f.XOR()} }

// Hex renders the telegram the way the protocol documentation writes it.
func (f Frame) Hex() string {
	return fmt.Sprintf("%02X %02X %02X %02X", f.Cmd, f.Adr, f.Data, f.XOR())
}

func (f Frame) String() string { return f.Hex() }

// LocoAddr strips the lock bit and returns the plain address.
func (f Frame) LocoAddr() int { return int(f.Adr & 0x7F) }

// Transparent reports whether bit 7 of the address is set, i.e. whether the
// telegram leaves the loco free for the universal handhelds.
func (f Frame) Transparent() bool { return f.Adr&0x80 != 0 }

// Decode turns four wire bytes into a Frame and verifies the checksum.
func Decode(b []byte) (Frame, bool) {
	if len(b) < FrameLen {
		return Frame{}, false
	}
	f := Frame{Cmd: b[0], Adr: b[1], Data: b[2]}
	return f, f.XOR() == b[3]
}

// ParseHex reads a telegram written as hex, with or without separators. A
// fourth byte, if present, is checked against the computed checksum.
func ParseHex(s string) (Frame, error) {
	clean := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '-', ':', ',':
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if strings.HasPrefix(strings.ToLower(clean), "0x") {
		clean = clean[2:]
	}
	raw, err := hex.DecodeString(clean)
	if err != nil {
		return Frame{}, fmt.Errorf("kein gültiger Hex-String: %w", err)
	}
	switch len(raw) {
	case 3:
		return Frame{raw[0], raw[1], raw[2]}, nil
	case 4:
		f, ok := Decode(raw)
		if !ok {
			return Frame{}, fmt.Errorf("XOR-Prüfsumme falsch: erwartet %02X, angegeben %02X", f.XOR(), raw[3])
		}
		return f, nil
	default:
		return Frame{}, fmt.Errorf("Telegramm muss 3 oder 4 Bytes haben, hat %d", len(raw))
	}
}
