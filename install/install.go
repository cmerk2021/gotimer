// Package install implements per-user install/uninstall of gotimer
// (binary, icon, .desktop entry). Uses only the standard library.
package install

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// AppID is the Fyne app ID, also used as StartupWMClass.
const AppID = "io.github.gotimer"

// Paths are the files managed by install, relative to a home directory.
type Paths struct {
	Home, Binary, Icon, Desktop, AppsDir, IconsDir string
	// LegacyDesktop is the .desktop name used by versions before 1.1.
	LegacyDesktop string
}

func PathsFor(home string) Paths {
	share := filepath.Join(home, ".local", "share")
	icons := filepath.Join(share, "icons", "hicolor")
	apps := filepath.Join(share, "applications")
	return Paths{
		Home:   home,
		Binary: filepath.Join(home, ".local", "bin", "gotimer"),
		Icon:   filepath.Join(icons, "256x256", "apps", "gotimer.png"),
		// Named after the app ID: on Wayland the compositor matches the
		// window's app_id to <app_id>.desktop to find the title-bar/taskbar icon.
		Desktop:       filepath.Join(apps, AppID+".desktop"),
		LegacyDesktop: filepath.Join(apps, "gotimer.desktop"),
		AppsDir:       apps,
		IconsDir:      icons,
	}
}

// quoteExec quotes a path for a .desktop Exec key if needed.
func quoteExec(p string) string {
	if !strings.ContainsAny(p, " \t\n\"'\\><~|&;$*?#()`") {
		return p
	}
	r := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`)
	return `"` + r.Replace(p) + `"`
}

// DesktopEntry returns the .desktop file content for the given binary path.
func DesktopEntry(binary string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=Timer\n" +
		"GenericName=Timer and Stopwatch\n" +
		"Comment=Minimal countdown timer and stopwatch\n" +
		"Exec=" + quoteExec(binary) + "\n" +
		"Icon=gotimer\n" +
		"Terminal=false\n" +
		"Categories=Utility;Clock;\n" +
		"Keywords=timer;stopwatch;countdown;alarm;\n" +
		"StartupWMClass=" + AppID + "\n"
}

// writeAtomic writes data via temp file + rename (safe for running binaries).
func writeAtomic(path string, data io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = io.Copy(f, data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, mode)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

func sameFile(a, b string) bool {
	sa, err1 := os.Stat(a)
	sb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(sa, sb)
}

// Install installs srcBinary and icon under home, logging to out.
func Install(home, srcBinary string, icon []byte, out io.Writer) error {
	p := PathsFor(home)
	if sameFile(srcBinary, p.Binary) {
		fmt.Fprintf(out, "binary already in place: %s\n", p.Binary)
	} else {
		src, err := os.Open(srcBinary)
		if err != nil {
			return fmt.Errorf("open binary: %w", err)
		}
		err = writeAtomic(p.Binary, src, 0o755)
		src.Close()
		if err != nil {
			return fmt.Errorf("install binary: %w", err)
		}
		fmt.Fprintf(out, "wrote %s\n", p.Binary)
	}
	if err := writeAtomic(p.Icon, strings.NewReader(string(icon)), 0o644); err != nil {
		return fmt.Errorf("install icon: %w", err)
	}
	fmt.Fprintf(out, "wrote %s\n", p.Icon)
	if err := writeAtomic(p.Desktop, strings.NewReader(DesktopEntry(p.Binary)), 0o644); err != nil {
		return fmt.Errorf("install desktop file: %w", err)
	}
	fmt.Fprintf(out, "wrote %s\n", p.Desktop)
	if err := os.Remove(p.LegacyDesktop); err == nil {
		fmt.Fprintf(out, "removed old %s\n", p.LegacyDesktop)
	}
	RefreshCaches(p)
	if !inPath(filepath.Dir(p.Binary), os.Getenv("PATH")) {
		fmt.Fprintf(out, "warning: %s is not in $PATH (the launcher entry still works)\n", filepath.Dir(p.Binary))
	}
	return nil
}

func inPath(dir, path string) bool {
	for _, d := range filepath.SplitList(path) {
		if filepath.Clean(d) == filepath.Clean(dir) {
			return true
		}
	}
	return false
}

// Uninstall removes installed files; missing files are fine. If purgeDir is
// non-empty it is removed too (settings directory).
func Uninstall(home, purgeDir string, out io.Writer) error {
	p := PathsFor(home)
	var errs []error
	for _, f := range []string{p.Binary, p.Icon, p.Desktop, p.LegacyDesktop} {
		err := os.Remove(f)
		switch {
		case err == nil:
			fmt.Fprintf(out, "removed %s\n", f)
		case !errors.Is(err, fs.ErrNotExist):
			errs = append(errs, err)
		}
	}
	if purgeDir != "" {
		if err := os.RemoveAll(purgeDir); err != nil {
			errs = append(errs, err)
		} else {
			fmt.Fprintf(out, "removed %s\n", purgeDir)
		}
	}
	RefreshCaches(p)
	return errors.Join(errs...)
}

// RefreshCaches runs desktop/icon cache updaters if available; best effort.
var RefreshCaches = func(p Paths) {
	run := func(name string, args ...string) {
		if _, err := exec.LookPath(name); err != nil {
			return
		}
		_ = exec.Command(name, args...).Run()
	}
	run("update-desktop-database", p.AppsDir)
	run("gtk-update-icon-cache", "-f", "-t", p.IconsDir)
}
