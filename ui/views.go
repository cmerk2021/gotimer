package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"gotimer/settings"
	"gotimer/timer"
)

func newDisplay(size float32) *canvas.Text {
	t := canvas.NewText("", colFg)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Monospace: true}
	t.Alignment = fyne.TextAlignCenter
	return t
}

// FormatHMS formats as HH:MM:SS, rounding up partial seconds (countdown).
func FormatHMS(d time.Duration) string {
	s := int((d + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60)
}

// FormatCS formats as MM:SS.cs, or H:MM:SS.cs past an hour.
func FormatCS(d time.Duration) string {
	cs := int(d / (10 * time.Millisecond))
	h, m, s, c := cs/360000, cs/6000%60, cs/100%60, cs%100
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d.%02d", h, m, s, c)
	}
	return fmt.Sprintf("%02d:%02d.%02d", m, s, c)
}

// Alerts are invoked when a countdown finishes.
type Alerts struct {
	Settings func() settings.Settings
	Sound    func()
	Notify   func(title, body string)
}

func pillButton(label string, icon fyne.Resource, primary bool, f func()) *widget.Button {
	b := widget.NewButtonWithIcon(label, icon, f)
	if primary {
		b.Importance = widget.HighImportance
	}
	return b
}

// Countdown is the countdown view. While idle only the time picker shows;
// once started the picker is replaced by the large running display.
type Countdown struct {
	cd        *timer.Countdown
	display   *canvas.Text
	h, m, s   *DigitField
	picker    fyne.CanvasObject
	startBtn  *widget.Button
	resetBtn  *widget.Button
	controls  *fyne.Container
	alerts    Alerts
	onDurChg  func(h, m, s int)
	flashStop chan struct{}
	Object    fyne.CanvasObject
}

func NewCountdown(st settings.Settings, alerts Alerts, onDurChg func(h, m, s int)) *Countdown {
	c := &Countdown{cd: timer.NewCountdown(nil), display: newDisplay(44), alerts: alerts, onDurChg: onDurChg}
	c.h = NewDigitField(0, 99, st.Hours)
	c.m = NewDigitField(0, 59, st.Minutes)
	c.s = NewDigitField(0, 59, st.Seconds)
	for _, sp := range []*DigitField{c.h, c.m, c.s} {
		sp.OnChanged = func(int) { c.durationChanged() }
	}
	c.picker = container.NewCenter(container.NewHBox(c.h, newColon(), c.m, newColon(), c.s))
	c.startBtn = pillButton("Start", theme.MediaPlayIcon(), true, c.Toggle)
	c.resetBtn = pillButton("Reset", theme.MediaReplayIcon(), false, c.Reset)

	center := container.NewStack(c.picker, container.NewCenter(c.display))
	c.controls = container.NewGridWithColumns(1, c.startBtn)
	c.Object = container.NewBorder(nil, c.controls, nil, nil, center)
	c.durationChanged()
	return c
}

func (c *Countdown) durationChanged() {
	if c.cd.State() != timer.Idle {
		return
	}
	d := time.Duration(c.h.Value())*time.Hour + time.Duration(c.m.Value())*time.Minute + time.Duration(c.s.Value())*time.Second
	c.cd.SetDuration(d)
	c.refreshButtons()
	if c.onDurChg != nil {
		c.onDurChg(c.h.Value(), c.m.Value(), c.s.Value())
	}
}

// Toggle starts/pauses/resumes.
func (c *Countdown) Toggle() {
	c.stopFlash()
	switch c.cd.State() {
	case timer.Running:
		c.cd.Pause()
	case timer.Finished:
		c.Reset()
		return
	default:
		c.cd.Start()
	}
	c.Tick()
	c.refreshButtons()
}

func (c *Countdown) Reset() {
	c.stopFlash()
	c.cd.Reset()
	c.durationChanged()
}

// Tick updates the display; must be called on the Fyne main thread.
func (c *Countdown) Tick() {
	rem, finished := c.cd.Poll()
	if c.cd.State() == timer.Idle {
		return
	}
	txt := FormatHMS(rem)
	if c.display.Text != txt {
		c.display.Text = txt
		c.display.Refresh()
	}
	if finished {
		c.refreshButtons()
		c.fire()
	}
}

func (c *Countdown) refreshButtons() {
	st := c.cd.State()
	if st == timer.Idle {
		c.picker.Show()
		c.display.Hide()
		c.setControls(c.startBtn)
	} else {
		c.picker.Hide()
		c.display.Show()
		c.setControls(c.resetBtn, c.startBtn)
	}
	switch st {
	case timer.Running:
		c.startBtn.SetText("Pause")
		c.startBtn.SetIcon(theme.MediaPauseIcon())
	case timer.Paused:
		c.startBtn.SetText("Resume")
		c.startBtn.SetIcon(theme.MediaPlayIcon())
	case timer.Finished:
		c.startBtn.SetText("Done")
		c.startBtn.SetIcon(theme.ConfirmIcon())
	default:
		c.startBtn.SetText("Start")
		c.startBtn.SetIcon(theme.MediaPlayIcon())
	}
	if st == timer.Idle && c.cd.Duration() == 0 {
		c.startBtn.Disable()
	} else {
		c.startBtn.Enable()
	}
}

