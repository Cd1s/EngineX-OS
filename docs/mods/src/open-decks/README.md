# Open Decks Manager

A lineup and set timer for open decks nights, on the deck itself. **Author: AEON.** A Mod for [EngineX OS](https://github.com/Cd1s/EngineX-OS) on all supported EngineX OS models.

Write down who is playing and for how long. Version 1.1.0 keeps the author's look and behavior while adding the second helper program for PRIME 4 G2 and SYSTEM ONE, an upright layout for SYSTEM ONE, and a status-bar line that keeps the time visible when a DJ name is long. While a set runs, the status bar shows the DJ and the time left, and the screen edges glow when it is time to wrap up. It is a memo: it never touches playback, playlists or your library, and nothing moves on by itself.

## Requirements
- All 16 EngineX OS models, including 32-bit armhf and 64-bit arm64 decks.
- Engine 5.4.0 with EngineX OS. The Control Center tile needs EngineX OS 5.4.0.5 r2 or later; on older versions, open the manager from the status bar.

## Install
1. Open the Web Console, `http://<deck-ip>:8080`, and go to **Mods**.
2. Drop in `open-decks-<version>.tar.gz` and enable **Open Decks Manager**.
3. Restart Engine. Do this before the night, not during it: the music stops.

## Use
Open the manager from the **Open Decks** tile in Control Center, or tap the clock or the indicator next to it.

- **Lineup** (right): type a name and press **Add**. Change set lengths with − and +, move DJs with the arrows, hold **Del** to remove one. Hold a name to make that DJ the current one.
- **Current set** (left): **Start**, **Pause**, **Next DJ**, −1 / +1 / +5 minutes, and **Reset** (hold).
- **Warnings**: green, then amber at the time set in **Warn at** (5 minutes by default), red in the last minute, and blinking red once the set runs over. **Screen flash** turns the glow at the screen edges on or off; **Test** previews it.
- **Clear** (hold) empties the lineup.

The lineup and a running set survive a restart of the deck. They are kept in `/data/enginex/mods-state/open-decks/lineup.json`.

## Good to know
- It adds to two of Engine's screen files, the status-bar clock (`TimeIndicator.qml`) and `ControlCenterBlend.qml`. Other Mods that change the clock, such as CPU & RAM and Automix DJ, may not work together with it.
- Performance modes that pause Mods also pause saving. The timer keeps running, and saving catches up afterwards.
- Enabled, but nothing on screen? After repeated crashes EngineX switches off the screens of all Mods. In the Web Console, use **Mods → Restore and reload Mods (Reset Quarantine)**, then restart Engine.

## Remove
Disable or uninstall it under **Mods**, then restart Engine. The lineup file stays until you delete it.

## How it works
- `ControlCenterBlend.qml` creates `Store.qml` (lineup, timer, saving) once, in Engine's Overlay layer. Engine rebuilds the status bar whenever the view changes, so nothing that has to last may be created there.
- `TimeIndicator.qml` and `Tile.qml` look the store up. `Panel.qml` is the manager and `Border.qml` the glow.
- `helper/` is a small Go program that stores the lineup. It listens on `127.0.0.1:17872` only.

## Build and test
```sh
./build.sh                                             # needs Go; writes dist/open-decks-<version>.tar.gz
QT_ENV=<file that sets up Qt 6> ./test/run-e2e.sh      # needs busybox, setarch, Qt 6 with QtTest
node test/validate-hub.cjs <EngineX-OS checkout> dist/open-decks-<version>.tar.gz
```
`test/loader_test.go.txt` runs the package through EngineX's own Mod loader: copy it to `pkg/mods/zz_od_test.go` in an EngineX-OS checkout and run `OPEN_DECKS_PKG=<package> go test -run TestOpenDecksPackage ./pkg/mods/`. `test/sandbox/` drives the Mod with touch events inside the real Engine software.

## Licence
MIT for this Mod's own code. See `NOTICE` for the parts that come from Engine OS and Go. Unofficial, not made or endorsed by inMusic, Denon DJ or Engine DJ.
