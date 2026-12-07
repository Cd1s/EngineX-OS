#!/usr/bin/env python3
"""Regression test for #424: Mixstream Beat FX Amount default and persistence across effect changes.

On Mixstream models (NH08/NH08S/NH10, Config.audio.fx.hasNHFx), there is no physical
Wet/Dry knob; Engine initializes each effect's Amount variantParameter to 0.0 and
replaces it with a fresh 0.0 instance whenever Beat FX Type changes.
"""

from __future__ import annotations

import importlib.util
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
BUILD_PACKS = REPO / "tools/ui-mod/build_packs.py"
sys.path.insert(0, str(REPO / "tools/az01-packer"))
import legacy_names as legacy

LAB = Path(legacy.LAB)
SPEC = importlib.util.spec_from_file_location("ui_mod_build_packs_424", BUILD_PACKS)
bp = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(bp)


class MixstreamFxAmountTest(unittest.TestCase):
    def test_fx_selector_and_main_patches_present(self):
        self.assertIn("scSyncMixFxAmount", bp.FX_SELECTOR)
        self.assertIn("Config.audio.fx.hasNHFx", bp.FX_SELECTOR)
        self.assertIn("!Config.audio.fx.hasDJFx", bp.FX_SELECTOR)

        main_edits = dict(bp.edits(False))[bp.ROOT + "EmbeddedMain.qml"]
        combined = "\n".join(new for _, new in main_edits)
        self.assertIn("readonly property bool scMixFxAmountEnabled:", combined)
        self.assertIn("property real scMixFxAmount: 0.5", combined)
        self.assertIn("function scSyncMixFxAmount()", combined)
        self.assertIn("if (!scMixFxAmountEnabled) return", combined)
        self.assertIn("onVariantParametersChanged()", combined)
        self.assertIn("onValueChanged()", combined)
        self.assertIn("scMixFxAmountUpdating", combined)

    def test_540_pack_contains_mixstream_fx_amount_sync(self):
        qrc = LAB / "5.4.0/qrc"
        if not qrc.is_dir():
            self.skipTest(f"{qrc} not found (run on a host with 5.4.0 qrc)")
        with tempfile.TemporaryDirectory(prefix="mixstream-fx-amount-") as tmp:
            out = Path(tmp) / "packs"
            r = subprocess.run(
                [sys.executable, str(BUILD_PACKS), "--qrc", str(qrc), "--out", str(out)],
                capture_output=True,
                text=True,
            )
            self.assertEqual(r.returncode, 0, r.stderr)
            main = (out / "en" / bp.ROOT / "EmbeddedMain.qml").read_text(encoding="utf-8")
            self.assertIn("property real scMixFxAmount: 0.5", main)
            self.assertIn("function scSyncMixFxAmount()", main)
            djfx = (out / "en" / bp.ROOT / "Views/MainView/Fx/DJFx.qml").read_text(encoding="utf-8")
            self.assertIn("scSyncMixFxAmount", djfx)


if __name__ == "__main__":
    unittest.main()
