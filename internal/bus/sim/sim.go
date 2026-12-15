// Package sim provides a virtual LGB 55060 PC interface so the whole stack
// above the serial port can be built and tested without the layout.
package sim

import (
	"io"
	"math/rand"
	"sync"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/station/mzs"
)

// Options configures the virtual interface.
type Options struct {
	// EchoCommands makes the interface report telegrams sent by the PC back
	// to the PC. The real 55060 is a bus listener, and whether it echoes our
	// own traffic is one of the points still to be confirmed on hardware, so
	// this is a switch rather than an assumption.
	EchoCommands bool

	// HandyLocos are the addresses a virtual universal handheld will grab now
	// and then, to exercise the ownership logic.
	HandyLocos []int

	// HandyInterval is the pause between those virtual handheld sessions.
	HandyInterval time.Duration

	Rand *rand.Rand
}

// Interface is a bus.Transport that behaves like the 55060.
type Interface struct {
	opt Options

	mu     sync.Mutex
	out    []byte
	closed bool
	parser bus.Parser

	// exclusive tracks locos the PC has locked (address bit 7 clear). The
	// virtual handheld respects the lock, just like the real one.
	exclusive map[int]time.Time

	// powerOn is the Go/Stop state. Measured on hardware: the central
	// confirms a 0x07 telegram only when it actually changes the state.
	powerOn    bool
	powerKnown bool

	// deviceID mirrors the interface's ID register, which starts out unset
	// (0xFF) and keeps whatever a 0x15 telegram writes into it.
	deviceID byte

	stop chan struct{}
	once sync.Once
}

// New starts a virtual interface.
func New(opt Options) *Interface {
	if opt.HandyInterval <= 0 {
		opt.HandyInterval = 15 * time.Second
	}
	if opt.Rand == nil {
		opt.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	s := &Interface{
		opt:       opt,
		exclusive: map[int]time.Time{},
		deviceID:  0xFF,
		stop:      make(chan struct{}),
	}
	if len(opt.HandyLocos) > 0 {
		go s.handyLoop()
	}
	return s
}

// Read delivers bus traffic to the PC. Like a serial port with a read
// timeout, it returns (0, nil) when the line is simply idle.
func (s *Interface) Read(p []byte) (int, error) {
	deadline := time.Now().Add(50 * time.Millisecond)
	for {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return 0, io.EOF
		}
		if len(s.out) > 0 {
			n := copy(p, s.out)
			s.out = s.out[n:]
			s.mu.Unlock()
			return n, nil
		}
		s.mu.Unlock()
		if time.Now().After(deadline) {
			return 0, nil
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// Write accepts telegrams from the PC.
func (s *Interface) Write(p []byte) (int, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return 0, io.ErrClosedPipe
	}
	frames := s.parser.Feed(p)
	s.mu.Unlock()

	for _, f := range frames {
		s.handle(f)
	}
	return len(p), nil
}

// Close shuts the virtual interface down.
func (s *Interface) Close() error {
	s.once.Do(func() { close(s.stop) })
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

func (s *Interface) push(f bus.Frame) {
	s.mu.Lock()
	if !s.closed {
		s.out = append(s.out, f.Bytes()...)
	}
	s.mu.Unlock()
}

func (s *Interface) handle(f bus.Frame) {
	switch f.Cmd {
	case 0x07: // Go (0x81) / Stop (0x80), confirmed only on a real change
		on := f.Data == 0x81
		s.mu.Lock()
		changed := !s.powerKnown || s.powerOn != on
		s.powerOn, s.powerKnown = on, true
		s.mu.Unlock()
		if changed {
			s.push(f)
		}
	case 0x10: // authenticity check, answered like a genuine 55060
		s.push(bus.Frame{Cmd: 0x11, Adr: 0x00, Data: mzs.AuthAnswer(f.Adr)})
	case 0x12: // hardware query, followed by the unsolicited ID report
		s.push(bus.Frame{Cmd: 0x13, Adr: 0x00, Data: 0x20})
		s.mu.Lock()
		id := s.deviceID
		s.mu.Unlock()
		s.push(bus.Frame{Cmd: 0x15, Adr: id, Data: id})
	case 0x15: // ID register: stores whatever it is given, answers nothing
		s.mu.Lock()
		s.deviceID = f.Data
		s.mu.Unlock()
	case 0x14, 0x16: // P mode / interface configuration are acknowledged as-is
		s.push(f)
	case 0x01:
		if !f.Transparent() {
			s.mu.Lock()
			s.exclusive[f.LocoAddr()] = time.Now()
			s.mu.Unlock()
		}
		s.echo(f)
	case 0x06:
		if f.Data == 0x01 {
			s.mu.Lock()
			delete(s.exclusive, f.LocoAddr())
			s.mu.Unlock()
		}
		s.echo(f)
	default:
		s.echo(f)
	}
}

func (s *Interface) echo(f bus.Frame) {
	if s.opt.EchoCommands {
		s.push(f)
	}
}

func (s *Interface) lockedByPC(addr int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.exclusive[addr]
	return ok && time.Since(t) < 30*time.Second
}

// handyLoop imitates a universal handheld: it grabs a loco, accelerates,
// slows down and finally releases it with 06 <lok> 01, all with address
// bit 7 clear, exactly as the real handhelds appear on the bus.
func (s *Interface) handyLoop() {
	for {
		select {
		case <-s.stop:
			return
		case <-time.After(s.opt.HandyInterval):
		}

		addr := s.opt.HandyLocos[s.opt.Rand.Intn(len(s.opt.HandyLocos))]
		if s.lockedByPC(addr) {
			continue
		}
		forward := s.opt.Rand.Intn(2) == 0
		dir := byte(0x00)
		if forward {
			dir = 0x20
		}
		steps := []byte{0x02, 0x04, 0x07, 0x07, 0x04, 0x00}
		for _, st := range steps {
			if s.lockedByPC(addr) {
				break
			}
			s.push(bus.Frame{Cmd: 0x01, Adr: byte(addr), Data: dir | st})
			select {
			case <-s.stop:
				return
			case <-time.After(700 * time.Millisecond):
			}
		}
		// The handheld releases the loco after a few seconds at standstill.
		select {
		case <-s.stop:
			return
		case <-time.After(4500 * time.Millisecond):
		}
		s.push(bus.Frame{Cmd: 0x06, Adr: byte(addr), Data: 0x01})
	}
}
