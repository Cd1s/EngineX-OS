#!/usr/bin/env python3
"""Regression tests for smooth shadow deck PhaseMeter animation.

Fails on 48c8c6cd (where PhaseMeter.qml binds phase directly to scShadowHeadOf(deckIndex).phase
without QML animation, so the shadow needle steps at ~1.7 Hz / ~580 ms heartbeat intervals)
and passes when shadow decks animate phase smoothly via native Qt Quick animations while
local decks keep stock direct controller.phaseOffset binding.
"""

from __future__ import annotations

import importlib.util
import json
import re
import shutil
import subprocess
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BUILD_PACKS = ROOT / "tools/ui-mod/build_packs.py"

SPEC = importlib.util.spec_from_file_location("ui_mod_build_packs", BUILD_PACKS)
bp = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(bp)

STOCK_PHASE_METER_QML = """import QtQuick 2.0
import QtQml 2.15

import EngineOS.UI.Style 1.0
import Planck 1.0

Item {
    id: phaseMeter
    objectName: "PhaseMeter"
    property int deckIndex
    property int numberOfMarkers: 4

    readonly property PhaseMeterViewControllerInterface controller: PlanckGUI.views.getPhaseMeter(deckIndex - 1)

    property double phase: 0
    Binding {
        target: phaseMeter
        when: visible
        property: "phase"
        value: controller.phaseOffset
        restoreMode: Binding.RestoreNone
    }

    readonly property bool isAligned: controller.isAligned
    readonly property bool isActive: controller.active

    readonly property double negativePhase: phase > 0 ? Math.abs(phase) : 0
    readonly property double positivePhase: phase < 0 ? Math.abs(phase) : 0
}
"""


def patched_phase_meter_qml() -> str:
    bp.ROOT = "Skins/Embedded/"
    text = STOCK_PHASE_METER_QML
    for old, new in bp.edits(False)["Skins/Embedded/Views/MainView/PhaseMeter.qml"]:
        count = text.count(old)
        assert count == 1, f"expected 1 match for {old!r}, got {count}"
        text = text.replace(old, new, 1)
    return text


def extract_qml_function(qml: str, name: str) -> str:
    m = re.search(rf"function\s+{re.escape(name)}\s*\([^)]*\)\s*\{{", qml)
    assert m, f"missing function {name} in patched PhaseMeter.qml"
    start = m.start()
    depth = 0
    for i in range(m.end() - 1, len(qml)):
        ch = qml[i]
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                return qml[start : i + 1]
    raise AssertionError(f"unterminated function {name}")


