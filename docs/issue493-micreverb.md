# Issue #493: SC LIVE microphone Reverb and Echo

Status: **stock-only port for JP20 and JP21; Engine ENMX0 licensing remains authoritative; audio acceptance remains open**.

Engine 5.4.0 already contains the stock `MicFxControl`, `MicFxViewInterface`, Reverb, Echo and Gated Reverb implementation. The construction path has two independent gates:

- `Config.audio.fx.hasMicFx` at byte `+0x12d` in the 5.4.0-sclive4 config object;
- the board controller assignment's stock `MicFx {}` object.

JP24 and RMZ2 ship both pieces. JP20 and JP21 had neither the enabled config byte nor the assignment object. This change enables the config byte only for product codes JP20 and JP21 and adds the unchanged stock `MicFx {}` object to their temporary controller-assignment bind. Engine still decides whether `SoftwareMicFx` is enabled from its ENMX0 license state; this change does not bypass or alter that check. Other boards and Engine profiles keep their vendor assignment and config bytes.

The assignment rewrite runs before Engine loads the controller QML, is board-gated to `JP20|JP21`, uses no custom DSP, and is removed with the existing assignment cleanup on safe fallback. The hook change is a bounded getConfig byte write outside the audio callback.

The remaining acceptance item is the real microphone capture path. The JP21 sandbox previously could not start an audio input; the lane supplies the existing ALSA-null fixture to the real-engine harness, but the first replay still stopped before the UI probe reached `REALREADY`. No claim is made here about measured dry/wet latency, reverb tail level, or physical-deck behavior until that harness path reaches the constructed `MicFxViewInterface` and captures the microphone bus.
