package bus

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// Transport is the byte pipe to the command station. The real implementation
// is a serial port; the simulator provides the same interface so everything
// above this line can be developed and tested without hardware.
type Transport interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Close() error
}

// PortInfo describes one serial port offered on the setup page.
type PortInfo struct {
	Name         string `json:"name"`
	IsUSB        bool   `json:"isUsb"`
	VID          string `json:"vid,omitempty"`
	PID          string `json:"pid,omitempty"`
	SerialNumber string `json:"serialNumber,omitempty"`
	Product      string `json:"product,omitempty"`
}

// Label is what the setup page shows in the port list.
func (p PortInfo) Label() string {
	switch {
	case p.Product != "":
		return fmt.Sprintf("%s (%s)", p.Product, p.Name)
	case p.VID != "":
		return fmt.Sprintf("%s:%s (%s)", p.VID, p.PID, p.Name)
	default:
		return p.Name
	}
}

// ListPorts enumerates serial ports. On macOS the callout devices (/dev/cu.*)
// are the ones to use; the matching /dev/tty.* entries block on open until
// carrier detect and are filtered out.
func ListPorts() ([]PortInfo, error) {
	details, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	out := make([]PortInfo, 0, len(details))
	for _, d := range details {
		if strings.HasPrefix(d.Name, "/dev/tty.") {
			continue
		}
		out = append(out, PortInfo{
			Name:         d.Name,
			IsUSB:        d.IsUSB,
			VID:          d.VID,
			PID:          d.PID,
			SerialNumber: d.SerialNumber,
			Product:      d.Product,
		})
	}
	return out, nil
}

// PortPreference remembers a port by its USB identity rather than by its
// device path, because that path changes between reboots and USB sockets on
// macOS. The stored name is only a fallback.
type PortPreference struct {
	Name         string `json:"name"`
	VID          string `json:"vid,omitempty"`
	PID          string `json:"pid,omitempty"`
	SerialNumber string `json:"serialNumber,omitempty"`
}

// Resolve picks the device path to open for this preference.
func (pref PortPreference) Resolve() (string, error) {
	ports, err := ListPorts()
	if err != nil {
		return pref.Name, err
	}
	if pref.SerialNumber != "" {
		for _, p := range ports {
			if p.SerialNumber == pref.SerialNumber {
				return p.Name, nil
			}
		}
	}
	if pref.VID != "" && pref.PID != "" {
		for _, p := range ports {
			if strings.EqualFold(p.VID, pref.VID) && strings.EqualFold(p.PID, pref.PID) {
				return p.Name, nil
			}
		}
	}
	for _, p := range ports {
		if p.Name == pref.Name {
			return p.Name, nil
		}
	}
	if pref.Name == "" {
		return "", fmt.Errorf("kein serieller Port ausgewählt")
	}
	return "", fmt.Errorf("serieller Port %q nicht gefunden", pref.Name)
}

// OpenSerial opens the interface with the parameters the 55060 requires:
// 9600 baud, 8 data bits, no parity, one stop bit, no flow control.
func OpenSerial(name string, baud int) (Transport, error) {
	if baud <= 0 {
		baud = 9600
	}
	p, err := serial.Open(name, &serial.Mode{
		BaudRate: baud,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	})
	if err != nil {
		return nil, explainOpenError(name, err)
	}
	// A short read timeout turns Read into a poll, which lets the link layer
	// notice silence on the line and flush a lone pending telegram.
	if err := p.SetReadTimeout(50 * time.Millisecond); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

// explainOpenError turns the operating system's terse refusal into
// something the operator can act on. "Permission denied" on a serial port
// is almost always one thing on Linux — the user is not in the group that
// owns the device — and nobody should have to search the web for that.
func explainOpenError(name string, err error) error {
	var pe *serial.PortError
	switch {
	case errors.As(err, &pe) && pe.Code() == serial.PermissionDenied,
		errors.Is(err, os.ErrPermission):
		if runtime.GOOS == "linux" {
			return fmt.Errorf("kein Zugriff auf %s. Unter Linux gehört der Port der "+
				"Gruppe dialout: »sudo usermod -aG dialout $USER«, danach einmal ab- "+
				"und wieder anmelden (%w)", name, err)
		}
		return fmt.Errorf("kein Zugriff auf %s (%w)", name, err)

	case errors.As(err, &pe) && pe.Code() == serial.PortBusy:
		return fmt.Errorf("%s ist belegt — läuft die App schon ein zweites Mal? (%w)",
			name, err)
	}
	return err
}
