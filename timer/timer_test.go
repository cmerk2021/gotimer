package timer

import (
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (f *fakeClock) now() time.Time      { return f.t }
func (f *fakeClock) adv(d time.Duration) { f.t = f.t.Add(d) }
func newFake() *fakeClock                { return &fakeClock{t: time.Unix(1000, 0)} }

func TestCountdownLifecycle(t *testing.T) {
	fc := newFake()
	c := NewCountdown(fc.now)
	if c.Start() {
		t.Fatal("started at zero")
	}
	c.SetDuration(5 * time.Second)
	if !c.Start() || c.State() != Running {
		t.Fatal("not running")
	}
	fc.adv(2 * time.Second)
	if r := c.Remaining(); r != 3*time.Second {
		t.Fatalf("remaining %v", r)
	}
	c.Pause()
	fc.adv(time.Hour)
	if r := c.Remaining(); r != 3*time.Second || c.State() != Paused {
		t.Fatalf("paused remaining %v", r)
	}
	c.Start()
	fc.adv(2500 * time.Millisecond)
	if r := c.Remaining(); r != 500*time.Millisecond {
		t.Fatalf("resumed remaining %v", r)
	}
	fc.adv(time.Second)
	if c.State() != Finished || c.Remaining() != 0 {
		t.Fatal("not finished")
	}
	if c.Start() {
		t.Fatal("restart from finished")
	}
	c.Reset()
	if c.State() != Idle || c.Remaining() != 5*time.Second {
		t.Fatal("reset failed")
	}
}

func TestCountdownPollFinishesOnce(t *testing.T) {
	fc := newFake()
	c := NewCountdown(fc.now)
	c.SetDuration(time.Second)
	c.Start()
	if _, f := c.Poll(); f {
		t.Fatal("finished early")
	}
	fc.adv(2 * time.Second)
	if r, f := c.Poll(); !f || r != 0 {
		t.Fatal("finish not reported")
	}
	if _, f := c.Poll(); f {
		t.Fatal("finish reported twice")
	}
}

func TestStopwatchPauseAndLaps(t *testing.T) {
	fc := newFake()
	s := NewStopwatch(fc.now)
	if _, ok := s.Lap(); ok {
		t.Fatal("lap while idle")
	}
	s.Start()
	fc.adv(1 * time.Second)
	s.Lap()
	fc.adv(2 * time.Second)
	s.Pause()
	fc.adv(10 * time.Second)
	if e := s.Elapsed(); e != 3*time.Second {
		t.Fatalf("elapsed %v", e)
	}
	if _, ok := s.Lap(); ok {
		t.Fatal("lap while paused")
	}
	s.Start()
	fc.adv(500 * time.Millisecond)
	l, _ := s.Lap()
	if l.Number != 2 || l.Split != 2500*time.Millisecond || l.Total != 3500*time.Millisecond {
		t.Fatalf("lap %+v", l)
	}
	laps := s.Laps()
	if len(laps) != 2 || laps[0].Number != 2 || laps[1].Number != 1 {
		t.Fatalf("order %+v", laps)
	}
	s.Reset()
	if s.Elapsed() != 0 || len(s.Laps()) != 0 {
		t.Fatal("reset failed")
	}
}