// setControls shows the given buttons sharing the full row width.
func (c *Countdown) setControls(btns ...fyne.CanvasObject) {
	if len(c.controls.Objects) == len(btns) {
		return
	}
	c.controls.Objects = btns
	c.controls.Layout = layout.NewGridLayoutWithColumns(len(btns))
	c.controls.Refresh()
}

func (c *Countdown) fire() {
	s := c.alerts.Settings()
	if s.Sound && c.alerts.Sound != nil {
		c.alerts.Sound()
	}
	if s.Notification && c.alerts.Notify != nil {
		c.alerts.Notify("Timer finished", "Countdown of "+FormatHMS(c.cd.Duration())+" is done.")
	}
	if s.Visual {
		c.startFlash()
	}
}

func (c *Countdown) startFlash() {
	c.stopFlash()
	stop := make(chan struct{})
	c.flashStop = stop
	go func() {
		t := time.NewTicker(400 * time.Millisecond)
		defer t.Stop()
		deadline := time.After(10 * time.Second)
		on := false
		for {
			select {
			case <-stop:
				return
			case <-deadline:
				fyne.Do(func() {
					if c.flashStop == stop {
						c.stopFlash()
					}
				})
				return
			case <-t.C:
				on = !on
				v := on
				fyne.Do(func() {
					if c.flashStop != stop {
						return
					}
					if v {
						c.display.Color = colPrimary
					} else {
						c.display.Color = colFg
					}
					c.display.Refresh()
				})
			}
		}
	}()
}

// stopFlash must be called on the main thread.
func (c *Countdown) stopFlash() {
	if c.flashStop != nil {
		close(c.flashStop)
		c.flashStop = nil
	}
	c.display.Color = colFg
	c.display.Refresh()
}

// Stopwatch is the stopwatch view.
type Stopwatch struct {
	sw       *timer.Stopwatch
	display  *canvas.Text
	startBtn *widget.Button
	lapBtn   *widget.Button
	resetBtn *widget.Button
	laps     []timer.Lap
	list     *widget.List
	Object   fyne.CanvasObject
}

func NewStopwatch() *Stopwatch {
	s := &Stopwatch{sw: timer.NewStopwatch(nil), display: newDisplay(40)}
	s.display.Text = FormatCS(0)
	s.startBtn = pillButton("Start", theme.MediaPlayIcon(), true, s.Toggle)
	s.lapBtn = pillButton("Lap", theme.ContentAddIcon(), false, s.Lap)
	s.resetBtn = pillButton("Reset", theme.MediaReplayIcon(), false, s.Reset)
	s.list = widget.NewList(
		func() int { return len(s.laps) },
		func() fyne.CanvasObject {
			mk := func(a fyne.TextAlign, c fyne.ThemeColorName) *canvas.Text {
				t := canvas.NewText("", theme.Color(c))
				t.TextStyle = fyne.TextStyle{Monospace: true}
				t.TextSize = 13
				t.Alignment = a
				return t
			}
			return container.NewGridWithColumns(3,
				mk(fyne.TextAlignLeading, theme.ColorNamePlaceHolder),
				mk(fyne.TextAlignCenter, theme.ColorNameForeground),
				mk(fyne.TextAlignTrailing, theme.ColorNamePlaceHolder))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			l := s.laps[i]
			cells := o.(*fyne.Container).Objects
			for j, txt := range []string{fmt.Sprintf("Lap %d", l.Number), FormatCS(l.Split), FormatCS(l.Total)} {
				t := cells[j].(*canvas.Text)
				t.Text = txt
				t.Refresh()
			}
		})
	top := container.NewVBox(
		container.NewPadded(container.NewCenter(s.display)),
		container.NewGridWithColumns(3, s.resetBtn, s.lapBtn, s.startBtn),
	)
	s.Object = container.NewBorder(top, nil, nil, nil, s.list)
	s.refresh()
	return s
}

func (s *Stopwatch) Toggle() {
	if s.sw.State() == timer.Running {
		s.sw.Pause()
	} else {
		s.sw.Start()
	}
	s.refresh()
}

func (s *Stopwatch) Lap() {
	if _, ok := s.sw.Lap(); ok {
		s.laps = s.sw.Laps()
		s.list.Refresh()
	}
}

func (s *Stopwatch) Reset() {
	s.sw.Reset()
	s.laps = nil
	s.list.Refresh()
	s.refresh()
}

func (s *Stopwatch) Tick() {
	txt := FormatCS(s.sw.Elapsed())
	if s.display.Text != txt {
		s.display.Text = txt
		s.display.Refresh()
	}
}

func (s *Stopwatch) refresh() {
	st := s.sw.State()
	switch st {
	case timer.Running:
		s.startBtn.SetText("Pause")
		s.startBtn.SetIcon(theme.MediaPauseIcon())
	case timer.Paused:
		s.startBtn.SetText("Resume")
		s.startBtn.SetIcon(theme.MediaPlayIcon())
	default:
		s.startBtn.SetText("Start")
		s.startBtn.SetIcon(theme.MediaPlayIcon())
	}
	if st == timer.Running {
		s.lapBtn.Enable()
	} else {
		s.lapBtn.Disable()
	}
	if st == timer.Idle {
		s.resetBtn.Disable()
	} else {
		s.resetBtn.Enable()
	}
	s.Tick()
}
