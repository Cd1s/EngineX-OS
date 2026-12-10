# EngineX RMX Console & Akai LPD8 Integration (`HF_RMX_FX`)

Architecture, real-time audio contract (`#237`), MIDI mapping, and maintenance guide for the EngineX RMX companion processor (`tools/ui-mod/rmx_dsp.h`, `rmx_shm.h`), userspace ALSA/HTTP daemon (`tools/enginex-rmxd/`), and touchscreen Mod (`docs/mods/src/rmx-lpd8/`).

---

## 1. System Overview

EngineX RMX adds a live performance FX strip, 3-band EQ Isolator, and BPM-locked 4-slot X-Pad sampler controlled by an Akai **LPD8 (MK1 / MK2)** USB MIDI controller, a responsive browser console (`:17840`), and the on-deck Mod panel (`Panel.qml`).

```
+-----------------------+       ALSA Sequencer        +------------------------+
| Akai LPD8 (MK1 / MK2) | <=========================> |     enginex-rmxd       |
+-----------------------+    USB MIDI + LED feedback  | (userspace static bin) |
                                                      |  - ALSA /dev/snd/seq   |
+-----------------------+       HTTP REST :17840      |  - Clock PLL sync      |
| Studio Web UI / QML   | <=========================> |  - WAV PCM bank loader |
+-----------------------+                             +-----------+------------+
                                                                  |
                                            POSIX SHM (/dev/shm/enginex_rmx, v4)
                                                    (lock-free atomics)
                                                                  v
+-----------------------+    SCHED_RR 49 master cb    +------------------------+
|  /usr/bin/Engine DSP  | --------------------------> | libengine-ui-hook.so   |
| (44.1 / 48 / 96 kHz)  | <-------------------------- | sc_rmx_process()       |
+-----------------------+    in-place stereo mix      | -> sc_pfx_process()    |
                                                      +------------------------+
```

The audio hook is gated behind `HF_RMX_FX` (`tools/ui-mod/hook_features.h`) and only injects processing while `/dev/shm/enginex_rmx` reports `connected == 1 && enabled == 1` with matching `SC_RMX_SHM_MAGIC` and `SC_RMX_SHM_VERSION` (`4u`).

---

## 2. Real-Time Audio Contract (`#237`)

All audio-thread code lives in [`tools/ui-mod/rmx_dsp.h`](../tools/ui-mod/rmx_dsp.h) and invokes EngineX's verified Pioneer FX core ([`tools/ui-mod/pioneer_fx.h`](../tools/ui-mod/pioneer_fx.h)):

- **Zero heap allocation, locks, I/O, or `libm`**: `sc_rmx_process()` calls only lock-free atomic loads/stores and polynomial rational approximations (`sc_pfx_tan`, `sc_pfx_exp2`).
- **Off-RT bank preparation**:
  - `rmx_poll()` on `lim_poll_thread` executes `sc_rmx_prepare(&rmx_dsp)`, which initializes `sc_rmx_dsp` once (`SC_RMX_DIRTY -> SC_RMX_PREPARING -> SC_RMX_READY`) and continuously drives `sc_pfx_instance_prepare(&d->pfx)`.
  - `rmx_any_dirty()` reduces the poll wait to `80 ms` whenever `rmx_dsp.pfx` retires an old bank (`SC_PFX_DIRTY`) after an effect switch, ensuring rapid `K4` switches crossfade smoothly across ping-pong banks without clearing large delay buffers on the audio thread.
- **Bounded stack & CPU**: Processing runs in stack-allocated `<= 256`-frame chunks (`< 3 KB` stack). Measured worst-case latency in `tools/ui-mod/test_rt_budget.c` at 96 kHz (`128 frames`) is `~46 us` against a `1333 us` real-time budget (`0` deadline misses).
- **Bit-exact idle bypass**: When `connected && enabled`, if Scene Wet `<= 0.002f` (with settled tail `d->pfx.wet < 1e-5f`), all three Isolator bands sit inside the unity deadband (`0.485..0.515`), and no sampler voice is active, `sc_rmx_process()` copies input bit-for-bit untouched.

---

## 3. DSP Signal Chain

### 3.1 Built-in EngineX Pioneer FX + Dedicated RMX BPM Echo (`K1–K4`)

Scene FX maps `enum sc_rmx_scene_pfx` (`0..7`) onto EngineX's 7 audited algorithms in `pioneer_fx.h` (`sc_pfx_process()`), plus one dedicated RT-safe BPM-synced stereo Echo specifically requested for RMX workflows (`echo_state` cleared off-RT by `sc_rmx_prepare()`):

