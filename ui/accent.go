package ui

import (
	"bufio"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultAccent is used when no desktop accent color can be found.
var DefaultAccent = color.NRGBA{0xff, 0x8a, 0x3d, 0xff}

// SystemAccent returns the KDE accent color from kdeglobals, or DefaultAccent.
func SystemAccent() color.NRGBA {
	dir, err := os.UserConfigDir()
	if err != nil {
		return DefaultAccent
	}
	f, err := os.Open(filepath.Join(dir, "kdeglobals"))
	if err != nil {
		return DefaultAccent
	}
	defer f.Close()
	if c, ok := ParseKDEAccent(f); ok {
		return c
	}
	return DefaultAccent
}

// ParseKDEAccent reads [General] AccentColor, falling back to
// [Colors:Selection] BackgroundNormal (which KDE derives from the accent,
// including when "accent from wallpaper" or the color scheme default is used).
func ParseKDEAccent(r io.Reader) (color.NRGBA, bool) {
	var section, accent, selection string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch {
		case section == "[General]" && k == "AccentColor":
			accent = v
		case section == "[Colors:Selection]" && k == "BackgroundNormal":
			selection = v
		}
	}
	for _, v := range []string{accent, selection} {
		if c, ok := parseRGB(v); ok {
			return c, true
		}
	}
	return color.NRGBA{}, false
}

// parseRGB parses "r,g,b" (optionally ",a") or "#rrggbb".
func parseRGB(v string) (color.NRGBA, bool) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "#") && len(v) == 7 {
		n, err := strconv.ParseUint(v[1:], 16, 32)
		if err != nil {
			return color.NRGBA{}, false
		}
		return color.NRGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 0xff}, true
	}
	parts := strings.Split(v, ",")
	if len(parts) < 3 {
		return color.NRGBA{}, false
	}
	var rgb [3]uint8
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 || n > 255 {
			return color.NRGBA{}, false
		}
		rgb[i] = uint8(n)
	}
	return color.NRGBA{rgb[0], rgb[1], rgb[2], 0xff}, true
}

// onColor returns black or white, whichever reads better on c.
func onColor(c color.NRGBA) color.NRGBA {
	l := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
	if l > 150 {
		return color.NRGBA{0x14, 0x10, 0x0c, 0xff}
	}
	return color.NRGBA{0xff, 0xff, 0xff, 0xff}
}
