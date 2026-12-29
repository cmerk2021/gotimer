package install

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func init() { RefreshCaches = func(Paths) {} }

func TestDesktopEntry(t *testing.T) {
	d := DesktopEntry("/home/u/.local/bin/gotimer")
	for _, want := range []string{
		"Exec=/home/u/.local/bin/gotimer\n", "Icon=gotimer\n",
		"Categories=Utility;Clock;\n", "Name=Timer\n", "StartupWMClass=" + AppID + "\n",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("missing %q in\n%s", want, d)
		}
	}
	if q := DesktopEntry("/home/a b/gotimer"); !strings.Contains(q, `Exec="/home/a b/gotimer"`) {
		t.Errorf("not quoted: %s", q)
	}
}

func TestInstallUninstall(t *testing.T) {
	home := t.TempDir()
	src := filepath.Join(t.TempDir(), "gotimer-src")
	os.WriteFile(src, []byte("binary"), 0o644)
	icon := []byte("\x89PNG fake")
	legacy := PathsFor(home).LegacyDesktop
	os.MkdirAll(filepath.Dir(legacy), 0o755)
	os.WriteFile(legacy, []byte("old"), 0o644)
	for i := 0; i < 2; i++ { // idempotent
		if err := Install(home, src, icon, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	p := PathsFor(home)
	st, err := os.Stat(p.Binary)
	if err != nil || st.Mode().Perm() != 0o755 {
		t.Fatalf("binary: %v %v", st, err)
	}
	if b, _ := os.ReadFile(p.Icon); string(b) != string(icon) {
		t.Fatal("icon mismatch")
	}
	if b, _ := os.ReadFile(p.Desktop); !strings.Contains(string(b), "Exec="+p.Binary+"\n") {
		t.Fatalf("desktop: %s", b)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Error("legacy gotimer.desktop not removed")
	}
	if filepath.Base(p.Desktop) != AppID+".desktop" {
		t.Errorf("desktop file name %s", p.Desktop)
	}
	// installing from the installed location is a no-op copy
	if err := Install(home, p.Binary, icon, io.Discard); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(home, "cfg")
	os.MkdirAll(cfg, 0o755)
	if err := Uninstall(home, "", io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{p.Binary, p.Icon, p.Desktop} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Errorf("%s still exists", f)
		}
	}
	if _, err := os.Stat(cfg); err != nil {
		t.Error("settings removed without purge")
	}
	// missing files are fine; purge removes config dir
	if err := Uninstall(home, cfg, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfg); !os.IsNotExist(err) {
		t.Error("purge did not remove settings")
	}
}
