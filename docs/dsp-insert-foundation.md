# RFC: DSP insert foundation for EngineX 5.4

This is an AI-assisted, component-tested source proposal. It is not a device
release or a hardware-tested audio insert. No Engine hook includes, calls or
links this component; no Mod manifest, UI, service, installer, firmware
version or device setting is changed. Nothing is enabled on a controller.

## Purpose and current scope

EngineX already has planar PCM output access and per-channel Color FX hooks,
but no general audio-insert Mod API. This proposal starts a small C interface
in tools/dsp-insert/ that a trusted future Engine adapter can call. It does
not infer physical channel identity from the Color FX allocation order.

Implemented here:

- Typed routes: mixer channels 1..4 before/after the fader; Main, Booth,
  Headphones and Zone after mixing.
- An immutable capability binds one route to a nonzero owner token, format
  epoch, observed sample rate, maximum block length and stereo float32 PCM.
- C ABI declarations with private C-host storage; a C++ consumer can use an
  opaque handle. This is an experimental source interface, not a frozen
  binary ABI, IPC protocol or plug-in SDK.
- Exact inactive/unity bypass, including signed zero and unchanged raw sample
  bits. The reference gain attenuator demonstrates actual in-place processing
  with a fixed 10 ms parameter ramp and no queued audio frames.
- Bounded atomic publication, try-once publisher/render ownership, and a
  maximum three-second monotonic authorization lease. Expiry is checked by
  the renderer using a caller-supplied timestamp even if the publisher stops
  midway through updating the mailbox.
- Separate state per instance. Wrong routes, owners, format epochs, sample
  rates, unsupported processors and invalid buffers are rejected untouched.

There is no arbitrary function-pointer processor, shared-library loader, EQ,
subharmonic synthesizer, VST host or live Mod Hub connection in this PR. The
only reference processors are bypass and gain attenuation from 0 to 1.
The contract keeps a future format adapter separate from routing and control.

## Host contract and lifecycle

A future adapter must prove the actual build, product, render owner, route and
format before constructing an observed capability. EX_DSP_CAP_OBSERVED is a
trusted host assertion, not a hardware probe or security boundary.

Channel IDs must be mapped from verified channel identity, not from the
first free Color FX slot or the order knobs happen to move. A digital deck
feed is not automatically every external Line/Phono/Mic input. Missing or
unverified routes must not be advertised to Mods.

Storage is defined in dsp_insert_internal.h for the C host and must be
allocated/pre-touched outside render, kept resident, and remain alive for
all callers. Initialize only before threads start, or after both publisher
and renderer have fully quiesced. Reinitialization changes the format epoch;
old commands must fail validation. No concurrent reset, free or hot unload is
supported.

One instance owns one stereo stream. A competing render call skips optional
processing immediately. The host must not supply two concurrently writable
views of the same PCM buffers. Invalid calls leave buffers unchanged, so the
original Engine-rendered audio remains available to the caller.

Both arrays must be disjoint, aligned and have at least frames samples.
The component rejects overlapping ranges, null pointers, oversize blocks and
metadata mismatches. It cannot determine the allocated length of an otherwise
valid C pointer. The host owns that requirement.

Control publishes a complete command with route, owner, epoch, processor,
gain and deadline. Flags, structure sizes and ABI versions fail closed.
Invalid commands never renew a lease. An unchanged gain heartbeat must not
restart its ramp. Publication is serialized with one compare-exchange;
competing producers return BUSY, with no spin or blocking.

The renderer makes one atomic snapshot attempt per block. Atomic words and
a sequentially consistent sequence check prevent torn C data races. A missed
or interrupted update keeps the prior snapshot, whose deadline still expires.
The 32-bit publication counter wraps normally; like other finite sequence
mailboxes, a reader must not be suspended across 2^31 complete publications.

The host passes the same monotonic clock domain to control and render,
reusing its existing once-per-master-block clock read. There is no clock
syscall here. A deadline must be later than publication and at most three
seconds away. Expiry starts a 10 ms return to unity on the first callback
at/after the deadline. The total reaction therefore includes one callback
boundary and that ramp. No callbacks means no library work; the next valid
callback still checks the deadline. Clock regression revokes the cached
lease, which does not re-engage without fresh publication.

The fixed instance binding is immutable. A source/layout/rate/owner change
requires adapter-side quiescence and a new observed epoch; this prototype
does not claim a seamless physical device format transition.

