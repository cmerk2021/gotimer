// Package timer contains pure countdown and stopwatch state machines.
// It has no UI dependencies and uses an injectable clock for testing.
package timer

import "time"

// Clock returns the current time. time.Now carries a monotonic reading,
// so durations computed with Sub are immune to wall-clock changes.
type Clock func() time.Time

// State of a countdown or stopwatch.
type State int

const (
	Idle State = iota
	Running
	Paused
	Finished
)

func (s State) String() string {
	return [...]string{"idle", "running", "paused", "finished"}[s]
}

// Countdown counts down from a duration toward zero using an end deadline.
type Countdown struct {
	clock     Clock
	duration  time.Duration
	state     State
	end       time.Time     // valid while Running
	remaining time.Duration // valid while Paused/Idle/Finished
}

// NewCountdown creates a countdown; clock may be nil (time.Now).
func NewCountdown(clock Clock) *Countdown {
	if clock == nil {
		clock = time.Now
	}
	return &Countdown{clock: clock}
}

// SetDuration sets the duration; only effective while idle.
func (c *Countdown) SetDuration(d time.Duration) {
	if c.state != Idle {
		return
	}
	if d < 0 {
		d = 0
	}
	c.duration, c.remaining = d, d
}

func (c *Countdown) Duration() time.Duration { return c.duration }

// State returns the state, transitioning to Finished if the deadline passed.
func (c *Countdown) State() State {
	c.Remaining()
	return c.state
}

// Start starts from idle or resumes from paused. Returns false if not possible
// (zero duration, already running or finished).
func (c *Countdown) Start() bool {
	switch c.state {
	case Idle, Paused:
		if c.remaining <= 0 {
			return false
		}
		c.end = c.clock().Add(c.remaining)
		c.state = Running
		return true
	}
	return false
}

// Pause pauses a running countdown.
func (c *Countdown) Pause() {
	if c.State() != Running {
		return
	}
	c.remaining = c.end.Sub(c.clock())
	c.state = Paused
}

// Reset returns to idle with the configured duration.
func (c *Countdown) Reset() {
	c.state = Idle
	c.remaining = c.duration
}

// Poll returns the time left and reports whether this call is the one that
// moved the countdown from Running to Finished (true exactly once per run).
func (c *Countdown) Poll() (remaining time.Duration, justFinished bool) {
	was := c.state
	r := c.Remaining()
	return r, was == Running && c.state == Finished
}

// Remaining returns the time left, finishing the countdown if it hits zero.
func (c *Countdown) Remaining() time.Duration {
	if c.state == Running {
		r := c.end.Sub(c.clock())
		if r <= 0 {
			c.state = Finished
			c.remaining = 0
			return 0
		}
		return r
	}
	return c.remaining
}

// Lap is a single stopwatch lap.
type Lap struct {
	Number int
	Split  time.Duration
	Total  time.Duration
}

// Stopwatch measures elapsed time with pause/resume and laps.
type Stopwatch struct {
	clock   Clock
	state   State
	started time.Time     // start of current running segment
	acc     time.Duration // accumulated from previous segments
	laps    []Lap
}

func NewStopwatch(clock Clock) *Stopwatch {
	if clock == nil {
		clock = time.Now
	}
	return &Stopwatch{clock: clock}
}

func (s *Stopwatch) State() State { return s.state }

func (s *Stopwatch) Start() {
	if s.state == Running {
		return
	}
	s.started = s.clock()
	s.state = Running
}

func (s *Stopwatch) Pause() {
	if s.state != Running {
		return
	}
	s.acc += s.clock().Sub(s.started)
	s.state = Paused
}

func (s *Stopwatch) Reset() {
	s.state = Idle
	s.acc = 0
	s.laps = nil
}

func (s *Stopwatch) Elapsed() time.Duration {
	if s.state == Running {
		return s.acc + s.clock().Sub(s.started)
	}
	return s.acc
}

// Lap records a lap (only while running) and returns it.
func (s *Stopwatch) Lap() (Lap, bool) {
	if s.state != Running {
		return Lap{}, false
	}
	total := s.Elapsed()
	var prev time.Duration
	if n := len(s.laps); n > 0 {
		prev = s.laps[n-1].Total
	}
	l := Lap{Number: len(s.laps) + 1, Split: total - prev, Total: total}
	s.laps = append(s.laps, l)
	return l, true
}

// Laps returns laps newest first.
func (s *Stopwatch) Laps() []Lap {
	out := make([]Lap, len(s.laps))
	for i, l := range s.laps {
		out[len(s.laps)-1-i] = l
	}
	return out
}
