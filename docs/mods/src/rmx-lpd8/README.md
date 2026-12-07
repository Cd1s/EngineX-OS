# EngineX RMX Studio — Pioneer FX & Akai LPD8 (`HF_RMX_FX`)

Native lock-free C11 real-time FX processor & sampler (`tools/ui-mod/rmx_dsp.h`, `rmx_shm.h`) coupled to `enginex-rmxd` (`/dev/snd/seq` + local HTTP/WebUI on port `17840`), running directly on EngineX OS's master audio callback (`#237` RT-safe).

## Features
- **EngineX Pioneer FX Core (`pioneer_fx.h` `SC_PFX_*`) + Dedicated BPM Echo**: Scene FX selects among EngineX's 7 proven built-in effects (`Filter`, `Dub Echo`, `Spiral`, `Pitch Echo`, `Space`, `Slip Roll`, `Jet Flanger`) plus a dedicated RT-safe **BPM-Synced RMX Echo** (`1/8..2/1` beats), paired with a clean **3-Band LR4 EQ Isolator** (`300 Hz / 3 kHz`, Kill to `+3.5 dB`). See [`docs/rmx-lpd8.md`](../../../rmx-lpd8.md) for maintainer architecture documentation.
- **Automatic Hardware Rate Calibration**: reads internal console DAC rate (e.g. `44100 Hz` on Prime 4 `"Audio"`, `48000 Hz` on SC5000/SC6000) and smooths sampler level per-sample.
- **Akai LPD8 MK1 / MK2 Plug & Play**:
  - Supports **Program 1 (`CC 0..7`)** and **Programs 2–4 (`CC 1..8`)**, MK2 (`CC 70..77`), `PROG CHANGE` (`0xC0`), all 4 LPD8 pad note layouts, plus optional `7-Knob (K2..K8)` mode and full MIDI Learn.
  - **Top Pads (`PAD 5–8`)**: Select + trigger `Kick`, `Snare`, `Clap`, `Hi-Hat` (switching sample smoothly mid-roll).
  - **Bottom Pads (`PAD 1–4`)**: Single-tap latched Roll toggle (`1/2`, `1/4`, `1/8`, `1/16`) with speed switching on tap and second-tap off, tightly PLL-locked to the live playing Main deck BPM.
- **Control Surfaces**:
  1. **Web Studio Console**: `http://<PLAYER_IP>:17840/` — full single-screen responsive hardware console with interactive rotary SVG knobs, live beat LEDs, WAV uploader & native `<dialog>` Settings modal.
  2. **Built-in Touchscreen**: **EngineX Settings → Mods → rmx-lpd8** (`Panel.qml`) with Console + integrated `⚙ AJUSTES`.
  3. **EngineX Control Center (`:8080`)**: Toggle `RMX FX` in the Audio section (`HF_RMX_FX`).
