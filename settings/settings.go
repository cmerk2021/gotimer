// Package settings loads and saves the persistent JSON settings.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Settings struct {
	Sound        bool    `json:"sound"`
	Notification bool    `json:"notification"`
	Visual       bool    `json:"visual"`
	Hours        int     `json:"hours"`
	Minutes      int     `json:"minutes"`
	Seconds      int     `json:"seconds"`
	Mode         string  `json:"mode"` // "countdown" or "stopwatch"
	Width        float32 `json:"width"`
	Height       float32 `json:"height"`
}

func Defaults() Settings {
	return Settings{Sound: true, Notification: true, Visual: true,
		Minutes: 5, Mode: "countdown", Width: 280, Height: 260}
}

// DefaultPath returns os.UserConfigDir()/gotimer/settings.json.
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "gotimer", "settings.json")
}

// Load reads settings; any error yields defaults.
func Load(path string) Settings {
	s := Defaults()
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Defaults()
	}
	s.sanitize()
	return s
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func (s *Settings) sanitize() {
	s.Hours, s.Minutes, s.Seconds = clamp(s.Hours, 0, 99), clamp(s.Minutes, 0, 59), clamp(s.Seconds, 0, 59)
	if s.Mode != "stopwatch" {
		s.Mode = "countdown"
	}
	if s.Width < 150 || s.Height < 150 {
		s.Width, s.Height = 280, 260
	}
}

// Save writes settings atomically (temp file + rename).
func Save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".settings-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err = f.Write(b); err == nil {
		err = f.Close()
	} else {
		f.Close()
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}
