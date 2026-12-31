# RMX LPD8 provenance

All files in the RMX LPD8 daemon, control UI, and RT-safe Engine audio backend are original EngineX OS code authored by Javi Saenz / JaviLabarumDJ under GPL-3.0-or-later, with the repository's existing exception where applicable. No Mixxx source code or synthesis constants are included.

| File | Origin | Attribution |
| --- | --- | --- |
| `tools/enginex-rmxd/enginex_rmxd.c` | Original EngineX OS code (ALSA Sequencer / RawMIDI + HTTP daemon + SHM producer heartbeat) | Javi Saenz / JaviLabarumDJ |
| `tools/enginex-rmxd/enginex_rmxd_core.h` | Original EngineX OS code (LPD8 mapping, RIFF/WAVE loader, clean-room xorshift32 percussive synth, immutable double-buffered SHM publication) | Javi Saenz / JaviLabarumDJ |
| `tools/enginex-rmxd/mixxx_ui.h` | Original EngineX OS code (HTML/CSS/JS studio console UI) | Javi Saenz / JaviLabarumDJ |
| `tools/ui-mod/rmx_shm.h` | Original EngineX OS code (v5 SHM ABI with generation-published sample banks & reader ack) | Javi Saenz / JaviLabarumDJ |
| `tools/ui-mod/rmx_dsp.h` | Original EngineX OS code (RT-safe 3-band bilinear isolator, 8-voice micro-sampler + beat roll + overdub, lazy stereo echo; reuses EngineX `pioneer_fx.h`) | Javi Saenz / JaviLabarumDJ |
| `tools/ui-mod/rmx_reader.h` | Original EngineX OS code (non-RT `pread`/`pwrite` SHM reader, PID/heartbeat fail-closed, lazy `sc_mem_take()` preparation) | Javi Saenz / JaviLabarumDJ |
| `tools/ui-mod/test_rmx_dsp.c` | Original EngineX OS code (DSP, TSan concurrency, fail-closed, and corrupted-SHM unit tests) | Javi Saenz / JaviLabarumDJ |
| `docs/mods/src/rmx-lpd8/Panel.qml` | Original EngineX OS code (touchscreen QML control panel) | Javi Saenz / JaviLabarumDJ |
| `docs/mods/src/rmx-lpd8/start.sh` | Original EngineX OS code (Mod launcher) | Javi Saenz / JaviLabarumDJ |
