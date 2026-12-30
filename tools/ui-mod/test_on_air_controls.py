"""Deck broadcast controls without a firmware image or a network connection."""
import os
from pathlib import Path
import re
import shutil
import subprocess
import unittest

import build_packs as bp


class OnAirControls(unittest.TestCase):
    def test_placement(self):
        for quantize in ("    QuantizeButton {}\n", "    Buttons.QuantizeButton {\n        dividerVisible: true\n    }\n"):
            source = quantize + "    NextButton {}\n" + bp.SOUNDSWITCH_BUTTON
            result = bp.place_on_air(source)
            self.assertEqual(result, quantize + bp.ON_AIR_BUTTON + "    NextButton {}\n" + bp.SOUNDSWITCH_BUTTON)
        self.assertEqual(bp.place_on_air(bp.SOUNDSWITCH_BUTTON), bp.ON_AIR_BUTTON + bp.SOUNDSWITCH_BUTTON)

    @unittest.skipUnless(os.environ.get("ENGINEX_LAB"), "requires stock 5.4.0 QML")
    def test_stock_layout(self):
        qrc = Path(os.environ["ENGINEX_LAB"]) / "5.4.0/qrc"
        patches = bp.edits(False)
        def patched(rel):
            path = bp.ROOT + "Views/" + rel
            text = (qrc / path).read_text()
            for before, after in patches[path]:
                text = bp.patch(text, before, after, path)
            return text

        panel = patched("ControlCenter/Tabs/ControlCenterTab.qml")
        self.assertEqual(panel.count(bp.ON_AIR_TILE), 1)
        self.assertIn("id: scUber", panel)
        bar = patched("StatusBar/LegacyStatusBar.qml")
        result = bp.place_on_air(bar)
        self.assertEqual(result.count(bp.ON_AIR_BUTTON), 1)
        self.assertEqual(result.replace(bp.ON_AIR_BUTTON, ""), bar)
        if bp.ON_AIR_BUTTON + bp.SOUNDSWITCH_BUTTON in result:
            # Print component names only. Do not copy the vendor source into logs.
            for path in (qrc / bp.ROOT / "Views/StatusBar").rglob("*.qml"):
                names = re.findall(r"\b\w*[Qq]uantize\w*\b", path.read_text())
                if names:
                    print(path.name, sorted(set(names))[:12])
            self.fail("No direct Quantize slot found in LegacyStatusBar")
        self.assertIn("QuantizeButton", result.split(bp.ON_AIR_BUTTON)[0])

    def test_stream_switch_stays_and_quick_access_is_independent(self):
        rows = bp.SERVICES_ENTRIES
        live = bp.switch_entry("Live Stream", "scBroadcastOn", "broadcast",
            '\t\t\tobjectName: "ControlCenter_LiveStream"\n\t\t\tvisible: !root.scOff("dsp-guards")\n')
        shortcut = bp.switch_entry("Live Stream Quick Access", "scBroadcastQuickAccess", "broadcastQuickAccess",
            '\t\t\tobjectName: "EngineX_BroadcastQuickAccess"\n\t\t\tvisible: root.scHasMixer && !root.scOff("dsp-guards")\n')
        self.assertEqual(rows.count('objectName: "ControlCenter_LiveStream"'), 1)
        self.assertEqual(rows.count('text: "Live Stream"'), 1)
        self.assertEqual(rows.count('text: "Live Stream Quick Access"'), 1)
        self.assertIn(live + shortcut, rows)
        self.assertNotIn("EngineX_LocalStream", rows)

    def test_shared_controls(self):
        labels = bp.load_dict()["Live Stream Quick Access"]
        self.assertEqual(labels["zh-Hans"], "直播快速访问")
        self.assertEqual(labels["zh-Hant"], "直播快速存取")
        self.assertEqual(labels["es"], "Acceso rápido al directo")
        for lang in bp.LANGUAGES:
            if lang != "en":
                self.assertTrue(labels[lang].strip(), lang)
        self.assertIn('scCall("broadcastQuickAccess="', bp.SERVICES_ENTRIES)
        for qml in (bp.ON_AIR_BUTTON, bp.ON_AIR_TILE):
            for token in ("root.scOnAirColor", "root.scToggleOnAir()", "root.scShowOnAir"):
                self.assertIn(token, qml)

    @unittest.skipUnless(shutil.which("node"), "requires node")
    def test_colors_taps_and_room(self):
        code = bp.SERVICES_MAIN
        handlers = code[code.index("function scAirColor("):code.index("Timer { id: scAirRejected")]
        fit = re.search(r"scRoom: (\{.*?\n\t\t\t\})", bp.ON_AIR_TILE, re.S)[1]
        subprocess.run(["node"], check=True, text=True, input=handlers + """
const assert = require("node:assert/strict")
assert.equal(scAirColor(false, "live", false), "#989fa6")
assert.equal(scAirColor(true, "connecting", false), "#ffcf33")
assert.equal(scAirColor(true, "live", false), "#51e36c")
assert.equal(scAirColor(true, "error", false), "#ff5252")
assert.equal(scAirColor(true, "live", true), "#ff5252")
let scShowOnAir = true, scUiLoaded = true, scUiPending = 0, scBroadcastOn = false
let scPerfBlocksOptional = false, scBroadcastState = "off", rejected = 0
const calls = [], scCall = q => calls.push(q)
const scAirRejected = {restart(){rejected++}, stop(){}}
scToggleOnAir()
scUiPending = 1
scToggleOnAir()
scUiPending = 0
scBroadcastOn = true
scPerfBlocksOptional = true
scToggleOnAir()
scBroadcastOn = false
scToggleOnAir()
scPerfBlocksOptional = false
scBroadcastState = "unconfigured"
scToggleOnAir()
assert.equal(rejected, 2)
assert.deepEqual(calls, ["broadcast=1", "broadcast=0"])
const scAirTile = {visible:true, width:256}, scUber = {y:504}
const fits = parent => """ + fit + """
const parent = {parent:{width:1280}, y:64, spacing:24, children:[scAirTile]}
for (let n=0; n<15; ++n) {
    assert.equal(fits(parent), n < 12)
    parent.children.push({width:256, visible:true})
}
parent.children.length = 12
parent.children[1].width = 536
assert.equal(fits(parent), false)
parent.children[1].visible = false
assert.equal(fits(parent), true)
""")
