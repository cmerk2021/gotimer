# gotimer

A small dark-themed countdown timer and stopwatch for Linux, written in Go with [Fyne](https://fyne.io).

## Build dependencies

Fyne uses CGO and OpenGL. The audio library (oto) needs ALSA headers.

Debian/Ubuntu:

```sh
sudo apt install gcc pkg-config libgl1-mesa-dev xorg-dev libasound2-dev libwayland-dev libxkbcommon-dev wayland-protocols
```

Fedora: `sudo dnf install gcc mesa-libGL-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel alsa-lib-devel wayland-devel libxkbcommon-devel wayland-protocols-devel`

You also need Go 1.22 or newer.

## Build and run

```sh
go build -o gotimer . && ./gotimer
```

Tests: `go test ./...` and `go vet ./...` (or `make test vet`).

## Install into the app launcher

```sh
./gotimer install              # ~/.local/bin/gotimer, icon, ~/.local/share/applications/io.github.gotimer.desktop
./gotimer uninstall            # removes those files (keeps settings)
./gotimer uninstall --purge    # also removes ~/.config/gotimer
```

Install is per-user and does not need sudo or a display, so it works over SSH. You can run it again safely; it overwrites the files. It refreshes `update-desktop-database` and `gtk-update-icon-cache` if they are installed. The `.desktop` file uses the absolute binary path, so the launcher works even if `~/.local/bin` is not on your `PATH`.

Other commands: `gotimer version`, `gotimer --help`.

## Release (GoReleaser)

```sh
goreleaser check
goreleaser build --snapshot --clean --single-target   # dist/gotimer_linux_amd64_v1/gotimer
goreleaser release --snapshot --clean                 # dist/gotimer_<ver>_linux_amd64.tar.gz + checksums
```

The same commands are available as `make check`, `make snapshot-build`, and `make snapshot-release`. Snapshot runs never publish and need no token. Local runs build linux/amd64. On an arm64 machine, prefix the commands with `TARGET_ARCH=arm64`.

### GitHub releases (CI)

`.github/workflows/release.yml` runs when you publish a GitHub release. Fyne needs CGO, so each architecture is built natively: one job runs on an `ubuntu-24.04` runner (amd64) and one on an `ubuntu-24.04-arm` runner (arm64). Each job runs the tests, then GoReleaser, and attaches its archive to the release:

- `gotimer_<version>_linux_amd64.tar.gz` and `gotimer_<version>_linux_arm64.tar.gz` (each contains the `gotimer` binary and README)
- `gotimer_<version>_amd64_checksums.txt` and `gotimer_<version>_arm64_checksums.txt`

To cut a release, create and publish a release on GitHub with a tag like `v1.0.0`. Use semver tags. You can also run the workflow manually (Actions → Release → Run workflow), which builds snapshots and uploads them as workflow artifacts without publishing anything.

**Install from a release archive:**

```sh
tar xzf gotimer_<version>_linux_<amd64|arm64>.tar.gz
./gotimer install
```

Then search for **Timer** in your app launcher.

## Keyboard shortcuts

| Key   | Action                                |
|-------|---------------------------------------|
| Space | Start / Pause the active mode         |
| R     | Reset                                 |
| L     | Lap (stopwatch only)                  |
| 1 / 2 | Switch to Countdown / Stopwatch       |
| Click a time field, then type digits | Set hours, minutes, or seconds. Backspace deletes a digit. Enter or Esc finishes. |
| Up/Down, mouse wheel | Change a time field's value (Up/Down when the field has focus, the wheel when hovered) |

Shortcuts don't fire while a widget has keyboard focus, such as a time field you're typing in. Click an empty part of the window or a button to return focus to the window.

## Settings

Settings are stored in `$XDG_CONFIG_HOME/gotimer/settings.json` (normally `~/.config/gotimer/settings.json`). They include the alert toggles (sound, notification, visual flash), the last countdown duration, and the last mode. The file is written atomically. If it is missing or corrupt, the app uses the defaults.

## Known limitations

- Window position and size are not remembered. Fyne cannot read or set window position on Linux, and the window always opens at its smallest size.
- Release builds are linux/amd64 and linux/arm64 only. Each is built natively, because Fyne needs CGO and cross-compiling CGO code needs a cross-toolchain.
- Fyne has no explicit minimum window size API. The minimum size is the layout's natural minimum size.
- Desktop notifications use Fyne's `SendNotification` (D-Bus). If no notification service is running, the notification is silently dropped.

## Assumptions and design notes

- **StartupWMClass = `io.github.gotimer`.** The app is created with `app.NewWithID("io.github.gotimer")`. On Wayland, Fyne 2.8 sets the GLFW Wayland app_id to `fyne.CurrentApp().UniqueID()` (see `internal/driver/glfw/window_desktop.go`), which is this ID. Using the same value for `StartupWMClass` lets the launcher match the window to its icon. On X11, GLFW derives `WM_CLASS` differently, so grouping may fall back to the window title there.
- The beep is generated in code: a 880 Hz sine, 0.4 s long, repeated 3 times with 0.2 s gaps. It plays through `ebitengine/oto` on a background goroutine. If audio initialization fails, the error is logged and the app keeps running.
- The icon is `assets/gotimer.png`, generated by `go run assets/genicon.go` and embedded with `go:embed`.
- The default countdown is 5 minutes. When a countdown finishes, the Start button shows "Done". Pressing it, Reset, or Start/Pause stops the flash and returns to idle. The flash also stops by itself after about 10 seconds.
- The display refreshes every 50 ms. Time is computed from monotonic `time.Now()` deadlines, not by counting ticks. UI updates go through `fyne.Do`.
- Modes are switched with a segmented control at the top. The gear button next to it opens Settings in its own window.
- The countdown picker is shown only while idle. Once started, it is replaced by the large running time. The window opens at the smallest size its content allows.
- **Accent color:** the app uses your KDE accent color. It reads `AccentColor` from `~/.config/kdeglobals`, falling back to `[Colors:Selection] BackgroundNormal`. If neither is found (for example on non-KDE desktops), it uses orange. The color is read at launch, so restart the app after changing it.
- **Title-bar icon on Wayland:** Wayland doesn't let an app set its own window icon. The compositor looks up `<app_id>.desktop` instead. That's why the launcher file is named `io.github.gotimer.desktop`, and why the title-bar icon only appears after `gotimer install`. Installing removes the `gotimer.desktop` file left by older versions.