class ShadowPhaseMeterSmoothTest(unittest.TestCase):
    def test_patch_applies_cleanly_with_stock_local_binding_and_shadow_qml_animation(self):
        qml = patched_phase_meter_qml()
        # Local decks keep direct stock binding without animation or per-frame JS.
        self.assertIn("when: visible && !scShadowPhase", qml)
        self.assertIn('property: "phase"', qml)
        self.assertIn("value: controller ? controller.phaseOffset : 0", qml)
        # Shadow decks drive a separate target property and animate phase natively in Qt Quick.
        self.assertIn("when: visible && scShadowPhase", qml)
        self.assertIn('property: "scPhaseTarget"', qml)
        self.assertIn("NumberAnimation {", qml)
        self.assertIn("SequentialAnimation {", qml)
        self.assertIn("PropertyAction {", qml)
        self.assertIn("easing.type: Easing.Linear", qml)
        # No per-frame JS timer or FrameAnimation added.
        self.assertNotIn("Timer {", qml)
        self.assertNotIn("FrameAnimation", qml)
        self.assertNotIn("beforeSynchronizing", qml)
        # Clean snap hooks on view/mode/deck transitions.
        for hook in (
            "onScPhaseTargetChanged: scSyncPhase(false)",
            "onScShadowPhaseChanged: scSyncPhase(true)",
            "onIsActiveChanged: scSyncPhase(true)",
            "onIsAlignedChanged: if (isAligned) scSyncPhase(true)",
            "onVisibleChanged: scSyncPhase(true)",
            "onDeckIndexChanged: scSyncPhase(true)",
            "Component.onCompleted: scSyncPhase(true)",
        ):
            self.assertIn(hook, qml)

    @unittest.skipUnless(shutil.which("node"), "node required for behavioral QML JS test")
    def test_shadow_phase_animation_drift_wrap_sync_nudge_and_local_isolation(self):
        qml = patched_phase_meter_qml()
        fn_val = extract_qml_function(qml, "scShadowPhaseVal")
        fn_sync = extract_qml_function(qml, "scSyncPhase")

        harness = r"""
const assert = require("assert");
let now = 10000;
Date.now = () => now;

let visible = true;
let isActive = true;
let isAligned = false;
let deckIndex = 2;
let phase = 0;
let scPhaseTarget = 0;
let scPhaseAt = 0;
let scPhasePrimed = false;
let heads = { 2: { phase: -0.10 } };
const root = { scShadowHeadOf: d => heads[d] || {} };
Object.defineProperty(globalThis, "scShadowPhase", {
    get() { return typeof root.scShadowHeadOf(deckIndex).phase === "number"; },
});

const scPhaseAnim = {
    running: false, from: 0, to: 0, duration: 0, starts: 0, stops: 0,
    start() { this.running = true; this.starts++; },
    stop() { if (this.running) this.stops++; this.running = false; },
};
const scWrap1 = { from: 0, to: 0, duration: 0 };
const scWrapJump = { value: 0 };
const scWrap2 = { from: 0, to: 0, duration: 0 };
const scPhaseWrapAnim = {
    running: false, starts: 0, stops: 0,
    start() { this.running = true; this.starts++; },
    stop() { if (this.running) this.stops++; this.running = false; },
};

__FN_VAL__
__FN_SYNC__

// 1. Initial mount snaps directly to the shadow head's current phase.
scSyncPhase(true);
assert.strictEqual(phase, -0.10, "initial mount snaps to current shadow phase");
assert.strictEqual(scPhasePrimed, true);
assert.strictEqual(scPhaseAnim.running, false);

// 2. First update after mount/idle uses crisp 140 ms duration (responsive to sudden nudge).
now += 560;
heads[2] = { phase: -0.14 };
scPhaseTarget = -0.14;
scSyncPhase(false);
assert.strictEqual(scPhaseAnim.running, true);
assert.strictEqual(scPhaseAnim.from, -0.10);
assert.strictEqual(scPhaseAnim.to, -0.14);
assert.strictEqual(scPhaseAnim.duration, 140);

// 3. Steady 560 ms heartbeat drift animates smoothly over dt+80 = 640 ms (covers 80 ms sender tick jitter).
phase = -0.14;
now += 560;
heads[2] = { phase: -0.18 };
scPhaseTarget = -0.18;
scSyncPhase(false);
assert.strictEqual(scPhaseAnim.running, true);
assert.strictEqual(scPhaseWrapAnim.running, false);
assert.strictEqual(scPhaseAnim.from, -0.14);
assert.strictEqual(scPhaseAnim.to, -0.18);
assert.strictEqual(scPhaseAnim.duration, 640);

// 4. Positive-to-negative wrap (+0.46 -> -0.48, true delta +0.06) wraps at +0.5 -> -0.5, never crossing 0.
phase = 0.46;
now += 560;
heads[2] = { phase: -0.48 };
scPhaseTarget = -0.48;
scSyncPhase(false);
assert.strictEqual(scPhaseAnim.running, false);
assert.strictEqual(scPhaseWrapAnim.running, true);
assert.strictEqual(scWrap1.from, 0.46);
assert.strictEqual(scWrap1.to, 0.5);
assert.strictEqual(scWrapJump.value, -0.5);
assert.strictEqual(scWrap2.from, -0.5);
assert.strictEqual(scWrap2.to, -0.48);
assert.strictEqual(scWrap1.duration + scWrap2.duration, 640);
assert(scWrap1.duration > scWrap2.duration, "leg1 (0.04) takes 2/3 of duration, leg2 (0.02) takes 1/3");

// 5. Negative-to-positive wrap (-0.46 -> +0.48, true delta -0.06) wraps at -0.5 -> +0.5.
phase = -0.46;
now += 500;
heads[2] = { phase: 0.48 };
scPhaseTarget = 0.48;
scSyncPhase(false);
assert.strictEqual(scPhaseWrapAnim.running, true);
assert.strictEqual(scWrap1.from, -0.46);
assert.strictEqual(scWrap1.to, -0.5);
assert.strictEqual(scWrapJump.value, 0.5);
assert.strictEqual(scWrap2.from, 0.5);
assert.strictEqual(scWrap2.to, 0.48);
assert.strictEqual(scWrap1.duration + scWrap2.duration, 580);

// 6. Fast nudge updates (~100 ms) shorten duration to 120 ms and continue from current interpolated phase.
phase = 0.49; // mid-animation position
now += 100;
heads[2] = { phase: 0.42 };
scPhaseTarget = 0.42;
scSyncPhase(false);
assert.strictEqual(scPhaseAnim.running, true);
assert.strictEqual(scPhaseWrapAnim.running, false);
assert.strictEqual(scPhaseAnim.from, 0.49, "starts from live interpolated phase without teleporting");
assert.strictEqual(scPhaseAnim.to, 0.42);
assert.strictEqual(scPhaseAnim.duration, 120);

// 7. Turning aligned stops animation and snaps straight to 0 (no lingering grey fill on green bar).
phase = 0.04;
isAligned = true;
heads[2] = { phase: 0 };
scPhaseTarget = 0;
scSyncPhase(true);
assert.strictEqual(scPhaseAnim.running, false);
assert.strictEqual(scPhaseWrapAnim.running, false);
assert.strictEqual(phase, 0);

// 8. Nudge leaving alignment after 4 s uses snappy 140 ms animation from 0 on the correct side.
now += 4000;
isAligned = false;
heads[2] = { phase: -0.06 };
scPhaseTarget = -0.06;
scSyncPhase(false);
assert.strictEqual(scPhaseAnim.running, true);
assert.strictEqual(scPhaseAnim.from, 0);
assert.strictEqual(scPhaseAnim.to, -0.06);
assert.strictEqual(scPhaseAnim.duration, 140);

// 9. Switching deckIndex (e.g. Layer A/B in Paired Player) snaps cleanly without animating across decks.
heads[4] = { phase: 0.32 };
deckIndex = 4;
scSyncPhase(true);
assert.strictEqual(scPhaseAnim.running, false);
assert.strictEqual(phase, 0.32);

// 10. Switching back to a local deck stops animations without clobbering local controller phase.
phase = 0.27;
heads[4] = {};
scSyncPhase(true);
assert.strictEqual(scPhaseAnim.running, false);
assert.strictEqual(scPhaseWrapAnim.running, false);
assert.strictEqual(phase, 0.27, "local deck phase left untouched for stock controller binding");
assert.strictEqual(scPhasePrimed, false);

console.log(JSON.stringify({ ok: true }));
"""
        script = harness.replace("__FN_VAL__", fn_val).replace("__FN_SYNC__", fn_sync)
        res = subprocess.run(["node", "-e", script], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, f"node failed:\n{res.stderr}\n{res.stdout}")
        self.assertTrue(json.loads(res.stdout)["ok"])


if __name__ == "__main__":
    unittest.main()
