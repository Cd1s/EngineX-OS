# AI Beatgrid Engine (`pkg/beatgrid`)

Status: integrated behind the `ai_beatgrid` setting (default off).

## Model selection & benchmarks

The embedded default model is **`pkg/beatgrid/model.bgxw`** (`155,787` B, `-72.5%` vs legacy `v2s2.ebgw` `566,382` B): a clean-room BeatGridX Stage 3b Family D (`DiagSSM`) per-channel INT8 student (`D128_enginex_12k_ema`, `c1=16, c2=32, h=90, n_layers=6`, `bn_folded=true`).

- **Provenance & prior-odds calibration:** Derived directly from frozen BeatGridX Stage 3b [`models/D128_enginex_12k_ema.int8.bgxw`](https://github.com/Cd1s/BeatGridX/blob/main/models/D128_enginex_12k_ema.int8.bgxw) (SHA-256 `73af62ae9802c01318fe69e674ab1e048140bfe67827c179497698a7eb28542b`, `Cd1s/BeatGridX` commit `b3cf160`; Gate 1 benchmark archived at `10a00f1`) by shifting only the two FP32 logit biases `head.bias[0] -= 1.50` (beat) and `head.bias[1] -= 2.50` (downbeat) to undo the `0.5 * ln(pos_weight)` training prior-odds offset (`pos_weight_beat=21.1`, `pos_weight_down=93.8` under `0.5 BCE + 0.5 KD`). All other 93 tensors and the BGXW header are byte-identical (`SHA-256 f2c8d0813a0768a944ae99b25556396f5e9532ac98a0dc0dcdd833985da04442`). The shift was selected strictly on the non-test `val_r4` split (`n=173`, zero unseen test sets touched), where EngineX-OS `pkg/beatgrid.Fit` improves over `v2s2.ebgw` from `13 -> 0` errors, `ALL F70 0.6860 -> 0.8342`, `ALL F20 0.4299 -> 0.6507`, `acc1 0.6750 -> 0.8035`, `REAL F70 0.6185 -> 0.8031`, `REAL dF70 0.5753 -> 0.8621`, and `REAL bar_ok 0.6829 -> 0.8800`, while keeping silence fallback (`maxBeat=0.168 < 0.30`) and `Refine`/`AuditGrid` bar-phase checks cleanly above threshold.
- **Unseen clean benchmarks (BeatGridX Gate 1, `3,875` tracks across 9 unseen datasets, `0` runtime errors on all `3,874` decodable tracks):**
  - Pooled 5 unseen synthetic sets (`s2_all_5_clean`, `n=616`): `F70 0.9212` vs `v2s2_refine` `0.7162` (`+0.2050`, `p=3.29e-37`) and `enginex_main` `0.6707`; `F10 0.8631` vs `0.5710`; `acc1 0.9107` vs `0.6351`.
  - Unseen real music: GTZAN (`n=999`) `F70 0.8410 / dF70 0.5692` (vs `enginex_main` `0.7314 / 0.1712`, `v2s2_path` `n=50` `0.7917 / 0.5044`); Ballroom (`n=685`) `F70 0.8761 / dF70 0.5450 / acc1 0.8190`; GiantSteps Tempo (`661` scored EDM tracks) `acc1 0.8926 / acc2 0.9667` (vs `enginex_main` `0.7126 / 0.7806`, `v2s2_path` `n=95` `0.8316 / 0.8947`); Harmonix (`n=911`, mel-only) `F70 0.9158 / dF70 0.8039 / acc1 0.8661`.
- **Single-core 5-min 44.1 kHz latency (`Oracle-Batam-arm`, `GOMAXPROCS=1`):**
  - `model.bgxw` (`D128` INT8 DiagSSM, `155,787` B): full `Analyze` **`1.65 s` ARM64 / `2.39 s` ARMv7** (`BenchmarkForward5min`: `0.956 s/op` ARM64, `1.235 s/op` ARMv7, `9 allocs/op`) — `1.68×` ARM64 / `1.87×` ARMv7 faster than the pre-PR `main` `v2s2.ebgw` baseline (`2.77 s` ARM64 / `4.47 s` ARMv7) and `410.6 KB` smaller.
  - Legacy `v2s2.ebgw` (`ch=64, stride=2`, `566,382` B, shipped in `5.4.0.2`): optimized full `Analyze` `1.57 s` ARM64 / `2.23 s` ARMv7 (`BenchmarkForward5min`: `0.954 s/op` ARM64 / `1.179 s/op` ARMv7, `33–34 allocs/op`).

`DefaultModel()` loads `/data/enginex/beatgrid-model.ebgw` when present (reloading automatically on file size/mtime change; `LoadModel` auto-detects both `BGXW` and legacy `EBGW` magic) so custom weights can be dropped in without reflashing, and otherwise returns the embedded `model.bgxw` student.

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
2. **Network** (`bgxw.go`, `model.go`): native BGXW v1 runtime (Families `D` DiagSSM, `A` ResTCN, `B` DSTCN in FP32 or per-channel INT8) plus legacy EBGW v1 TCN support, auto-selected by container magic in `LoadModel`. The embedded `model.bgxw` (`D128` INT8 DiagSSM) runs a 2-stage strided/pooled 2D conv stem (`16 -> 32 -> 90`) followed by 6 bidirectional diagonal state-space layers (full-track receptive field in float64 recurrence) → beat and downbeat activations; linear in track length, pure Go, no cgo.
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
