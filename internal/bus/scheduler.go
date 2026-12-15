package bus

import (
	"context"
	"sync"
	"time"
)

// Priority orders the outgoing queue. A telegram takes about 4.2 ms on the
// wire at 9600 baud, but the central needs breathing room between them, so the
// line is a scarce resource and ordering matters.
type Priority int

const (
	// PrioEmergency is for stop and emergency stop. Nothing overtakes it.
	PrioEmergency Priority = iota
	PrioDrive
	PrioTurnout
	PrioFunction
	PrioQuery
	numPriorities
)

func (p Priority) String() string {
	switch p {
	case PrioEmergency:
		return "nothalt"
	case PrioDrive:
		return "fahren"
	case PrioTurnout:
		return "weiche"
	case PrioFunction:
		return "funktion"
	default:
		return "abfrage"
	}
}

// Job is one telegram waiting for the line.
type Job struct {
	Frame   Frame
	Prio    Priority
	Repeats int // number of times to put it on the wire; 0 and 1 both mean once

	// Key, when set, collapses this job with an already queued job carrying
	// the same key. A regulator dragged across the screen thus leaves at most
	// one pending telegram per loco instead of a backlog the central would
	// chew through long after the user let go.
	Key string
}

// Scheduler is the single writer to the bus. Nothing else may touch the port:
// every command from HTTP handlers, websocket clients and internal timers goes
// through this queue so that pacing and priority hold globally.
type Scheduler struct {
	minGap time.Duration

	mu     sync.Mutex
	queues [numPriorities][]Job
	wake   chan struct{}

	write func([]byte) error
	sent  func(Frame)
}

// NewScheduler builds a scheduler. write puts bytes on the wire, sent (may be
// nil) is notified after each successful write for the bus log. minGap is the
// pause kept after every telegram.
func NewScheduler(write func([]byte) error, sent func(Frame), minGap time.Duration) *Scheduler {
	if minGap <= 0 {
		minGap = 30 * time.Millisecond
	}
	return &Scheduler{
		minGap: minGap,
		wake:   make(chan struct{}, 1),
		write:  write,
		sent:   sent,
	}
}

// Enqueue adds a job, collapsing it with a queued job of the same key.
func (s *Scheduler) Enqueue(j Job) {
	if j.Repeats < 1 {
		j.Repeats = 1
	}
	s.mu.Lock()
	if j.Prio == PrioEmergency {
		// A stop invalidates everything still waiting to be driven, switched
		// or toggled: those telegrams were written for a world in which the
		// train was still moving.
		s.queues[PrioDrive] = nil
		s.queues[PrioFunction] = nil
		s.queues[PrioQuery] = nil
	}
	replaced := false
	if j.Key != "" {
		q := s.queues[j.Prio]
		for i := range q {
			if q[i].Key == j.Key {
				q[i] = j
				replaced = true
				break
			}
		}
	}
	if !replaced {
		s.queues[j.Prio] = append(s.queues[j.Prio], j)
	}
	s.mu.Unlock()

	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Pending reports how many jobs are waiting across all priorities.
func (s *Scheduler) Pending() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for i := range s.queues {
		n += len(s.queues[i])
	}
	return n
}

// Clear drops everything still queued, e.g. when the port goes away.
func (s *Scheduler) Clear() {
	s.mu.Lock()
	for i := range s.queues {
		s.queues[i] = nil
	}
	s.mu.Unlock()
}

func (s *Scheduler) pop() (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.queues {
		if len(s.queues[i]) > 0 {
			j := s.queues[i][0]
			s.queues[i] = s.queues[i][1:]
			return j, true
		}
	}
	return Job{}, false
}

// Run drives the queue until the context is cancelled. It is the only
// goroutine allowed to call write.
func (s *Scheduler) Run(ctx context.Context) {
	for {
		j, ok := s.pop()
		if !ok {
			select {
			case <-ctx.Done():
				return
			case <-s.wake:
				continue
			}
		}
		for i := 0; i < j.Repeats; i++ {
			if err := s.write(j.Frame.Bytes()); err != nil {
				// The link layer notices the broken port and reconnects; the
				// job is dropped rather than retried, because a stale driving
				// command is worse than none.
				break
			}
			if s.sent != nil {
				s.sent(j.Frame)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.minGap):
			}
		}
	}
}
