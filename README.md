<p align="center">
  <img src="assets/demo.gif" alt="Groove: five looks dancing to a beat, with a combo counter filling up" width="288">
</p>

<h1 align="center">Groove</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/groove/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/groove/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/groove/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/groove?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/groove?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  A tiny desktop visualizer that dances to whatever your PC is playing.<br>
  Music, a video, a stream, a game. Five looks, seven color themes, a combo counter, and a record mode for clean 9:16 clips.<br>
  One small exe. No installer, no account, no network.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#looks-and-colors">Looks and colors</a>
  &nbsp;|&nbsp;
  <a href="#record-mode">Record mode</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## About the images

`assets/demo.gif`, `assets/looks.png` and `assets/dance.png` are drawn by the app's own renderer (`go run ./cmd/groove --gif`) with fake music (a steady 124 BPM beat and one drop, no real audio). They are not screenshots of the Windows window. The earlier real-window screenshot showed the old look, so it was removed; a new one needs a Windows run, which has not been done yet.

## Design

Warm charcoal, cream, one accent color per theme, solid fills only. No gradients, glow, blur or fading halos. Default is Ember (orange): warm and lively for something that dances.

## What it does

- **Reacts to any sound.** It listens to the default output device (WASAPI loopback), so it follows whatever you hear: Spotify, a browser tab, a game, a call.
- **Feels the beat.** A kick makes it bounce and flash. A big drop gets a bigger burst of sparks.
- **Combo counter.** Every beat in a row adds to the streak. The bar fills with the music and flashes every 16 beats. Silence resets it.
- **Looks good on camera.** Record mode gives you a clean portrait window you can capture as is.
- **Light on the machine.** Software-drawn, one small window, no GPU requirement.

<p align="center"><img src="assets/looks.png" alt="Aura, Bars, Halo, Void and Bean looks, and the Aura look in all seven color themes (Ember shown first)" width="760"></p>

<p align="center"><img src="assets/dance.png" alt="The Aura look mid-song on a beat streak: combo times nine, with the milestone bar filling" width="288"></p>

## Looks and colors

| Look | What it is |
|---|---|
| **Aura** | a dark core with a ring of spikes that follow the spectrum (default) |
| **Bars** | mirrored bars, bass in the middle |
| **Halo** | a radial spectrum ring around a pulsing center |
| **Void** | a sharp spinning star with color-split edges that jitter on the beat |
| **Bean** | a round little guy for when you want it cute |

Colors: **Ember** (default), **Moss**, **Crimson**, **Sand**, **Gold**, **Mono**, **Sakura**. Any look works with any color.

## Install

1. Open the [latest release](../../releases/latest) and download `groove-1.0.2-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `groove.exe`.
3. Play something. The toy appears at the bottom right of your screen.

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash groove-1.0.2-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Drag anywhere on it | moves it |
| Double-click | a boop: a hop and a few sparks |
| Right-click | Look, Colors, Background, Size, Record mode, Combo counter, Beat reactions, Pause, Start with Windows, Quit |

If no output device can be opened it runs on a built-in demo beat, and the menu says so.

Command line: `groove.exe --look void --palette crimson --record --bg green --caption "wait for the drop"`.

## Record mode

For short vertical videos. Turn it on from the menu or start with `--record`.

- Portrait **9:16** window (`Size` sets the width: 180, 270, 360 or 540 pixels).
- **Background**: Dark, Green screen (chroma key it away), Transparent, or Light.
- No tray icon and no menu bar, just the toy and its combo counter.
- **Caption**: `--caption "text"` draws a line at the top in the pixel font. Letters, numbers and basic punctuation.
- Beat reactions and the streak are on, so the clip has something to show on every hit.

Capture it with whatever you already use (OBS window capture, Game Bar, a screen recorder).

## Remove it

No installer is needed, and none is used. Two things can exist outside the folder you unzipped:

- **A startup entry**, only if you turned on **Start with Windows** in the menu. It is a per-user value named `Groove` under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`.
- **Your settings file**, `%AppData%\Groove\config.json`.

To remove it cleanly:

1. Right-click it (or its tray icon) and untick **Start with Windows**. This deletes the startup entry. Skip this if the option is not ticked.
2. Right-click and choose **Quit**.
3. Delete `groove.exe` and the unzipped folder.
4. Optional: delete the `%AppData%\Groove` folder. This erases your saved look, colors, size and position. Keep it if you may come back, since the settings are picked up again if you reinstall.

If you delete the exe while Start with Windows is still ticked, the startup entry stays behind and Windows will try to launch a missing file at sign-in. Re-download the exe, tick and untick the option once, then delete it. Or remove the `Groove` value yourself in Task Manager > Startup apps or Registry Editor (the path above).

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **It listens to your system audio, on your PC only.** It reads the sound your default speakers are playing (Windows loopback capture of the output, not the microphone), turns it into eight volume bands in memory and throws the samples away. Nothing is recorded, saved or sent. It never touches your microphone.
- **One config file**, `%AppData%\Groove\config.json`, holding your look, colors, size and window position.
- **One startup entry, only if you ask for it.** Ticking **Start with Windows** adds a `Groove` value for your user under the Windows Run registry key; unticking removes it.

## Why another visualizer?

The popular ones are great but heavy for what they do. Wallpaper-engine style tools and big audio-visualizer suites need a launcher or a paid store, and the lightweight desktop ones are mostly bar graphs from years ago. Groove is the small version: one native exe, a few looks that read well on camera, and a streak counter that makes it feel like a game. It stays out of the way: always on top, never takes focus, transparent where there is nothing to draw.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/groove.git
cd groove
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o groove.exe ./cmd/groove
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/groove --gif` regenerates the README images on any OS.

## How it works

- `internal/audio` opens the default render device in WASAPI loopback and hands mono samples to the analyzer.
- `internal/groove/analyzer.go` runs a 1024-point FFT, folds it into eight bands, auto-gains them, and detects beats (bass energy over its running average) and drops (a quiet stretch followed by a loud return).
- `internal/groove/model.go` turns that into motion, sparks and the streak. It has no Windows code, which is what the unit tests cover.
- `internal/groove/render.go` is a small anti-aliased software renderer: circles, rings, polygons and a built-in 5x7 pixel font. Original art drawn in code, no image assets.
- The window is a layered Win32 window with per-pixel alpha, always on top, via `golang.org/x/sys/windows`. No cgo, no GUI toolkit.

## Known limits

- Windows 10 and 11 only.
- Beat detection is simple. Music with a clear kick works best. Quiet or beatless audio (talking, ambient) moves the bands but rarely counts a streak.
- It follows the default output device when it starts. If you switch speakers while it runs, restart it.
- Not code-signed, so SmartScreen warns the first time.
- Tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and runs 200 frames on the built-in demo beat). It has not yet been tried by hand on a physical PC, and the audio capture path has only been compiled, never run against a real sound card. The audio capture path in particular has only been compiled, never run against a real sound card. If something feels off, please open an issue with your Windows version.
- It is always on top. Use **Pause** or quit it for full-screen games.

## Upgrading from an older version

Versions before this rename kept their settings in `%AppData%\Lumio\Groove` and a startup entry named `LumioGroove`. Older downloads shipped as `lumio-groove.exe`; it is the same program under its old name. On first start the settings are copied to `%AppData%\Groove` and the startup entry is copied to `Groove`. Nothing is overwritten and the old settings folder is left in place, so you can delete it once you are happy.

## License

MIT, see [LICENSE](LICENSE). All art is original, drawn in code by this project.

---

Made by Lumiocraft - https://github.com/lumiocraft
