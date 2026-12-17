// Package mzs implements the LGB MZS I/II command station as spoken by the
// 55060 PC interface. Every telegram here comes from our own recordings of
// the bus traffic and was checked on real hardware (central 55005, interface
// 55060, universal handhelds 55015); see docs/mzs2-protokoll.md.
package mzs

import (
	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Command bytes.
const (
	CmdDrive     byte = 0x01
	CmdFunction  byte = 0x02
	CmdTurnout   byte = 0x03
	CmdStatus    byte = 0x06
	CmdPower     byte = 0x07 // Go und Stop der ganzen Anlage
	CmdAuthQ     byte = 0x10 // Echtheitsprüfung: Herausforderung
	CmdAuthR     byte = 0x11 // Echtheitsprüfung: Antwort
	CmdHardwareQ byte = 0x12
	CmdHardwareR byte = 0x13
	CmdDeviceID  byte = 0x15 // dauerhafter Speicher, Bedeutung unbekannt
	CmdPMode     byte = 0x14 // ohne erkennbare Wirkung
	CmdConfig    byte = 0x16 // ohne erkennbare Wirkung
)

// Data bytes of a turnout telegram, named as on the universal handheld.
const (
	dataBranch   byte = 0x00 // right-hand key on the 55015
	dataStraight byte = 0x01 // left-hand key on the 55015
)

// Bit masks inside the data byte of a driving telegram.
const (
	dirForward byte = 0x20 // bit 5 set = forward
	dataEStop  byte = 0x01
)

// lockBit is bit 7 of the address: clear = exclusive (handhelds locked),
// set = transparent (handhelds may take the loco at any time).
const lockBit byte = 0x80

// Limits of the MZS II.
const (
	MaxSpeedStep = 14
	MinLocoAddr  = 0
	MaxLocoAddr  = 22
	MinTurnout   = 1
	MaxTurnout   = 128
	FunctionsF   = 8
)

func addrByte(addr int, exclusive bool) byte {
	b := byte(addr) & 0x7F
	if !exclusive {
		b |= lockBit
	}
	return b
}

func clampStep(step int) int {
	if step < 0 {
		return 0
	}
	if step > MaxSpeedStep {
		return MaxSpeedStep
	}
	return step
}

// EncodeDrive builds a driving telegram. Speed step 0 is a regular stop; the
// wire values for steps 1..14 are 0x02..0x0F, because 0x01 is reserved for
// the emergency stop.
func EncodeDrive(addr, step int, forward, exclusive bool) bus.Frame {
	data := byte(0)
	if forward {
		data |= dirForward
	}
	if s := clampStep(step); s > 0 {
		data |= byte(s + 1)
	}
	return bus.Frame{Cmd: CmdDrive, Adr: addrByte(addr, exclusive), Data: data}
}

// EncodeEmergencyStop stops the loco without deceleration.
func EncodeEmergencyStop(addr int, forward, exclusive bool) bus.Frame {
	data := dataEStop
	if forward {
		data |= dirForward
	}
	return bus.Frame{Cmd: CmdDrive, Adr: addrByte(addr, exclusive), Data: data}
}

// EncodeFunction builds a function pulse. Light is 0x80, F1..F8 are
// 0x11..0x18.
func EncodeFunction(addr int, f station.Function, exclusive bool) bus.Frame {
	data := byte(0x80)
	if f != station.FuncLight {
		n := int(f)
		if n < 1 {
			n = 1
		}
		if n > FunctionsF {
			n = FunctionsF
		}
		data = byte(0x10 + n)
	}
	return bus.Frame{Cmd: CmdFunction, Adr: addrByte(addr, exclusive), Data: data}
}

// EncodeTurnout throws a turnout or other solenoid article.
//
// The data byte follows the universal handheld 55015: its display shows the
// right-hand key as "branch" and the left-hand one as "straight", and at the
// layout on 2026-12-13 the right-hand key sent 00, the left-hand one 01.
// Until then this application read it the other way round, as did the
// earlier protocol notes (00 = straight). Which way a real turnout then
// moves depends on how its drive is wired; that is what the "invert"
// setting of a track plan tile is for.
func EncodeTurnout(addr int, branch bool) bus.Frame {
	data := byte(dataStraight)
	if branch {
		data = dataBranch
	}
	return bus.Frame{Cmd: CmdTurnout, Adr: byte(addr), Data: data}
}

// MaxDeviceID is the number of addressable participants on the LGB bus, and
// the range accepted for the 0x15 register.
const MaxDeviceID = 7

// EncodeDeviceID writes the interface's 0x15 register.
//
// The interface stores whatever a 0x15 telegram carries, keeps it across a
// power cut and reports it back after every connect, starting from FF FF.
// It was taken for the interface's bus ID, without which the lock would not
// work (2026-11-03). Measured again on 2026-12-14, the lock held with FF FF
// just as with 03 03, before and after a power cut; what the register is
// for is unknown. Both bytes carry the value, as they always did here.
func EncodeDeviceID(id int) bus.Frame {
	b := byte(id) & 0x7F
	return bus.Frame{Cmd: CmdDeviceID, Adr: b, Data: b}
}

// DecodeDeviceID reads the 0x15 report. ok is false while it is FF FF.
func DecodeDeviceID(f bus.Frame) (id int, ok bool) {
	if f.Adr == 0xFF && f.Data == 0xFF {
		return 0, false
	}
	// The data byte is the one that carried the ID in every working
	// combination, so it is the one reported.
	return int(f.Data), true
}

// AuthAnswer is what a genuine 55060 answers to the challenge c in a
// 10 c 00 telegram. Measured at the layout on 2026-12-13 with eight
// challenges including 00 and FF: all eight answers matched.
//
// The answer used to be read as "firmware v4.0"; that was only the answer to
// the fixed challenge CB this application sent at the time.
func AuthAnswer(c byte) byte {
	return ((c + 1) ^ 0xB2) - 0x56
}

// EncodeAuthQuery asks the interface to prove it is a 55060.
func EncodeAuthQuery(c byte) bus.Frame {
	return bus.Frame{Cmd: CmdAuthQ, Adr: c, Data: 0x00}
}

// EncodeRelease hands a loco back, the same telegram a handheld sends once
// its regulator has been at standstill for a few seconds.
func EncodeRelease(addr int) bus.Frame {
	return bus.Frame{Cmd: CmdStatus, Adr: byte(addr) & 0x7F, Data: 0x01}
}

// DecodeDriveData splits the data byte of a driving telegram.
func DecodeDriveData(data byte) (step int, forward, emergency bool) {
	forward = data&dirForward != 0
	raw := data & 0x0F
	switch {
	case raw == 0x00:
		return 0, forward, false
	case raw == dataEStop:
		return 0, forward, true
	default:
		return int(raw) - 1, forward, false
	}
}
