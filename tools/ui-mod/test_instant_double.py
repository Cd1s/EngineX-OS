#!/usr/bin/env python3
"""Instant Double in the 4-deck layout offers and takes real decks only, as on two stock players.

Fails on b02aac10: there the press reaches Engine, which counts the silent copies (files
stream-sync copied to shadow-v3) and, with a copy as the only deck it can double, loads the copy
paused onto the deck (r2 deck test, reproduced in tools/shadow-twin/check_instant_double.py).
The stock snippets are the 5.3.0 qrc's own lines the pack patches.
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
SPEC = importlib.util.spec_from_file_location("ui_mod_build_packs", ROOT / "tools/ui-mod/build_packs.py")
bp = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(bp)

PICKER = "Skins/Embedded/Views/RemoteDeckPicker/"
CSM = "ControlSurfaceModules/ControlSurfaceModules/"
COPY_PATH = "net://b/c54d975471d04323/enginex/shadow-v3/peer-ce86e311329a1d37/track-a.wav"
REAL_PATH = "net://b/c54d975471d04323/music/track-a.wav"

STOCK = {
    CSM + "GlobalAssignmentConfig.qml": """    readonly property bool compactBrowserVisible: waveformIsForeground && waveformsAreVertical

    readonly property bool canLoadOrInstantDouble: trackSelectedInBrowseView || waveformIsForeground
    readonly property bool canLoad: trackSelectedInBrowseView || compactBrowserVisible
""",
    CSM + "Sync.qml": """                switch (module.syncHoldAction) {
                    case Action.InstantDouble:
                        return deckAction.instantDouble
                    case Action.KeySync:
""",
    CSM + "Load.qml": """            doubleAction: deckAction.instantDouble

            property string privateDeckIndex: deckConfig.activeDeckIndex
""",
    CSM + "private/ActionWithGridCueEdit.qml": """import InputAssignment 0.1

    property var hasCueEdit: true

    singleEnabled: true
    holdEnabled: true

    singleTarget: PropertyTarget {
""",
    PICKER + "LocalData.qml": """    property bool isStreamingValid: trackName.startsWith("streaming://")
    property bool isValid: isAnalyzed &&
        deckIndex !== targetDeck &&
        (isOnOwnDrive || trackDevice === sourceDevice || isStreamingValid)
}
""",
    PICKER + "RemoteData.qml": """    property string trackName: trackNameRetriever.result ? trackNameRetriever.result : ""

    property bool isValid: {
        let streamingOK = false
        if (trackName.startsWith("streaming://")) {
            streamingOK = true
        }
        isAnalyzed && (trackDevice === localSourceDevice || streamingOK)
    }
}
""",
    PICKER + "RemoteDeckPicker.qml": """                    listView.forceActiveFocus()
                    visualPositioningDelayer.restart()
                }
            }
        }

        Timer {
            id: globalIndexUpdateDelayer
            interval: 100
            repeat: false
            onTriggered: updateGlobalIndexes()
        }

            header: RemoteDeckPickerPlayer {
                width: listView.width
                itemDataComponent: LocalData {
                    targetDeck: selectionDialog.targetDeck
                }
            }
            delegate: RemoteDeckPickerPlayer {
                width: listView.width
                itemDataComponent: RemoteData {
                    remoteUuid: uuid ? uuid : ""
                }
            }