| `scene_type` | UI Label | Engine Core | Control Calibration |
| --- | --- | --- | --- |
| `0` | **Filter** | `SC_PFX_FILTER` | Bipolar 24 dB/oct TPT-SVF LPF/HPF; sweeps resonant LPF from center if `K2` is neutral |
| `1` | **Echo** | Dedicated RMX BPM Echo | Stereo delay locked to live Deck BPM (`1/8, 1/4, 3/8, 1/2, 3/4, 1/1, 2/1` beats via `K2`), feedback `K3`, mix `K1` |
| `2` | **Dub Echo** | `SC_PFX_DUB_ECHO` | Resonant band-pass + soft-saturated tape echo (`K2` warm/bright character, `K3` feedback) |
| `3` | **Spiral** | `SC_PFX_SPIRAL` | Upward pitch-shifting recirculation delay (preserves dry transient punch at max depth) |
| `4` | **Pitch Echo** | `SC_PFX_PITCH_ECHO` | Dual fifth/octave harmonic pitch-shifted delay |
| `5` | **Space** | `SC_PFX_SPACE` | 3-stage decorrelated allpass diffuser + 6-tap modulated reverb |
| `6` | **Slip Roll** | `SC_PFX_SLIP_ROLL` | Beat-slice circular loop repeater with 64-frame crossfade |
| `7` | **Jet Flanger** | `SC_PFX_FLANGER` | Swept comb flanger with soft regeneration |

### 3.2 Native Engine Effects vs. EngineX `pioneer_fx.h` (Extension Notes)

Denon Engine OS ships 26 stock Beat FX (`Echo`, `Echo Out`, `Swell Verb`, `Delay`, `Flanger`, `Phaser`, `Hold Echo`, `Ping Pong`, `Recycler`, `Roll`, `Stutter Out`, `Riser`, `Pitch Down`, `Scale Down`, `Reverb`, `LFO Verb`, `Reverb Drop`, `Reverse Verb`, `Reverb Rise`, `Flanger (-)`, `Flex Gate`, `BeatBreak`, `LFO Filter`, `Backspin`, `Brake`, `Crush`) and up to 4 per-channel Sweep FX (`Filter`, `Wash`, `Dub Echo`, `Noise`) compiled inside the closed C++ `/usr/bin/Engine` binary.

By design, `rmx_dsp.h` exposes the 7 open-source C11 algorithms in `pioneer_fx.h` plus the dedicated BPM-Synced Echo above so every DSP state runs cleanly on the Master bus without brittle reverse-engineered C++ vtables for 26 separate vendor classes. Adding further RMX staples cleanly (for example `Noise Riser`, `Crush`, `Backspin`, `Vinyl Brake`, or `Auto Gate`) has two supported architectural paths:

1. **Pure open-source C11 path**: Implement audited, RT-safe algorithms inside `pioneer_fx.h` (as additional `SC_PFX_*` modes backed by `test_rt_budget.c` + `test_rt_callback.c`) and extend `sc_rmx_scene_to_pfx()`.
2. **Stock Engine Beat FX / Sweep FX bridge**: Control Denon's existing `ChannelDJFx` / `ChannelSweepFx` units directly via QML / Engine UI hooks (mirroring the `sc_pfx_arm` / challenge architecture in `docs/fx-selector.md`), trading Master-bus routing independence (`FX SOURCE: INPUT / X-PAD`) for direct use of Engine's stock Beat FX slots.

### 3.3 Clean 3-Band EQ Isolator (`K5–K7`)

A Linkwitz-Riley 4th-order (`300 Hz / 3 kHz`) crossover splits the routed bus (`Low`, `Mid`, `High`) with an allpass-aligned Low band (`ap_lp2 + ap_hp2` at `3 kHz`). Each knob sweeps smoothly (`1/128` per sample) from full **Kill (`-∞ dB`)** on the left through a `±1.5%` **Flat (`0 dB`)** center detent to **`+3.5 dB`** (`1.5x` linear gain) on the right.

### 3.4 Hardware Rate Calibration & X-Pad Sampler

