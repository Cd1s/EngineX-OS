#!/usr/bin/env python3
"""Instant Double in the 4-deck layout offers and takes real decks only, as on two stock players.

Fails on b02aac10: there the press reaches Engine, which counts the silent copies (files
stream-sync copied to shadow-v3) and, with a copy as the only deck it can double, loads the copy
paused onto the deck (r2 deck test, reproduced in tools/shadow-twin/check_instant_double.py).
Also fails on dd43231d (round 1), which opened the picker itself instead of pressing Engine's
Instant Double, so a double from the other unit never ran (round 2 deck test).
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
    PICKER + "RemoteDeckPickerDeck.qml": """    function triggerSelection() {
        var jsonMessage =
            '{ "uuid": "' + entry.itemData.remoteUuid + '", "deckIndex": ' + entry.itemData.deckIndex + " }"
        pDeckInformation.translator.string = jsonMessage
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


def picker_function(name: str) -> str:
    m = re.search(r"\n    function " + name + r"\(.*?\) \{\n.*?\n    \}\n", getattr(bp, "ID_PICKER", ""), re.S)
    assert m, f"RemoteDeckPicker.{name}"
    return m.group(0)


@unittest.skipUnless(shutil.which("node"), "node runs the patched QML JavaScript")
class InstantDoubleTest(unittest.TestCase):
    def action(self, is_player: bool, board: str, deck: str = "2", gui: bool = True):
        helper = re.search(r"\n    function scInstantDoubleAction\(deck, stock, how\) \{\n.*?\n    \}\n",
                           patched(CSM + "GlobalAssignmentConfig.qml"), re.S)
        self.assertIsNotNone(helper, "GlobalAssignmentConfig.scInstantDoubleAction")
        return node(f"""
            const writes = []
            const Planck = {{getProperty: p => {json.dumps(gui)} || !p.startsWith("/GUI/Scripted/") ? {{translator: new Proxy({{}},
                {{set(t, k, v) {{ writes.push([p, k, v]); return true }}}})}} : null}}
            const Config = {{device: {{isPlayer: {json.dumps(is_player)}, name: {json.dumps(board)}}}}}
            const scGlobalConfig = {{scInstantDoubleAt: {{}}}}
            {helper.group(0)}
            const stock = () => writes.push(["stock instantDouble"])
            const action = scInstantDoubleAction({{activeDeckIndex: {json.dumps(deck)}}}, stock, 3)
            action()
            action() // within a second: ignored, as stock
            console.log(JSON.stringify({{stock: action === stock, writes: writes}}))
        """)

    def test_four_deck_press_goes_to_the_gui_not_to_engine(self):
        for board in ("JP07", "JP08", "JP13", "JP14"):
            self.assertEqual(self.action(False, board, "4"), {"stock": False, "writes": [
                ["/GUI/Scripted/EngineXInstantDoubleHow", "value", 0.75],
                ["/GUI/Scripted/EngineXInstantDouble4", "state", False],
                ["/GUI/Scripted/EngineXInstantDouble4", "state", True],
            ]}, board)

    def test_four_deck_without_the_gui_side_presses_as_stock(self):
        self.assertEqual(self.action(False, "JP07", gui=False)["writes"], [["stock instantDouble"]] * 2)

    def test_stock_layouts_keep_stocks_own_action(self):
        for is_player, board in ((True, "JP07"), (False, "JC11")):  # a 2-deck player, a console
            out = self.action(is_player, board)
            self.assertTrue(out["stock"], board)
            self.assertEqual(out["writes"], [["stock instantDouble"]] * 2, board)  # stock's own 1 s guard is in it

    def test_sync_hold_load_double_and_browse_double_press_take_the_action(self):
        sync, load = patched(CSM + "Sync.qml"), patched(CSM + "Load.qml")
        hold = re.search(r"case Action.InstantDouble:\n\s*return (.*)\n", sync).group(1)
        double = re.search(r"doubleAction: (.*)\n", load).group(1)
        grid = re.search(r"Component.onCompleted: (.*?)\n    singleTarget", patched(CSM + "private/ActionWithGridCueEdit.qml"), re.S)
        self.assertIsNotNone(grid, "ActionWithGridCueEdit wraps the double press it is handed")
        out = node(f"""
            const deckConfig = {{activeDeckIndex: "2"}}, instantDouble = () => {{}}, deckAction = {{instantDouble: instantDouble}}
            let globalConfig = {{scInstantDoubleAction: (d, s, how) => "deck " + d.activeDeckIndex + " how " + how + (s === instantDouble ? " over stock" : "")}}
            const r = [{hold}, {double}]
            let doubleAction = instantDouble
            {grid.group(1)}
            r.push(doubleAction)
            doubleAction = undefined // Wheel, Slip and Vinyl hand it no double press
            {grid.group(1)}
            r.push(doubleAction === undefined)
            globalConfig = {{}} // a pack without the helper: stock
            r.push({hold} === instantDouble, {double} === instantDouble)
            console.log(JSON.stringify(r))
        """)
        self.assertEqual(out, ["deck 2 how 1 over stock", "deck 2 how 2 over stock", "deck 2 how 3 over stock", True, True, True])

    def test_the_gui_presses_engine_unless_its_only_deck_is_a_copy(self):
        fn = picker_function("scInstantDouble")
        out = node(f"""
            const RemoteDeckPickerContext = {{InstantDouble: 1}}
            function run(decks, selection) {{
                const writes = [], logs = []
                const rec = p => ({{translator: new Proxy({{}}, {{set(t, k, v) {{ writes.push([p, k, v]); return true }}}})}})
                const Planck = {{getProperty: p => p.endsWith("How") ? {{translator: {{value: 0.75}}}} : rec(p)}}
                const pScIdHow = Planck.getProperty("/GUI/Scripted/EngineXInstantDoubleHow"), pShow = rec("show")
                const scSelection = selection, scIdDecks = n => decks, scIdLog = (step, o) => logs.push(Object.assign({{step: step}}, o))
                let scIdResultDeck = 0
                const scIdResult = {{restart() {{ writes.push(["result in 1 s", scIdResultDeck]) }}}}
                {fn}
                scInstantDouble(2)
                return {{writes: writes, to: logs[0].to, how: logs[0].how, candidates: logs[0].candidates}}
            }}
            const copy = {{copy: true, counted: true}}, real = {{copy: false, counted: true}}, other = {{copy: false, counted: false}}
            console.log(JSON.stringify([run([copy, other], {{}}), run([real], {{}}), run([copy, real], {{}}), run([], {{}}), run([copy], null)]))
        """)
        dp = "/Client/Librarian/DevicesController/RemoteDeckPicker"
        engine = [["/Engine/Deck2/InstantDouble/Sync", "state", True], ["/Engine/Deck2/InstantDouble/Sync", "state", False],
                  ["result in 1 s", 2]]
        self.assertEqual(out[0], {"writes": [[dp + "TargetDeck", "unnormalized", 2], [dp + "Context", "unnormalized", 1],
                                             [dp + "SelectionIndex", "unnormalized", 0], ["show", "state", True],
                                             ["result in 1 s", 2]],
                                  "to": "list-without-the-copy", "how": "browse", "candidates": 1})
        self.assertEqual(out[1], {"writes": engine, "to": "engine", "how": "browse", "candidates": 1})  # Engine doubles at once
        self.assertEqual(out[2], {"writes": engine, "to": "engine", "how": "browse", "candidates": 2})  # Engine lists, the copy hidden
        self.assertEqual(out[3], {"writes": engine, "to": "engine", "how": "browse", "candidates": 0})  # Engine's empty list
        self.assertEqual(out[4]["writes"], engine)  # no list items yet: stock

    def test_engine_counts_decks_by_its_own_rule(self):
        fn = picker_function("scIdDecks")
        out = node(f"""
            const L = (deck, o) => Object.assign({{targetDeck: 0, playerNumber: "2", deckIndex: deck, songTitle: "t", isAnalyzed: true,
                isOnOwnDrive: true, trackDevice: "own", sourceDevice: "usb", isStreamingValid: false, isPlaying: false,
                trackNetworkPath: "net://b/v/music/t.mp3", isValid: true}}, o)
            const R = (deck, o) => Object.assign({{playerNumber: "1", deckIndex: deck, songTitle: "t", isAnalyzed: true,
                trackDevice: "net://a/usb", localSourceDevice: "net://a/usb", trackName: "/media/usb/t.mp3", isPlaying: true,
                trackNetworkPath: "net://a/usb/t.mp3", isValid: true}}, o)
            const player = (n, ds) => ({{deckCount: n, getDeck: i => ds[i] ? {{itemData: ds[i]}} : null}})
            const scSelection = {{getPlayers: () => [
                player(4, [L(1, {{trackNetworkPath: "{COPY_PATH}", isValid: false}}), L(2, {{}}), L(3, {{songTitle: "", isAnalyzed: false}}), L(4, {{}})]),
                player(4, [R(1, {{}}), R(2, {{trackDevice: "net://a/sd"}}), R(3, {{trackNetworkPath: "net://a/v/enginex/shadow-v3/peer-1/t.mp3"}}), null])]}}
            {fn}
            console.log(JSON.stringify(scIdDecks(2).map(x => [x.player + x.layer, x.counted, x.copy, x.shown])))
        """)
        self.assertEqual(out, [["2A", True, True, False], ["2B", False, False, True], ["2D", True, False, True],
                               ["1A", True, False, True], ["1B", False, False, True], ["1C", True, True, True]])

    def test_logs_only_with_debug_telemetry(self):
        fn = picker_function("scIdLog")
        out = node(f"""
            const lines = [], posted = []
            console.warn = l => lines.push(l)
            const root = {{scShadowDebug: false, scShadowDbg: o => posted.push(o)}}
            {fn}
            const deck = {{player: "1", layer: "A", local: false, copy: false, counted: true, shown: true, playing: true, title: "Leave The Body"}}
            const long = Object.assign({{}}, deck, {{local: true, copy: true, shown: false, playing: false, title: "x".repeat(200)}})
            scIdLog("press", {{deck: 2, how: "sync-hold"}}, [deck])
            root.scShadowDebug = true
            scIdLog("press", {{deck: 2, how: "sync-hold", file: "A B.mp3", sync: ""}}, [deck, long])
            console.log(JSON.stringify([lines, posted]))
        """)
        lines, posted = out
        self.assertEqual(lines, [
            'EngineX instant-double press deck=2 how=sync-hold file="A B.mp3" sync=""',
            'EngineX instant-double press-deck link 1A real counted shown playing "Leave The Body"',
            'EngineX instant-double press-deck here 1A copy counted hidden paused "' + "x" * 28 + '"'])
        self.assertTrue(all(len(l) <= 110 for l in lines))  # Engine breaks longer messages across lines
        self.assertEqual(len(posted), 1)
        self.assertEqual((posted[0]["act"], posted[0]["step"], len(posted[0]["decks"]), posted[0]["deck"]), ("instant-double", "press", 2, 2))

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

    def test_every_pick_is_logged_before_engine_gets_it(self):
        deck = patched(PICKER + "RemoteDeckPickerDeck.qml")
        self.assertLess(deck.index("selectionDialog.scIdPicked(entry.itemData)"), deck.index("pDeckInformation.translator.string = jsonMessage"))
        fn = picker_function("scIdPicked")
        out = node(f"""
            const logs = [], targetDeck = 4, context = 1
            const scIdLog = (step, o) => logs.push([step, o.deck, o.from])
            let scIdResultDeck = 0
            const scIdResult = {{restart() {{ logs.push(["result in 1 s", scIdResultDeck]) }}}}
            {fn}
            scIdPicked({{targetDeck: 4, playerNumber: "2", deckIndex: 3}})
            scIdPicked({{playerNumber: "1", deckIndex: 1}})
            console.log(JSON.stringify(logs))
        """)
        self.assertEqual(out, [["chosen", 4, "here-2C"], ["result in 1 s", 4], ["chosen", 4, "link-1A"], ["result in 1 s", 4]])

    def test_one_real_row_is_taken_at_once_as_engine_does_with_one_deck(self):
        rdp = patched(PICKER + "RemoteDeckPicker.qml")
        self.assertIn("visualPositioningDelayer.restart()\n                    scOnlyRow.restart()\n", rdp)
        body = re.search(r"id: scOnlyRow\n.*?onTriggered: \{\n(.*?)\n            \}\n        \}", rdp, re.S).group(1)
        out = node(f"""
            const RemoteDeckPickerContext = {{InstantDouble: 1, KeySync: 2}}
            function run(shown, context, valid) {{
                const taken = [], selectionDialog = {{shown: shown, context: context, targetDeck: 2, scIdDecks: n => [],
                    scIdLog: (step, o) => taken.push(step + (o.take ? " take" : ""))}}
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
        self.assertEqual(out, [["list take", "1:1"], ["list"], ["list"], [], []])


if __name__ == "__main__":
    unittest.main()
