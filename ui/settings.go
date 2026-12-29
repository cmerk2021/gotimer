package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"gotimer/settings"
)

// ShowSettings shows the alert toggles; onChange is called after every edit.
func ShowSettings(w fyne.Window, cur settings.Settings, onChange func(settings.Settings)) {
	s := cur
	check := func(label string, v *bool) *widget.Check {
		c := widget.NewCheck(label, func(b bool) { *v = b; onChange(s) })
		c.Checked = *v
		return c
	}
	content := container.NewVBox(
		check("Sound alert", &s.Sound),
		check("Desktop notification", &s.Notification),
		check("Visual alert (flash)", &s.Visual),
	)
	dialog.ShowCustom("Settings", "Close", content, w)
}
