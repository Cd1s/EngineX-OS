# DVS Phase 2: capture and calibration lab

**Standalone diagnostic, not deck transport.** Apply the pinned Phase 1
`issue333-dvs.patch`, its `arm32-333-fix.patch`, then this additive patch.
No Engine service, mixer route, Web Console endpoint or device is enabled.

## Run it

On a lab machine with Go/CGO, alsa-utils and an independent **confirmed**
capture device, select the correct line/phono preamp and verify its actual
negotiated rate/channel order:
```sh
go build -o /tmp/dvs-scope ./tools/dvs/scope
/tmp/dvs-scope -rate 48000 -device hw:1,0 # example only; never guess deck device IDs
# Or feed stereo signed 16-bit little-endian raw PCM from an existing, authorized
# *live-paced* source without opening a device in this process:
your-capture-source | /tmp/dvs-scope -rate 44100
```
Open `http://127.0.0.1:8187/` locally, stop with Ctrl+C. `hw:1,0` is
illustrative, **not** a board assignment. Never open a physical capture device
already owned by Engine. A deck without alsa-utils must supply captured PCM
from an independently verified route. No PCM recording, outbound service or
network dependency. Replay files at their sample rate; an unpaced writer
will intentionally drop packets when the consumer falls behind.

**Pipeline.** In process, initialize `NewSynthetic` off RT; register its
borrowed `CaptureRing()` pointer (C-owned) and feed `dvs_ring_push` from
exactly one C producer. Feed 1–256 stereo S16 frames at a time; split larger
device periods into fixed chunks, never retry a rejected input from RT.
Release/acquire SPSC indices use 32-bit native atomics, unsigned wraparound,
16 fixed slots, no mutex, wait loop, allocation, Go call or OS call in push.
Init touches ring pages but does not certify resident pages on deck; deployment
must pin/verify residency itself. A full ring drops a **new** packet and marks
the next accepted packet discontinuous. The consumer resets decoder history,
not the prebuilt LUT, before decoding post-gap audio; partial XY windows are
invalidated. A 4 MiB LUT per active instance is created at startup. Stop/join
both sides before freeing the instance. A C pointer is **not** cross-process
transport. The optional Go arecord adapter runs in a separate worker, never
on a real-time thread, and passes a fixed argv without a shell.

**HTTP contract.** `GET /` serves an embedded, dependency-free Canvas view.
`GET /snapshot` returns versioned JSON at most once per 50 ms of input
(`sequence` repeats between frames). Three preallocated snapshot generations,
leased without copying the XY array, decouple readers from the writer; a slow
reader may miss a frame and cannot cause unbounded ring growth. No streaming
client queue; four simultaneous JSON encoders maximum, excess receive HTTP 429. Initial, stale (>250 ms since publication), and discontinuous
snapshots return HTTP 503 with mode `offline`. Calibration data is private:
if integrated, mount only inside the existing authenticated, anti-relay
console handler, using `StripPrefix` and a trailing slash. Do not expose the
standalone handler on a LAN or relay. The lab binary binds numeric loopback
only and rejects other Host headers.

- `xy`: 256 chronological **raw**, pre-calibration [left,right] int16
  pairs; a rational decimator spans exactly 2205 or 2400 input frames.
- `left_dbfs`, `right_dbfs`, `balance_db_l_minus_r`, full-scale peak,
  clipped-frame fraction (either channel ≥32760/32768), centered L/R
  correlation, raw rotation sign, and decoder phase error. Phase SNR is
  **not analog SNR**: 10 log10(mean phase step² / variance), clipped to
  −120..80 dB. A stopped record, wobbly cable, unconditioned low phono
  level, or asymmetric gain can all lower this value.
- `absolute` requires the core's confirmed adjacent LFSR windows and a
  coherent, unclipped, reasonably balanced input. The core's alpha-beta
  velocity smoother supplies pitch ratio. Valid motion without confirmed
  bits is `relative` (odometry only). A first bad window gives `lead-in`
  with unusable position/pitch; two consecutive bad windows give
  `no-signal`. The lab gate is phase SNR >6 dB, |L−R| <12 dB, <1% clipped
  frames; these are prototype thresholds, not hardware calibration.
- `raw_rotation` can identify an orientation disagreement **with reference
  to a known forward-moving platter**. Swapping channels and reversing one
  polarity produce the same handedness; reverse vinyl motion can too.
  Never infer the exact wiring fault or auto-invert based only on rotation.
  Use the explicit calibration flags and a known reference.

## Verification boundaries

Fixtures exercise the Phase 1 synthetic two-amplitude 1 kHz profile,
`b[k+20]=b[k+17] XOR b[k]`, seed 0x4d5a7, oldest bit packed at bit 0.
First eight synthetic bytes: `a7 d5 d4 bc 08 e5 ec 2f`. These are
**not verified Serato CV02.5 goldens**. No manufacturer media, pressing
capture, proprietary track or externally sourced recording is distributed.
For a supported commercial profile obtain rights-cleared forward/reverse
reference captures and ground-truth time offsets, then verify both sides,
lead-in, AM thresholds/polarity, needle-drop mapping, swap/invert ambiguity,
gain/SNR, nonlinear preamp clipping and drift. Measure callback time, drops
and ALSA XRUNs for each board. No stock Engine position/seek integration
or real deck response is asserted.