- **True DAC sample rate**: `engine_ui_hook.c` resolves Engine's actual hardware ALSA device rate (`44100 Hz` on Prime 4 JC11 `"Audio"` vs. `48000 / 96000 Hz` on standalone players) and passes it to `sc_rmx_process()`.
- **8-voice polyphonic X-Pad sampler**: Linear-interpolated playback resampled accurately from arbitrary WAV rates (`44.1 / 48 kHz`), with `3 ms` soft choke fade-out on same-slot retrigger, per-sample smoothed `K8` volume (`d->smp_level_smooth`), optional `0.5x–2.0x` pitch, 16-step bar Overdub, and source routing (`source_input`, `source_xpad`).
- **Beat Roll latch (`PAD 1–4`)**: Single tap toggles `1/2`, `1/4`, `1/8`, or `1/16` synced via soft PLL to `/v1/enginex/clock` (preferring the actively playing Main deck); tapping another bottom pad seamlessly switches speed while tapping the active pad turns Roll OFF; tapping any Top Pad (`PAD 5–8`) switches sample instrument on the fly (`Kick`, `Snare`, `Clap`, `Hi-Hat`).

---

## 4. `enginex-rmxd` Control Daemon & MIDI Mapping

Source: [`tools/enginex-rmxd/`](../tools/enginex-rmxd/).

- **ALSA Sequencer auto-connect**: Polls `/dev/snd/seq` for Akai LPD8 (MK1/MK2), updates pad LEDs (`0x90`), and calls `rmx_on_usb_disconnect()` on cable unplug to release latched rolls safely.
- **Akai LPD8 Presets**:
  - `0` (**Mixxx Auto**): `Ch1 (P1)` accepts `CC 0..7`; `Ch2–4 (P2–4)` accept `CC 1..8`; MK2 accepts `CC 70..77`.
  - `1` (**CC 1–8 Fixed**): Fixed `CC 1..8` across channels + MK2 `CC 70..77`.
  - `2` (**7 Knobs K2–K8**): Maps physical `CC 1..7` onto `K1, K2, K3, K5, K6, K7, K8` (`CC 0` optional for `K4`), plus full **MIDI Learn** (`knob_cc`, `pad_note`, `pad_cc`) persisted atomically in `/data/enginex/rmx/config.json`.
- **HTTP API & Studio Web UI (`0.0.0.0:17840`)**:
  - `GET /` — Single-screen `100dvh` responsive HTML5/SVG rotary studio console (`mixxx_ui.h`) with `<dialog closedby="any">` Settings modal.
  - `GET /api/state`, `GET /api/control?...`, `GET /api/pad?...`, `GET /api/selector?...`, `GET /api/learn?...`, `POST /api/upload?slot=0..3` (16/24-bit WAV upload to Bank 1–4), `GET /health`.

---

## 5. Build, Verification & Hardware Deployment

### Host Verification Suite

```sh
# 1. DSP unit tests (ASan + UBSan)
gcc -std=c11 -O2 -Wall -Wextra -Werror -fsanitize=address,undefined tools/ui-mod/test_rmx_dsp.c -lm -o /tmp/test_rmx_dsp && /tmp/test_rmx_dsp

# 2. Daemon, MIDI mapping, WAV loader & Clock parser tests (ASan + UBSan)
gcc -std=c11 -O2 -Wall -Wextra -Werror -fsanitize=address,undefined tools/enginex-rmxd/test_enginex_rmxd.c -lm -o /tmp/test_enginex_rmxd && /tmp/test_enginex_rmxd

# 3. #237 RT audio budget verification (zero deadline misses @ 96 kHz)
gcc -std=c11 -O2 -Wall -Wextra -Werror tools/ui-mod/test_rt_budget.c -lm -lpthread -o /tmp/test_rt_budget && /tmp/test_rt_budget

# 4. Feature table & official Mods integrity checks
python3 tools/ui-mod/check_hook_features.py
python3 docs/mods/test_mods.py
```

### Live Volatile Testing on Hardware (PRIME 4)

```sh
sh tools/enginex-rmxd/deploy_ssh.sh test root@<PRIME4_IP>
sh tools/enginex-rmxd/deploy_ssh.sh status root@<PRIME4_IP>
sh tools/enginex-rmxd/deploy_ssh.sh rollback root@<PRIME4_IP>
```

> **Note on Firmware Version (`5.4.0.1` vs `5.4.0.2`)**: `deploy_ssh.sh test` pushes only the volatile hook overlay (`/data/enginex/rmx-test/libengine-ui-hook.so` via `/run/systemd/system/engine.service.d/`) and the `rmx-lpd8` daemon/QML mod. It does **not** upgrade `/etc/enginex/version.txt`, Go daemons, or the rootfs to `5.4.0.2`. Upgrade the unit to `5.4.0.2` via **Settings → About / Update → Update** (or `*-Update.img`), then re-run `deploy_ssh.sh test` until PR `#437` ships in a release image.
> **Binary Hygiene**: Never commit built binaries under `docs/mods/src/rmx-lpd8/bin/` (`rm -rf docs/mods/src/rmx-lpd8/bin` before staging commits).
