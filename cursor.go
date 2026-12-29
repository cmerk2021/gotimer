package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// useSystemCursor makes GLFW use the desktop's cursor theme. On Wayland,
// GLFW only reads XCURSOR_THEME/XCURSOR_SIZE and otherwise falls back to
// the default (Adwaita-like) cursor. Many sessions (KDE especially) don't
// export those variables, so we look the theme up the same way the desktop
// does and set them before the window is created. Explicit env values win.
func useSystemCursor() {
	theme, size := os.Getenv("XCURSOR_THEME"), os.Getenv("XCURSOR_SIZE")
	if theme == "" || size == "" {
		t, s := kdeCursor()
		if t == "" {
			t, s = gnomeCursor()
		}
		if theme == "" && t != "" {
			os.Setenv("XCURSOR_THEME", t)
		}
		if size == "" && s != "" {
			os.Setenv("XCURSOR_SIZE", s)
		}
	}
}

// kdeCursor reads cursorTheme/cursorSize from ~/.config/kcminputrc.
func kdeCursor() (theme, size string) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	f, err := os.Open(filepath.Join(dir, "kcminputrc"))
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		switch k {
		case "cursorTheme":
			theme = v
		case "cursorSize":
			size = v
		}
	}
	if theme != "" && size == "" {
		size = "24" // KDE default
	}
	return
}

// gnomeCursor asks gsettings (GNOME and most GTK desktops).
func gnomeCursor() (theme, size string) {
	get := func(key string) string {
		if _, err := exec.LookPath("gsettings"); err != nil {
			return ""
		}
		out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", key).Output()
		if err != nil {
			return ""
		}
		v := strings.Trim(strings.TrimSpace(string(out)), "'")
		if strings.HasPrefix(v, "uint32 ") {
			v = strings.TrimPrefix(v, "uint32 ")
		}
		return v
	}
	return get("cursor-theme"), get("cursor-size")
}
