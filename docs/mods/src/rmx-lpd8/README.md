# EngineX RMX Studio — Akai LPD8 FX & Micro-Sampler Mod

Opt-in Akai LPD8 MK1/MK2 performance FX and micro-sampler Mod with an RT-safe Engine master-bus audio backend (`rmx_dsp.h` / `rmx_reader.h`). When the Mod is not running, Engine locks 0 KB of extra memory, spawns 0 threads, and leaves stock audio bit-exact.

## Features
- **RT-Safe Master Audio Integration (`#237`)**:
  - Zero `mmap()` of `/dev/shm` in Engine (`pread`/`pwrite` on a lazy on-demand worker thread only).
  - Immutable double-buffered generation-published sample banks with explicit reader acknowledgement.
  - Producer-death fail-closed handling (PID check + 500 ms heartbeat timeout -> 5 ms click-free ramp back to bit-exact bypass).
  - All audio buffers allocated lazily via `sc_mem_take()` only when used; peaks protected by EngineX's Master Limiter.
- **8 Scene FX Modes**: Reuses 7 built-in EngineX Pioneer FX (`Filter`, `Dub Echo`, `Spiral`, `Pitch Echo`, `Space`, `Slip Roll`, `Jet Flanger`) plus a dedicated BPM-synced stereo `Echo`.
- **3-Band EQ Isolator (300 Hz / 3 kHz)**: Zero-libm bilinear crossover with full kill, flat deadband, +6 dB boost, and click-free gain glide.
- **X-Pad 8-Voice Polyphonic Micro-Sampler**:
  - Clean-room EngineX factory drum synth (`Kick`, `Snare`, `Clap`, `Hi-Hat`) plus custom 16/24/32-bit WAV bank loading (`bank1..bank4`).
  - **Top Pads (`PAD 5–8`)**: Select + trigger `Kick`, `Snare`, `Clap`, `Hi-Hat` (switching sample smoothly mid-roll).
  - **Bottom Pads (`PAD 1–4`)**: Single-tap latched Roll toggle (`1/2`, `1/4`, `1/8`, `1/16`) + 16-step 1-bar Overdub sequencer locked to the live playing Main deck BPM.
- **Akai LPD8 MK1 / MK2 Plug & Play**: Supports Program 1 (`CC 0..7`), Programs 2–4 (`CC 1..8`), MK2 (`CC 70..77`), `PROG CHANGE`, optional `7-Knob (K2..K8)` mode, and full MIDI Learn.
- **Control Surfaces**:
  1. **Web Studio Console**: `http://<PLAYER_IP>:17840/` — full single-screen responsive hardware console with interactive rotary SVG knobs, live beat LEDs, WAV uploader & Settings modal.
  2. **Built-in Touchscreen**: **EngineX Settings → Mods → rmx-lpd8** (`Panel.qml`).

## Provenance

All files are original EngineX OS code attributed in `tools/enginex-rmxd/PROVENANCE.md` under GPL-3.0-or-later.
