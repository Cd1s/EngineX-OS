# Issues #511 and #493 status

## #511 — PRIME 4 Output EQ and Stems FX

The 5.4.0 PRIME 4 image contains the stock Output EQ controller, DSP interface and both stock entry points. JC11 hides them through its compiled capability value. EngineX now enables that existing capability in the QML startup path for `Config.device.name === "JC11"`; `hook-disable.conf` can disable it with `output-eq` and the two stock rows follow that switch.

The Stems FX request remains separate. The image contains the Stems FX classes and Echo Out effect IDs, but the pad entry is gated by `Planck.stemsFxFeature && Config.device.hasStemsOverrideButtons`. PRIME 4 has no dedicated Stems override buttons, and this tree has no verified pad-to-Stems-FX mapping. It is therefore not enabled by this change.

## #493 — SC LIVE 2 / SC LIVE 4 microphone Reverb

Engine 5.4.0 contains `MicFxControl`, `MicFxViewInterface`, Reverb and Echo classes. The JP20/JP21 builds do not construct the `MicFx` controller or processor: `PlanckGUI.views.micFx`, the `/Engine/Mixer/Mic*/Fx/*` nodes and the microphone capability properties are absent in the native sandbox. Injecting the stock assignment does not create them. A custom real-time reverb is not added here because it would need a proven mic-only insertion point and real deck latency/output validation.
