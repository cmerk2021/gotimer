package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Palette for the modern dark look.
var (
	colBg      = color.NRGBA{0x0f, 0x10, 0x14, 0xff}
	colSurface = color.NRGBA{0x1b, 0x1d, 0x24, 0xff}
	colHover   = color.NRGBA{0xff, 0xff, 0xff, 0x10}
	colPressed = color.NRGBA{0xff, 0xff, 0xff, 0x20}
	colFg      = color.NRGBA{0xec, 0xed, 0xf1, 0xff}
	colMuted   = color.NRGBA{0x7d, 0x81, 0x8c, 0xff}
	colPrimary = DefaultAccent // replaced by NewTheme with the desktop accent
)

// darkTheme forces a dark, flat, rounded look regardless of system preference.
type darkTheme struct{ base fyne.Theme }

// NewTheme builds the dark theme using accent as the primary color.
func NewTheme(accent color.NRGBA) fyne.Theme {
	colPrimary = accent
	return darkTheme{theme.DarkTheme()}
}

func (t darkTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return colBg
	case theme.ColorNameButton, theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return colSurface
	case theme.ColorNameDisabledButton:
		return color.NRGBA{0x17, 0x18, 0x1e, 0xff}
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameShadow:
		return color.Transparent
	case theme.ColorNameHover:
		return colHover
	case theme.ColorNamePressed:
		return colPressed
	case theme.ColorNameForeground:
		return colFg
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return colMuted
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return colPrimary
	case theme.ColorNameForegroundOnPrimary:
		return onColor(colPrimary)
	case theme.ColorNameSelection:
		c := colPrimary
		c.A = 0x40
		return c
	}
	return t.base.Color(n, theme.VariantDark)
}

func (t darkTheme) Font(s fyne.TextStyle) fyne.Resource     { return t.base.Font(s) }
func (t darkTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.base.Icon(n) }
func (t darkTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius:
		return 14
	case theme.SizeNameDialogRadius:
		return 18
	case theme.SizeNameInnerPadding:
		return 10
	case theme.SizeNameInputBorder:
		return 0
	}
	return t.base.Size(n)
}

// DigitField is a minimal two-digit numeric field: centered text, no
// arrows. Click to focus, then type; the mouse wheel and Up/Down also adjust.
type DigitField struct {
	widget.BaseWidget
	min, max, value int
	focused         bool
	fresh           bool // next typed digit replaces the value
	OnChanged       func(int)
}

func NewDigitField(min, max, value int) *DigitField {
	d := &DigitField{min: min, max: max}
	d.ExtendBaseWidget(d)
	d.value = clamp(value, min, max)
	return d
}

func (d *DigitField) Value() int { return d.value }

func (d *DigitField) Set(v int) {
	v = clamp(v, d.min, d.max)
	changed := v != d.value
	d.value = v
	d.Refresh()
	if changed && d.OnChanged != nil {
		d.OnChanged(v)
	}
}

func (d *DigitField) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(d); c != nil {
		c.Focus(d)
	}
}

func (d *DigitField) FocusGained() { d.focused, d.fresh = true, true; d.Refresh() }
func (d *DigitField) FocusLost()   { d.focused = false; d.Refresh() }

func (d *DigitField) TypedRune(r rune) {
	if r < '0' || r > '9' {
		return
	}
	n := int(r - '0')
	if !d.fresh {
		n = (d.value%10)*10 + n // keep the last two digits typed
		if n > d.max {
			n = int(r - '0')
		}
	}
	d.fresh = false
	d.Set(n)
}

func (d *DigitField) TypedKey(k *fyne.KeyEvent) {
	c := fyne.CurrentApp().Driver().CanvasForObject(d)
	switch k.Name {
	case fyne.KeyUp:
		d.Set(d.value + 1)
	case fyne.KeyDown:
		d.Set(d.value - 1)
	case fyne.KeyBackspace, fyne.KeyDelete:
		d.fresh = false
		d.Set(d.value / 10)
	case fyne.KeyEscape, fyne.KeyReturn, fyne.KeyEnter:
		if c != nil {
			c.Unfocus()
		}
	case fyne.KeyTab:
		if c != nil {
			c.FocusNext()
		}
	}
}

func (d *DigitField) Scrolled(ev *fyne.ScrollEvent) {
	if ev.Scrolled.DY > 0 {
		d.Set(d.value + 1)
	} else if ev.Scrolled.DY < 0 {
		d.Set(d.value - 1)
	}
}

func (d *DigitField) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(colSurface)
	bg.CornerRadius = 12
	bg.StrokeWidth = 1.5
	txt := canvas.NewText("", colFg)
	txt.TextSize = 30
	txt.TextStyle = fyne.TextStyle{Monospace: true}
	txt.Alignment = fyne.TextAlignCenter
	r := &digitRenderer{d: d, bg: bg, txt: txt}
	r.Refresh()
	return r
}

type digitRenderer struct {
	d   *DigitField
	bg  *canvas.Rectangle
	txt *canvas.Text
}

func (r *digitRenderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	ts := r.txt.MinSize()
	r.txt.Resize(fyne.NewSize(s.Width, ts.Height))
	r.txt.Move(fyne.NewPos(0, (s.Height-ts.Height)/2))
}
func (r *digitRenderer) MinSize() fyne.Size { return fyne.NewSize(64, 56) }
func (r *digitRenderer) Refresh() {
	r.txt.Text = fmt.Sprintf("%02d", r.d.value)
	if r.d.focused {
		r.bg.StrokeColor = colPrimary
	} else {
		r.bg.StrokeColor = color.Transparent
	}
	r.bg.Refresh()
	r.txt.Refresh()
}
func (r *digitRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.txt} }
func (r *digitRenderer) Destroy()                     {}

// newColon draws ":" as two dots centered vertically, which avoids the
// font baseline offset that makes a text colon sit low.
func newColon() fyne.CanvasObject {
	a, b := canvas.NewCircle(colMuted), canvas.NewCircle(colMuted)
	return container.New(colonLayout{}, a, b)
}

type colonLayout struct{}

func (colonLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(14, 56) }
func (colonLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	const dot, gap = 5, 7
	x := (s.Width - dot) / 2
	objs[0].Resize(fyne.NewSize(dot, dot))
	objs[0].Move(fyne.NewPos(x, s.Height/2-gap-dot/2))
	objs[1].Resize(fyne.NewSize(dot, dot))
	objs[1].Move(fyne.NewPos(x, s.Height/2+gap-dot/2))
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// Segmented is a pill-style two-or-more option switch.
type Segmented struct {
	btns     []*widget.Button
	selected int
	OnChange func(int)
	Object   fyne.CanvasObject
}

func NewSegmented(labels ...string) *Segmented {
	sg := &Segmented{}
	objs := make([]fyne.CanvasObject, len(labels))
	for i, l := range labels {
		i := i
		b := widget.NewButton(l, func() { sg.Select(i) })
		sg.btns = append(sg.btns, b)
		objs[i] = b
	}
	sg.Object = container.NewGridWithColumns(len(labels), objs...)
	sg.paint()
	return sg
}

func (sg *Segmented) Selected() int { return sg.selected }

func (sg *Segmented) Select(i int) {
	if i == sg.selected {
		return
	}
	sg.selected = i
	sg.paint()
	if sg.OnChange != nil {
		sg.OnChange(i)
	}
}

func (sg *Segmented) paint() {
	for i, b := range sg.btns {
		if i == sg.selected {
			b.Importance = widget.MediumImportance
		} else {
			b.Importance = widget.LowImportance
		}
		b.Refresh()
	}
}
