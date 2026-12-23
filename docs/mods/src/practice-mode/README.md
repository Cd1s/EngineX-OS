# Practice Mode (v1.0.1)

Ear-training UI mod for **EngineX OS 5.4.0.4 r3** (the author tested 1.0.0 on a Denon DJ SC5000 Prime; 1.0.1 has been tested in a software sandbox only; compatible with English and Spanish UI packs).

## Features
- **3 stages** on the deck BPM / `EAR` badge: hold the BPM to start from Normal, then tap the badge to go on. In Normal a short tap on the BPM does what it does without the Mod.
  1. **EAR 1 (Blue):** Hides BPM, Pitch %, Key, Phase Meter, and the main moving waveform while keeping the static track overview visible (ideal for verifying first-beat / beatgrid alignment and needle drop).
  2. **EAR 2 (Amber):** Hides everything above plus the static track overview, and blocks accidental needle-drop touches on the hidden overview area.
  3. **Normal:** Restores all standard EngineX OS visual elements and touch controls.
- **Quick-peek beatgrid check:** While in `EAR 1` or `EAR 2`, tap directly on the moving waveform area to temporarily reveal or hide it per deck.
- **Editors:** Beat Grid Edit shows the BPM and both waveforms as usual. In the Cue Editor the moving waveform stays hidden while practising; tap its area to show it.
- **Lightweight & native:** Pure QML using native `opacity: 0` control with a single shared `QtObject` state—no overlay rectangles, no background timers, no database writes, and no network access.

## Installation
1. Open the EngineX OS Web Console at `http://<deck-ip>:8080`.
2. Go to **Extras → EngineX Mod Hub**.
3. Drag and drop `practice-mode-1.0.1.tar.gz` into the upload area.
4. Restart the Engine UI when prompted.

*(Alternative: extract the archive into `/mods/practice-mode/` on a USB drive.)*

## Uninstall
Open **Extras → EngineX Mod Hub** in the Web Console, click **Uninstall** next to **Practice Mode**, and restart the Engine UI.

## Notes
- Built on EngineX OS **5.4.0.4 r3** QML files. Future major UI updates may require updating the QML overrides.
- Pure QML source included in this package; licensed under **GPL-3.0-or-later** to match EngineX OS.