""",
}


_EDITS = {}


def patched(rel: str) -> str:
    if not _EDITS:
        bp.ROOT = "Skins/Embedded/"
        _EDITS.update(bp.edits(False))
    text = STOCK[rel]
    for old, new in _EDITS.get(rel, []):
        if old in text:  # other edits of the file anchor on lines these snippets leave out
            text = bp.patch(text, old, new, rel)
    return text


def node(script: str):
    r = subprocess.run(["node", "-e", script], capture_output=True, text=True, timeout=30)
    if r.returncode:
        raise AssertionError(r.stderr)
    return json.loads(r.stdout)


@unittest.skipUnless(shutil.which("node"), "node runs the patched QML JavaScript")
class InstantDoubleTest(unittest.TestCase):
    def action(self, is_player: bool, board: str, deck: str = "2"):
        helper = re.search(r"\n    function scInstantDoubleAction\(deck, stock\) \{\n.*?\n    \}\n",
                           patched(CSM + "GlobalAssignmentConfig.qml"), re.S)
        self.assertIsNotNone(helper, "GlobalAssignmentConfig.scInstantDoubleAction")
        return node(f"""
            const writes = []
            const Planck = {{getProperty: p => ({{translator: new Proxy({{}}, {{set(t, k, v) {{ writes.push([p, k, v]); return true }}}})}})}}
            const Config = {{device: {{isPlayer: {json.dumps(is_player)}, name: {json.dumps(board)}}}}}
            const scGlobalConfig = {{scInstantDoubleAt: {{}}}}
            {helper.group(0)}
            const stock = () => writes.push(["stock instantDouble"])
            const action = scInstantDoubleAction({{activeDeckIndex: {json.dumps(deck)}}}, stock)
            action()
            action() // within a second: ignored, as stock
            console.log(JSON.stringify({{stock: action === stock, writes: writes}}))
        """)

    def test_four_deck_press_opens_the_stock_picker_instead_of_letting_engine_pick(self):
        dp = "/Client/Librarian/DevicesController/RemoteDeckPicker"
        for board in ("JP07", "JP08", "JP13", "JP14"):
            self.assertEqual(self.action(False, board, "4"), {"stock": False, "writes": [
                [dp + "TargetDeck", "unnormalized", 4],
                [dp + "Context", "unnormalized", 1],
                [dp + "SelectionIndex", "unnormalized", 0],
                ["/GUI/ShowRemoteDeckPicker", "state", True],
            ]}, board)

    def test_stock_layouts_keep_stocks_own_action(self):
        for is_player, board in ((True, "JP07"), (False, "JC11")):  # a 2-deck player, a console
            out = self.action(is_player, board)
            self.assertTrue(out["stock"], board)
            self.assertEqual(out["writes"], [["stock instantDouble"]] * 2, board)  # stock's own 1 s guard is in it

    def test_sync_hold_load_double_and_browse_double_press_take_the_action(self):
        sync, load = patched(CSM + "Sync.qml"), patched(CSM + "Load.qml")
        expr = re.search(r"case Action.InstantDouble:\n\s*return (.*)\n", sync).group(1)
        self.assertEqual(re.search(r"doubleAction: (.*)\n", load).group(1), expr)
        grid = re.search(r"Component.onCompleted: (.*?)\n    singleTarget", patched(CSM + "private/ActionWithGridCueEdit.qml"), re.S)
        self.assertIsNotNone(grid, "ActionWithGridCueEdit wraps the double press it is handed")
        out = node(f"""
            const deckConfig = {{activeDeckIndex: "2"}}, instantDouble = () => {{}}, deckAction = {{instantDouble: instantDouble}}
            let globalConfig = {{scInstantDoubleAction: (d, s) => "picker for deck " + d.activeDeckIndex + (s === instantDouble ? " over stock" : "")}}
            const r = [{expr}]
            let doubleAction = instantDouble
            {grid.group(1)}
            r.push(doubleAction)
            doubleAction = undefined // Wheel, Slip and Vinyl hand it no double press
            {grid.group(1)}
            r.push(doubleAction === undefined)
            globalConfig = {{}} // a pack without the helper: stock
            r.push({expr} === instantDouble)
            console.log(JSON.stringify(r))
        """)
        self.assertEqual(out, ["picker for deck 2 over stock", "picker for deck 2 over stock", True, True])

    def test_no_copy_is_a_row_in_the_instant_double_list(self):
        local = re.search(r"property bool isValid: (.*?)\n}", patched(PICKER + "LocalData.qml"), re.S).group(1)
        remote = re.search(r"property bool isValid: \{\n(.*?)\n    \}\n", patched(PICKER + "RemoteData.qml"), re.S).group(1).split("\n")
        remote[-1] = "return " + remote[-1].strip()
        out = node(f"""
            const local = (scNoCopies, trackNetworkPath) => {{ const isAnalyzed = true, deckIndex = 1, targetDeck = 2,
                isOnOwnDrive = true, trackDevice = "", sourceDevice = "", isStreamingValid = false; return {local} }}
            const remote = (scNoCopies, trackNetworkPath) => {{ const isAnalyzed = true, trackName = "", trackDevice = "d",
                localSourceDevice = "d"; {chr(10).join(remote)} }}
            const r = []
            for (const f of [local, remote]) for (const no of [true, false]) for (const p of [{json.dumps(COPY_PATH)}, {json.dumps(REAL_PATH)}]) r.push(f(no, p))
            console.log(JSON.stringify(r))
        """)
        # Instant Double: the copy is no row, a real deck is; other contexts (Key Sync) keep stock rows.
        self.assertEqual(out, [False, True, True, True] * 2)
        rdp = patched(PICKER + "RemoteDeckPicker.qml")
        self.assertEqual(rdp.count("scNoCopies: selectionDialog.context === RemoteDeckPickerContext.InstantDouble\n"), 2)

    def test_one_real_row_is_taken_at_once_as_engine_does_with_one_deck(self):
        rdp = patched(PICKER + "RemoteDeckPicker.qml")
        self.assertIn("visualPositioningDelayer.restart()\n                    scOnlyRow.restart()\n", rdp)
        body = re.search(r"id: scOnlyRow\n.*?onTriggered: \{\n(.*?)\n            \}\n        \}", rdp, re.S).group(1)
        out = node(f"""
            const RemoteDeckPickerContext = {{InstantDouble: 1, KeySync: 2}}
            function run(shown, context, valid) {{
                const taken = [], selectionDialog = {{shown: shown, context: context}}
                const players = valid.map((decks, p) => ({{deckCount: decks.length, getDeck: i => ({{itemData: {{isValid: decks[i]}},
                    triggerSelection: () => taken.push(p + ":" + (i + 1))}})}}))
                const getPlayers = () => players
                ;(function () {{ {body} }})()
                return taken
            }}
            console.log(JSON.stringify([
                run(true, 1, [[false, false, false, false], [true, false, false, false]]),
                run(true, 1, [[true, false, false, false], [true, false, false, false]]),
                run(true, 1, [[false, false, false, false]]),
                run(true, 2, [[true, false, false, false]]),
                run(false, 1, [[true, false, false, false]]),
            ]))
        """)
        self.assertEqual(out, [["1:1"], [], [], [], []])


if __name__ == "__main__":
    unittest.main()
