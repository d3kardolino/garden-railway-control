package bus

import (
	"context"
	"sync"
	"testing"
	"time"
)

type recorder struct {
	mu     sync.Mutex
	frames []Frame
	times  []time.Time
}

func (r *recorder) write(b []byte) error {
	f, _ := Decode(b)
	r.mu.Lock()
	r.frames = append(r.frames, f)
	r.times = append(r.times, time.Now())
	r.mu.Unlock()
	return nil
}

func (r *recorder) snapshot() []Frame {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Frame(nil), r.frames...)
}

func runScheduler(t *testing.T, gap time.Duration) (*Scheduler, *recorder, func()) {
	t.Helper()
	r := &recorder{}
	s := NewScheduler(r.write, nil, gap)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	return s, r, func() { cancel(); <-done }
}

func waitFor(t *testing.T, r *recorder, n int) []Frame {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got := r.snapshot(); len(got) >= n {
			return got
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("nur %d von %d Telegrammen gesendet", len(r.snapshot()), n)
	return nil
}

func TestSchedulerRepeatsStop(t *testing.T) {
	s, r, stop := runScheduler(t, time.Millisecond)
	defer stop()
	s.Enqueue(Job{Frame: Frame{0x01, 0x05, 0x20}, Prio: PrioEmergency, Repeats: 3})
	got := waitFor(t, r, 3)
	if len(got) != 3 {
		t.Fatalf("Halt %d mal gesendet, erwartet 3", len(got))
	}
}

func TestSchedulerKeepsMinimumGap(t *testing.T) {
	gap := 20 * time.Millisecond
	s, r, stop := runScheduler(t, gap)
	defer stop()
	for i := 0; i < 3; i++ {
		s.Enqueue(Job{Frame: Frame{0x01, byte(i), 0x22}, Prio: PrioDrive})
	}
	waitFor(t, r, 3)
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 1; i < len(r.times); i++ {
		if d := r.times[i].Sub(r.times[i-1]); d < gap-5*time.Millisecond {
			t.Fatalf("Abstand %v unter dem Minimum %v", d, gap)
		}
	}
}

func TestSchedulerCoalescesByKey(t *testing.T) {
	// Nothing is drained while the writer sleeps on the first job, so the
	// regulator updates behind it must collapse into one.
	s, r, stop := runScheduler(t, 40*time.Millisecond)
	defer stop()
	s.Enqueue(Job{Frame: Frame{0x09, 0x09, 0x09}, Prio: PrioDrive}) // occupies the writer
	time.Sleep(5 * time.Millisecond)
	for step := byte(0x22); step <= 0x2F; step++ {
		s.Enqueue(Job{Frame: Frame{0x01, 0x05, step}, Prio: PrioDrive, Key: "loco5"})
	}
	if n := s.Pending(); n != 1 {
		t.Fatalf("%d Fahrbefehle in der Warteschlange, erwartet 1", n)
	}
	got := waitFor(t, r, 2)
	if got[1].Data != 0x2F {
		t.Fatalf("gesendet %s, erwartet die letzte Fahrstufe 2F", got[1])
	}
}

func TestEmergencyOvertakesAndPurges(t *testing.T) {
	s, r, stop := runScheduler(t, 40*time.Millisecond)
	defer stop()
	s.Enqueue(Job{Frame: Frame{0x09, 0x09, 0x09}, Prio: PrioQuery}) // occupies the writer
	time.Sleep(5 * time.Millisecond)
	s.Enqueue(Job{Frame: Frame{0x01, 0x05, 0x2F}, Prio: PrioDrive})
	s.Enqueue(Job{Frame: Frame{0x02, 0x85, 0x11}, Prio: PrioFunction})
	s.Enqueue(Job{Frame: Frame{0x01, 0x05, 0x21}, Prio: PrioEmergency, Repeats: 2})

	got := waitFor(t, r, 3)
	if got[1].Data != 0x21 || got[2].Data != 0x21 {
		t.Fatalf("Nothalt kam nicht zuerst: %v", got)
	}
	for _, f := range got {
		if f.Data == 0x2F {
			t.Fatal("verworfener Fahrbefehl wurde trotzdem gesendet")
		}
	}
}
