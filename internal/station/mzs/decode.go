package mzs

import (
	"fmt"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station"
)

// Decode translates a telegram into a domain event and a German description
// for the bus log.
func (d *Driver) Decode(dir bus.Direction, f bus.Frame) station.Event {
	return Decode(dir, f)
}

// Decode is the package-level decoder, also used by tests and by the log
// when no driver is connected.
func Decode(dir bus.Direction, f bus.Frame) station.Event {
	ev := station.Event{Frame: f, Kind: station.EventUnknown, Transparent: f.Transparent()}

	// Only the direction tells us who sent a loco telegram. Bit 7 does not:
	// in exclusive mode this application sends without it too, exactly like a
	// handheld. Measured on 2026-11-03: the 55060 never echoes telegrams the
	// PC sent, so everything received is somebody else's.
	switch f.Cmd {
	case CmdDrive, CmdFunction, CmdStatus:
		ev.FromHandheld = dir == bus.DirRX
	}

	switch f.Cmd {
	case CmdDrive:
		step, forward, emergency := DecodeDriveData(f.Data)
		ev.Kind = station.EventDrive
		ev.LocoAddr = f.LocoAddr()
		ev.Step = step
		ev.Forward = forward
		ev.Emergency = emergency
		ev.Text = fmt.Sprintf("Lok %d %s %s%s", ev.LocoAddr,
			describeSpeed(step, emergency), describeDir(forward), describeLock(f))

	case CmdFunction:
		ev.Kind = station.EventFunction
		ev.LocoAddr = f.LocoAddr()
		ev.HasFunction = true
		if f.Data == 0x80 {
			ev.Function = station.FuncLight
			ev.Text = fmt.Sprintf("Lok %d Licht umschalten", ev.LocoAddr)
		} else if f.Data >= 0x11 && f.Data <= 0x18 {
			n := int(f.Data - 0x10)
			ev.Function = station.F(n)
			ev.Text = fmt.Sprintf("Lok %d F%d umschalten", ev.LocoAddr, n)
		} else {
			ev.HasFunction = false
			ev.Kind = station.EventUnknown
			ev.Text = fmt.Sprintf("Lok %d unbekannter Funktionscode %02X", ev.LocoAddr, f.Data)
		}

	case CmdTurnout:
		ev.Kind = station.EventTurnout
		ev.TurnoutAddr = int(f.Adr)
		ev.Branch = f.Data&0x01 == dataBranch
		lage := "gerade"
		if ev.Branch {
			lage = "Abzweig"
		}
		ev.Text = fmt.Sprintf("Weiche %d %s", ev.TurnoutAddr, lage)

	case CmdStatus:
		ev.LocoAddr = f.LocoAddr()
		switch f.Data {
		case 0x01:
			ev.Kind = station.EventRelease
			ev.Text = fmt.Sprintf("Lok %d freigegeben", ev.LocoAddr)
		default:
			ev.Kind = station.EventOccupied
			ev.Forward = f.Data&dirForward != 0
			ev.Text = fmt.Sprintf("Lok %d belegt %s", ev.LocoAddr, describeDir(ev.Forward))
		}

	case CmdPower:
		switch f.Data {
		case dataGo:
			ev.Kind = station.EventTrackPower
			ev.PowerOn = true
			ev.Text = "Zentrale: Fahrbetrieb (Go)"
		case dataStop:
			ev.Kind = station.EventTrackPower
			ev.Text = "Zentrale: Stop"
		default:
			ev.Kind = station.EventInfo
			ev.Text = fmt.Sprintf("Zentrale: Betriebszustand %02X", f.Data)
		}

	case CmdAuthQ:
		ev.Kind = station.EventAuthQuery
		ev.Challenge = int(f.Adr)
		ev.Expected = int(AuthAnswer(f.Adr))
		ev.Text = fmt.Sprintf("Echtheitsprüfung: Herausforderung %02X, erwartet %02X", f.Adr, ev.Expected)
	case CmdAuthR:
		// Whether the answer is right depends on the challenge sent before;
		// the state layer pairs the two.
		ev.Kind = station.EventAuthAnswer
		ev.Answer = int(f.Data)
		ev.Text = fmt.Sprintf("Echtheitsprüfung: Antwort %02X", f.Data)
	case CmdHardwareQ:
		ev.Kind = station.EventInfo
		ev.Text = "Hardware-Abfrage"
	case CmdHardwareR:
		ev.Kind = station.EventInfo
		ev.Text = fmt.Sprintf("Hardware-Revision %02X", f.Data)
	case CmdDeviceID:
		ev.Kind = station.EventDeviceID
		if id, ok := DecodeDeviceID(f); ok {
			ev.DeviceID = id
			ev.DeviceIDSet = true
			ev.Text = fmt.Sprintf("Interface meldet Speicher 0x15: %d", id)
		} else {
			ev.Text = "Interface meldet Speicher 0x15: leer (FF FF)"
		}

	case CmdPMode:
		ev.Kind = station.EventInfo
		ev.Text = fmt.Sprintf("0x14 mit %02X %02X (ohne erkennbare Wirkung)", f.Adr, f.Data)
	case CmdConfig:
		ev.Kind = station.EventInfo
		ev.Text = "0x16 (ohne erkennbare Wirkung)"
	default:
		ev.Text = fmt.Sprintf("Unbekannter Befehl %02X", f.Cmd)
	}
	return ev
}

func describeSpeed(step int, emergency bool) string {
	switch {
	case emergency:
		return "Nothalt"
	case step == 0:
		return "Halt"
	default:
		return fmt.Sprintf("Fahrstufe %d", step)
	}
}

func describeDir(forward bool) string {
	if forward {
		return "vorwärts"
	}
	return "rückwärts"
}

func describeLock(f bus.Frame) string {
	if f.Transparent() {
		return " (transparent)"
	}
	return " (exklusiv)"
}