## Real-time and signal properties

The component performs no allocation/free, lock wait, I/O, logging, clock
read, dynamic loading, format conversion, resampling, codec operation or
audio queuing. Loops are bounded by six mailbox words or the validated block
length. All atomics are always-lock-free 32-bit unsigned words, checked at
compile time, including on armhf. No 64-bit atomic is required.

The 10 ms ramp smooths the coefficient; it is not a 10 ms playback delay.
The ramp endpoint is assigned exactly, and continued processing is
independent of how samples are partitioned into blocks. A unity path does
not multiply, sanitize or rewrite PCM. While gain is active, non-finite
samples become zero and subnormal input/output is flushed. Finite normal
samples are multiplied by a bounded gain; no limiter/soft clipper is added.

This is uncompressed native PCM, not a bit-perfect claim for active DSP.
It does not prove inaudible transitions for all material, THD+N, total
device latency, scheduler margin or zero xruns. In particular a timing
check after arbitrary plug-in code returns cannot stop code that hangs.

## Subsequent adapters and Mod/VST work

1. **Engine output adapter:** observe and validate the actual build/layout/
   sample rate and bind named outputs. Preserve the stock resampler and final
   output guards. Add the component to the production callback and existing
   test_rt_callback.c only with that integration, including strict off parity.
2. **Channel adapter:** establish stable mixer channel IDs, verify pre/post
   positions, Line/Phono/USB/CUE/Zone behavior and independence from Sweep FX
   knob position/selection. No route is enabled merely because it has an enum.
3. **Mod control:** design a capability/ABI requirement, validated processor
   IDs/parameters, persistent profiles and quarantine/disable semantics.
   Keep the PCM stream out of Go, QML, browser and network control paths.
4. **DSP algorithms:** port reviewed EQ/subharmonic code after resolving the
   earlier history-reset and limiter-transition findings. Do not copy the
   5.3 prototype into a 5.4 hook without updating its format/owner contract.
5. **VST3 adapter:** native compatible Linux ARM binaries only. Initially
   stereo float32 FX with generic parameter controls and validated reported
   latency. Windows DLLs and Linux x86 binaries are not made executable by
   this interface. The original PRIME 4 needs armhf; AZ04 needs arm64.
   Scanning/loading/state operations must stay off render. An isolated
   asynchronous worker needs its own fixed buffering/latency and aligned dry
   fallback; arbitrary in-process plug-ins can stall/crash Engine. Both modes
   need a separate review before they can be advertised as supported.

Useful upstream references:
[#196 Mod/audio API discussion](https://github.com/Cd1s/EngineX-OS/issues/196),
[#237 callback audit](https://github.com/Cd1s/EngineX-OS/issues/237),
[#235 hardware xrun acceptance](https://github.com/Cd1s/EngineX-OS/issues/235).

## Verification and release boundary

The dedicated workflow runs targeted tests only, on disposable CI runners:

- GCC functional/negative cases: route and owner isolation; unavailable
  capabilities; inactive bit parity; invalid gains/deadlines; overlapping,
  null and oversized buffers; zero-frame calls; stalled publication and
  worker-independent expiry; clock regression; sequence wrap; heartbeat
  continuity; block-cut parity; immediate impulses; stereo isolation;
  non-finite input; six sample rates and explicit disable.
- Concurrent competing publishers with correlated gain/timestamp checks and
  concurrent render-owner claims, also under ThreadSanitizer.
- Clang AddressSanitizer/UndefinedBehaviorSanitizer and a C++17 header/link
  consumer. A poison compilation bans blocking/allocation/dynamic-load APIs
  across the whole component.
- Native ARM64 component/concurrency/budget and ARMv7 hard-float compilation
  plus QEMU functional/concurrency checks. QEMU timing is not used as evidence.
- An eight-route component budget covers four channel and four output
  instances at several block sizes. It reports the maximum of each block's
  least time across three passes, to filter shared-runner preemption.
  It excludes vendor DSP and is not a worst-case scheduler measurement.

Before production wiring, still required: native JC11 armhf deadline margin,
full Engine callback regression/off parity, actual channel/output identity,
audio loopback latency/quality, loaded four-deck stress, xruns, source/format
changes, interrupted control, restart/upgrade/quarantine and real hardware
acceptance. No controller has been connected, flashed, reset or rebooted by
this work. Full release gates belong to the later integration/release stage.
