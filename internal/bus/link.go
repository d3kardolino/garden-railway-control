package bus

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Direction marks which way a telegram travelled, for the bus log.
type Direction string

const (
	DirTX Direction = "tx"
	DirRX Direction = "rx"
)

// Status is the live connection state shown on the setup and debug pages.
type Status struct {
	Connected bool      `json:"connected"`
	Port      string    `json:"port"`
	Baud      int       `json:"baud"`
	Simulated bool      `json:"simulated"`
	Error     string    `json:"error,omitempty"`
	Since     time.Time `json:"since"`
	Dropped   int       `json:"droppedBytes"`
}

// LinkOptions configures a Link.
type LinkOptions struct {
	// Open establishes a fresh transport. It is called again after every
	// connection loss, so it must re-resolve the device path.
	Open func() (Transport, error)

	// Describe the connection for the UI.
	PortLabel string
	Baud      int
	Simulated bool

	MinGap        time.Duration
	ReconnectWait time.Duration

	OnFrame  func(Direction, Frame)
	OnStatus func(Status)

	// OnConnect runs after a transport is established, before any other
	// traffic, and is where the driver sends its first queries.
	OnConnect func()
}

// Link owns the transport: it reconnects, feeds the parser, and hosts the one
// scheduler that is allowed to write.
type Link struct {
	opt   LinkOptions
	sched *Scheduler

	mu     sync.Mutex
	tp     Transport
	status Status
	parser Parser
}

// NewLink wires a transport factory to a scheduler.
func NewLink(opt LinkOptions) *Link {
	if opt.ReconnectWait <= 0 {
		opt.ReconnectWait = 2 * time.Second
	}
	l := &Link{opt: opt}
	l.status = Status{Port: opt.PortLabel, Baud: opt.Baud, Simulated: opt.Simulated}
	l.sched = NewScheduler(l.writeBytes, func(f Frame) {
		if opt.OnFrame != nil {
			opt.OnFrame(DirTX, f)
		}
	}, opt.MinGap)
	return l
}

// SetOnConnect installs the callback run after every successful connect.
// The driver is built around the link, so it can only be registered here.
func (l *Link) SetOnConnect(fn func()) {
	l.mu.Lock()
	l.opt.OnConnect = fn
	l.mu.Unlock()
}

// Send queues a telegram. It never blocks on the wire.
func (l *Link) Send(j Job) { l.sched.Enqueue(j) }

// Status returns a snapshot of the connection state.
func (l *Link) Status() Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.status
	s.Dropped = l.parser.Dropped
	return s
}

var errNotConnected = errors.New("nicht verbunden")

func (l *Link) writeBytes(b []byte) error {
	l.mu.Lock()
	tp := l.tp
	l.mu.Unlock()
	if tp == nil {
		return errNotConnected
	}
	_, err := tp.Write(b)
	return err
}

func (l *Link) setStatus(mutate func(*Status)) {
	l.mu.Lock()
	mutate(&l.status)
	s := l.status
	s.Dropped = l.parser.Dropped
	l.mu.Unlock()
	if l.opt.OnStatus != nil {
		l.opt.OnStatus(s)
	}
}

// Run keeps the link up until the context is cancelled.
func (l *Link) Run(ctx context.Context) {
	for ctx.Err() == nil {
		tp, err := l.opt.Open()
		if err != nil {
			l.setStatus(func(s *Status) {
				s.Connected = false
				s.Error = err.Error()
			})
			select {
			case <-ctx.Done():
				return
			case <-time.After(l.opt.ReconnectWait):
			}
			continue
		}

		l.mu.Lock()
		l.tp = tp
		l.parser.Reset()
		l.mu.Unlock()
		l.setStatus(func(s *Status) {
			s.Connected = true
			s.Error = ""
			s.Since = time.Now()
		})

		sessionCtx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		wg.Add(1)
		go func() { defer wg.Done(); l.sched.Run(sessionCtx) }()

		l.mu.Lock()
		onConnect := l.opt.OnConnect
		l.mu.Unlock()
		if onConnect != nil {
			onConnect()
		}

		readErr := l.readLoop(sessionCtx)

		cancel()
		wg.Wait()
		l.sched.Clear()
		l.mu.Lock()
		l.tp = nil
		l.mu.Unlock()
		tp.Close()

		msg := ""
		if readErr != nil && ctx.Err() == nil {
			msg = readErr.Error()
		}
		l.setStatus(func(s *Status) {
			s.Connected = false
			s.Error = msg
		})

		select {
		case <-ctx.Done():
			return
		case <-time.After(l.opt.ReconnectWait):
		}
	}
}

func (l *Link) readLoop(ctx context.Context) error {
	buf := make([]byte, 256)
	for ctx.Err() == nil {
		l.mu.Lock()
		tp := l.tp
		l.mu.Unlock()
		if tp == nil {
			return errNotConnected
		}
		n, err := tp.Read(buf)
		if n > 0 {
			l.mu.Lock()
			frames := l.parser.Feed(buf[:n])
			l.mu.Unlock()
			l.emit(frames)
		} else if err == nil {
			// Read timed out: the line is idle, which is a frame boundary.
			l.mu.Lock()
			frames := l.parser.FlushIdle(time.Now())
			l.mu.Unlock()
			l.emit(frames)
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (l *Link) emit(frames []Frame) {
	if l.opt.OnFrame == nil {
		return
	}
	for _, f := range frames {
		l.opt.OnFrame(DirRX, f)
	}
}
