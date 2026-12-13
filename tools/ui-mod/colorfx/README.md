# ColorFX processors (portable module)

Twelve Color FX processors as reusable real-time DSP: Filter, Crush, Echo, Dub Echo, Noise, Pitch, Reverb, Space, Sweep,
Jet, Gate Comp and Auto Tune. C99, header-only, planar float32, allocation-free and lock-free in `process`, no libm, no
Engine specifics. `tools/ui-mod/engine_ui_hook.c` is the only Engine-facing glue.

- `cfx.h`: the processor interface and its contract (prepare, reset, set_parameter, process, latency). Read its header comment.
- `cfx_prim.h`: shared primitives (math, smoothers, delay lines, all-pass, comb, SVF, biquad, LFO, noise, envelope, control
  mapping). Its API is stable: add functions, never change one.
- `cfx_<effect>.h`: one header per effect (`struct cfx_<effect>` with `struct cfx_processor base` first, `cfx_<effect>_vtbl`,
  `cfx_<effect>_create()`). Helper headers of a group: `cfx_tape.h` (Echo, Jet), `cfx_pitchshift.h` (Pitch, Auto Tune),
  `cfx_dynamics.h` (Gate Comp).
- `cfx_all.h`: the registry (`cfx_create`, `cfx_effect_name`, `union cfx_any`).
- `cfx_test.h`: the host test kit and `cfx_t_conformance()`, the contract suite every effect must pass at 44.1, 48 and 96 kHz.
- `test_cfx_*.c`: unit tests. `run_tests.sh`: builds and runs them (see its header for armhf and sanitizer variants).
- `params/<effect>.md`: parameter table and control curves of each effect.

Build and run the tests on an ARM build host (aarch64 with native 32-bit support, so the armhf binaries run directly), not on a developer laptop: see `run_tests.sh`.

Reference captures (black-box recordings of the original effects) stay outside git, in the private corpus on the build
host; a differential test reads them from a path given at run time and skips cleanly when it is absent.
