package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"gotimer/settings"
)

var settingsWin fyne.Window

// ShowSettings opens the settings window (or focuses it if already open).
// onChange is called after every edit.
func ShowSettings(a fyne.App, cur settings.Settings, onChange func(settings.Settings)) {
	if settingsWin != nil {
		settingsWin.RequestFocus()
		return
	}
	s := cur
	check := func(label string, v *bool) *widget.Check {
		c := widget.NewCheck(label, func(b bool) { *v = b; onChange(s) })
		c.Checked = *v
		return c
	}
	w := a.NewWindow("Timer Settings")
	title := widget.NewLabelWithStyle("Alerts when the countdown ends", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	closeBtn := widget.NewButton("Close", w.Close)
	w.SetContent(container.New(layout.NewCustomPaddedLayout(10, 12, 14, 14), container.NewVBox(
		title,
		check("Sound", &s.Sound),
		check("Desktop notification", &s.Notification),
		check("Flash the time display", &s.Visual),
		container.NewHBox(layout.NewSpacer(), closeBtn),
	)))
	w.SetOnClosed(func() { settingsWin = nil })
	settingsWin = w
	w.Show()
}
