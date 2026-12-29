package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"gotimer/assets"
	"gotimer/audio"
	"gotimer/install"
	"gotimer/settings"
	"gotimer/ui"
)

var version = "dev"

func usage(w io.Writer) {
	fmt.Fprint(w, `gotimer - minimal countdown timer and stopwatch

Usage:
  gotimer                      launch the GUI
  gotimer install              install for the current user (~/.local) and add a launcher entry
  gotimer uninstall [--purge]  remove the installed files (--purge also removes settings)
  gotimer version              print the version
  gotimer -h | --help          show this help
`)
}

func main() {
	// Subcommands are dispatched before any Fyne initialization so they work headless.
	if len(os.Args) > 1 {
		os.Exit(runCLI(os.Args[1:]))
	}
	runGUI()
}

func runCLI(args []string) int {
	switch args[0] {
	case "-h", "--help", "help":
		usage(os.Stdout)
		return 0
	case "version", "--version":
		fmt.Println(version)
		return 0
	case "install", "uninstall":
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", args[0])
		usage(os.Stderr)
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if args[0] == "install" {
		if len(args) > 1 {
			usage(os.Stderr)
			return 2
		}
		exe, err := os.Executable()
		if err == nil {
			exe, err = filepath.EvalSymlinks(exe)
		}
		if err == nil {
			err = install.Install(home, exe, assets.Icon, os.Stdout)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "install failed:", err)
			return 1
		}
		fmt.Println(`Installed. Look for "Timer" in your app launcher.`)
		return 0
	}
	purge := ""
	for _, a := range args[1:] {
		if a != "--purge" {
			usage(os.Stderr)
			return 2
		}
		purge = filepath.Dir(settings.DefaultPath())
	}
	if err := install.Uninstall(home, purge, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "uninstall failed:", err)
		return 1
	}
	return 0
}

func runGUI() {
	useSystemCursor()
	a := app.NewWithID(install.AppID)
	a.Settings().SetTheme(ui.NewTheme(ui.SystemAccent()))
	a.SetIcon(fyne.NewStaticResource("gotimer.png", assets.Icon))

	path := settings.DefaultPath()
	var mu sync.Mutex
	cfg := settings.Load(path)
	get := func() settings.Settings { mu.Lock(); defer mu.Unlock(); return cfg }
	update := func(f func(*settings.Settings)) {
		mu.Lock()
		f(&cfg)
		s := cfg
		mu.Unlock()
		if err := settings.Save(path, s); err != nil {
			fmt.Fprintln(os.Stderr, "settings save:", err)
		}
	}

	w := a.NewWindow("Timer")
	alerts := ui.Alerts{
		Settings: get,
		Sound:    audio.Beep,
		Notify: func(title, body string) {
			// SendNotification is fire-and-forget; failures (no service) are ignored by Fyne.
			a.SendNotification(fyne.NewNotification(title, body))
		},
	}
	start := get()
	cd := ui.NewCountdown(start, alerts, func(h, m, s int) {
		update(func(c *settings.Settings) { c.Hours, c.Minutes, c.Seconds = h, m, s })
	})
	sw := ui.NewStopwatch()

	mode := ui.NewSegmented("Countdown", "Stopwatch")
	pages := []fyne.CanvasObject{cd.Object, sw.Object}
	show := func(i int) {
		for j, p := range pages {
			if j == i {
				p.Show()
			} else {
				p.Hide()
			}
		}
	}
	if start.Mode == "stopwatch" {
		mode.Select(1)
	}
	show(mode.Selected())
	mode.OnChange = func(i int) {
		show(i)
		w.Canvas().Unfocus()
		m := "countdown"
		if i == 1 {
			m = "stopwatch"
		}
		update(func(c *settings.Settings) { c.Mode = m })
	}
	gear := widget.NewButtonWithIcon("", theme.SettingsIcon(), func() {
		ui.ShowSettings(a, get(), func(s settings.Settings) {
			update(func(c *settings.Settings) { c.Sound, c.Notification, c.Visual = s.Sound, s.Notification, s.Visual })
		})
	})
	gear.Importance = widget.LowImportance
	header := container.NewBorder(nil, nil, nil, gear, mode.Object)
	// Size the page area from the countdown view only, so switching to the
	// stopwatch never grows the window. The stopwatch fits the same space;
	// its lap list scrolls.
	body := container.New(sameSizeLayout{ref: cd.Object}, pages...)
	content := container.New(layout.NewCustomPaddedLayout(8, 10, 10, 10),
		container.NewBorder(header, nil, nil, nil, body))
	w.SetContent(content)

	// Keyboard shortcuts. Fyne delivers keys to the focused widget first, so
	// these only fire when no entry has focus; we also check explicitly
	// (a focused time field or button means the user is typing or keyboard-navigating).
	w.Canvas().SetOnTypedKey(func(k *fyne.KeyEvent) {
		if w.Canvas().Focused() != nil {
			return
		}
		countdown := mode.Selected() == 0
		switch k.Name {
		case fyne.KeySpace:
			if countdown {
				cd.Toggle()
			} else {
				sw.Toggle()
			}
		case fyne.KeyR:
			if countdown {
				cd.Reset()
			} else {
				sw.Reset()
			}
		case fyne.KeyL:
			if !countdown {
				sw.Lap()
			}
		case fyne.Key1:
			mode.Select(0)
		case fyne.Key2:
			mode.Select(1)
		}
	})

	// No Resize: the window opens at its content's minimum size.
	w.SetMaster() // closing the timer window also closes Settings and quits

	go func() {
		t := time.NewTicker(50 * time.Millisecond)
		defer t.Stop()
		for range t.C {
			fyne.Do(func() {
				cd.Tick()
				sw.Tick()
			})
		}
	}()
	w.ShowAndRun()
}

// sameSizeLayout stacks its children like a Stack, but its minimum size is
// always ref's, whichever child is visible.
type sameSizeLayout struct{ ref fyne.CanvasObject }

func (l sameSizeLayout) MinSize([]fyne.CanvasObject) fyne.Size { return l.ref.MinSize() }

func (l sameSizeLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}
