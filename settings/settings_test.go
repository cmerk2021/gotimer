package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTripAndFallback(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	if Load(p) != Defaults() {
		t.Fatal("missing file should give defaults")
	}
	s := Defaults()
	s.Sound, s.Hours, s.Seconds, s.Mode, s.Width = false, 1, 30, "stopwatch", 400
	if err := Save(p, s); err != nil {
		t.Fatal(err)
	}
	if got := Load(p); got != s {
		t.Fatalf("got %+v want %+v", got, s)
	}
	os.WriteFile(p, []byte("{not json"), 0o644)
	if Load(p) != Defaults() {
		t.Fatal("corrupt file should give defaults")
	}
	os.WriteFile(p, []byte(`{"minutes":99,"mode":"x"}`), 0o644)
	if g := Load(p); g.Minutes != 59 || g.Mode != "countdown" {
		t.Fatalf("not sanitized: %+v", g)
	}
}
