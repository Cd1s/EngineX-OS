# AI Beatgrid Engine (`pkg/beatgrid`)

Status: integrated behind the `ai_beatgrid` setting (default off).

## Model selection & benchmarks

Two trained EBGW v1 students (`c1=16, c2=32, blocks=10, kernel=3, pool2=4`) were evaluated on `amd64` with `BenchmarkForward5min` (15,000 frames / 5-minute track) and synthetic barred/fluid DJ fixtures:

- `v2` (`ch=48, stride=1`, `333,478` B): `1.352 s/op`, `8,799,077 B/op` (`8.39 MiB`, 35 allocs/op); lower bar-phase separation (`barConf` `0.069–0.264` on DJ scenarios; missed 72 BPM downbeat and drifted to `113.65 BPM` on a 120→128 BPM fluid track).
- `v2s2` (`ch=64, stride=2`, `566,382` B): `1.350 s/op`, `7,840,549 B/op` (`7.48 MiB`, 34 allocs/op); selected and embedded as `pkg/beatgrid/model.ebgw`. Halving the TCN frame count via `stride=2` offsets the wider `ch=64` backbone so runtime allocation drops by ~`0.91 MiB` and inference stays slightly faster while doubling temporal receptive field, lifting DJ `barConf` to `0.728–0.950`, preserving 72 BPM downbeats (`dF1=1.00`), and tracking 120→128 BPM fluid drift (`bF1=1.00`, `dF1=1.00`).

`DefaultModel()` loads `/data/enginex/beatgrid-model.ebgw` when present (reloading automatically on file size/mtime change) so future BeatGridX weights can be dropped in without reflashing, and otherwise returns the embedded `model.ebgw` student.

## What it does

For tracks EngineX itself analyses (downloads and streams imported by `pkg/webui` jobs), the engine
replaces the BPM and beatgrid of the current analyzer (`pkg/analyzer`) with:

- a BPM over a wide range (55–215) with the metrical level chosen by a trained network, not by folding
  into 88–175;
- a grid whose beat 0 is a real downbeat (`beatNumber % 4 == 0` on bar starts), which the current
  analyzer does not attempt;
- a constant two-anchor grid when one tempo holds the whole track (Engine's own shape), else a fluid
  grid (one anchor per beat, collinear runs merged), which Engine stores and plays since #343;
- grid lines moved onto the beat's attack by a DSP fine alignment (≤ 30 ms, only when the evidence is
  sharp).

The current analyzer stays the fallback: whenever the engine finds no usable beat structure, or the
model is unavailable, the analyzer's result is kept unchanged. Key, waveforms, cues and loops are never
touched. Nothing runs in Engine's audio thread: analysis runs in the stream-sync process under
`pkg/resourceguard` (CPU 3, SCHED_IDLE, nice 19, idle I/O), at import time, and the result is stored in
the library like any analysis.

A grid audit (`GET /v1/enginex/beatgrid/audit`) compares an existing grid with the engine's and
classifies it (tempo octave, wrong tempo, drift, off-beat, phase, bar 1, needs fluid). A repair
(`POST /v1/enginex/beatgrid/repair`) is offered only when the engine is confident, and only for
lossless files whose grid is not locked, not edited on the deck and not from rekordbox.

## Pipeline

1. **Frontend** (`frontend.go`): mono → 22.05 kHz (Kaiser windowed sinc), 1024-point STFT, hop 441
   (50 fps), 128 Slaney mel bands 30–11000 Hz, `log1p(1000·x)` — the Beat This! frontend, so the network
   can be trained on the public Beat This! spectrograms. Bit-exact at 22.05 kHz; at 44.1/48 kHz it differs
   from soxr only in the top bands (mean 0.009), and training augments those bands.
2. **Network** (`model.go`): conv 3×3 (16) → pool → depthwise-separable conv (32) → pool → linear →
   10 dilated residual convolutions (receptive field about ±20 s) → beat and downbeat activations.
   Linear in track length; weights embedded (EBGW format, `ebg/export.py`); pure Go, no cgo.
3. **Grid fitter** (`fitter.go`): tempo candidates by on-beat/off-beat comb contrast; the candidate whose
   grid best explains the network's beat peaks wins (so the metrical level is the network's); whole-track
   comb refinement and a robust line through the matched peaks give the period to sub-millisecond
   precision over the track; constant grid if ≥ 90 % of peaks hold within ±35 ms, else fluid beats; bar
   phase by the mean downbeat activation per beat position mod 4.
4. **Fine alignment** (`align.go`): a 1 kHz onset envelope (kick band + high band) folded around the
   grid; the grid moves to the transient peak minus the envelope's measured lag (1.4 ms).
5. **Audit / repair** (`audit.go`, `pkg/enginedb/beatgrid_repair.go`).

## Library safety contract

- Repairs write only the adjusted grid (`grids[1]`); the default grid stays byte-identical, so Engine's
  grid reset restores the original. The first repair on a drive leaves `m.db.bak.beatgrid`.
- Refused: `isBeatGridLocked`, adjusted ≠ default (edited on the deck), rekordbox/bridge rows
  (`pdbImportKey`, `thirdPartySourceId`), a row whose `beatData` changed since the audit, malformed
  anchors. Conditional `UPDATE … WHERE beatData = <audited>` and read-back.
- While Engine has the library open, a repair joins the drive's pending edits (`enginex-pending.json`,
  `beatGrids`) and is applied by the next mount's `ApplyPending`, before Engine opens the drive.
- Import path: `analyzer.Library.Import` already keeps locked grids and existing analyses; the engine
  only changes the `Result` it is given.
- MP3/M4A are audit-only until decoder start offsets are verified against Engine's decoder.

## Licences

- Beat This! (CPJKU, MIT): frontend definition, loss (shift-tolerant BCE) and the teacher used for
  comparison. Training spectrograms: Zenodo 13922116 (CC BY 4.0); annotations
  `CPJKU/beat_this_annotations` (MIT). Some source recordings are copyrighted (authors' note); the
  shipped weights contain no audio.
- No AGPL code (dj-usb-tkit is benchmarked out of tree only).
