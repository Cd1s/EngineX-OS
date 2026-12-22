"""#513 (Mixstream Pro Go, v5.4.0.4-r3): "on the very first track I tested I saw the stems option but it disappeared" (stock Apple Music
and TIDAL), and Stems offered on Engine's own offline TIDAL tracks, where the tap did nothing.

Stock 5.4.0 never offers Stems on a streamed row (its own action only flashes while the row's data is on its way) and gives nobody the
file. The maintainer's rule (2026-12-22): Stems on official streaming rows too, with every Stems target (this deck, LAN Computer,
Server). EngineX gets the same recording from a service the DJ is signed in to (pkg/webui/stems_official.go), renders it, and loads the
stemmed copy when the official track is loaded. Runs the generated code of both swipe sides and of the shared functions in Node."""

import importlib.util
import json
import re
import subprocess
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location("build_packs_issue513", REPO / "tools/ui-mod/build_packs.py")
bp = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bp)


def node(script, data=None):
    r = subprocess.run(["node", "-e", script], input=json.dumps(data), capture_output=True, text=True)
    if r.returncode:
        raise AssertionError(r.stderr[-1800:])
    return json.loads(r.stdout or "null")


def swipe_text(side):
    return "\n".join(new for _, new in bp.edits(False)[bp.ROOT + f"Views/BrowseView/Components/Components/Swipe{side}Item.qml"])


def swipe_functions(text):
    names = ("scRowActions", "scRowStreamUri", "scRealTidalRow", "scOfficialRow")
    found = [re.search(r"    function " + n + r"\([a-z]*\) \{[\s\S]*?\n    \}\n", text) for n in names]
    return "".join(m.group(0) for m in found if m)


class StreamedRowStemsTest(unittest.TestCase):
    HARNESS = r"""
const {fns, stem, cases} = JSON.parse(require('node:fs').readFileSync(0, 'utf8')), out = {};
for (const [name, c] of Object.entries(cases)) {
    const row = c.row, trackList = c.list, root = Object.assign({scStemOfficial: () => true}, c.root), scRowScope = c.root.scScope;
    const CollectionCategoryOfflineLibrary = 'offline';
    const Planck = {librarianController: {devicesController: {isCurrentDeviceNetworkDrive: false},
                                          collectionController: {getTrackUrisFromUniversalIds: () => ''}}};
    out[name] = eval(fns + `;(() => {
        // 5.4.0 DefaultActionGroup on a board that renders Stems: Stem only when the row is not streamed and has none yet
        const stock = ['Deck 1', 'Prepare'].concat(!row.isStreamingTrack && !row.stemState ? ['Stem'] : []);
        const actions = (typeof scRowActions === 'function' ? scRowActions : l => l)(stock.map(label => ({display: {label}})));
        const leftActions = actions, rightActions = actions;
        return [actions.map(a => a.display.label), ${stem}, typeof scOfficialRow === 'function' && scOfficialRow()];
    })()`);
}
console.log(JSON.stringify(out));
"""

    def test_official_and_enginex_rows_offer_stems_and_stocks_dead_action_never_shows(self):
        def row(uri="", provider="", flags=0, streaming=None, track=77, stems=0, song="Song"):
            return {"isStreamingTrack": bool(flags) if streaming is None else streaming, "streamingProviderName": provider, "stemState": stems,
                    "modelData": {"trackId": track, "uri": uri, "providerName": provider, "streamingFlags": flags, "stems": stems, "song": song}}
        stream = {"isStemsList": False, "isStreamingCollection": True, "currentCollectionCategory": "streaming"}
        offline = {"isStemsList": False, "isStreamingCollection": False, "currentCollectionCategory": "offline"}
        local = {"isStemsList": False, "isStreamingCollection": False, "currentCollectionCategory": "collection"}
        root = lambda scope, signed_in=True, loaded=True, target="official": {"scStemsTarget": target, "scScope": scope, "scTidalLoggedIn": signed_in, "scUiLoaded": loaded}
        tidal = row("streaming://TIDAL/Track/99", "TIDAL", 1)
        apple = row("streaming://AppleMusic/Track/5", "AppleMusic", 1)
        empty = {"isStreamingTrack": False, "streamingProviderName": "", "stemState": 0, "modelData": {}}
        # name -> (row, list, root, ours offered, goes the official way)
        cases = {
            "Apple Music row whose data is on its way": (empty, stream, root("deezer"), False, False),
            "Apple Music row": (apple, stream, root("deezer"), True, True),
            "Apple Music row, LAN": (apple, stream, root("deezer", target="lan"), True, True),
            "Apple Music row, Server": (apple, stream, root("deezer", target="server"), True, True),
            "Apple Music row not yet counted as streamed": (dict(apple, isStreamingTrack=False), stream, root("deezer"), True, True),
            "SoundCloud row": (row("streaming://SoundCloud/Track/5", "SoundCloud", 1), stream, root(""), True, True),
            "Amazon Music row": (row("", "Amazon Music", 1), stream, root(""), True, True),
            "real TIDAL row": (tidal, stream, root("tidal"), True, True),
            "real TIDAL row, on-deck": (tidal, stream, root("tidal", target="local"), True, True),
            "real TIDAL row before the deck knows the account": (tidal, stream, root("tidal", False, False), False, False),
            "Engine's offline TIDAL row after Apple Music (EngineX)": (tidal, offline, root("applemusic"), True, True),
            "Engine's offline TIDAL row in the TIDAL scope": (tidal, offline, root("tidal"), True, True),
            "EngineX Deezer row": (tidal, stream, root("deezer"), True, False),
            "EngineX row, TIDAL not signed in": (tidal, stream, root("tidal", False), True, False),
            "Dropbox file": (row("streaming://Dropbox/Track/66", "Dropbox", 1), stream, root("deezer"), False, False),
            "local track": (row(), local, root("tidal"), False, False),  # stock's own action, relabelled
            "local track that has Stems": (row(stems=3), local, root("tidal"), True, False),
        }
        for side in ("Left", "Right"):
            text = swipe_text(side)
            stem = re.search(r"readonly property bool scStem: (.*)\n", text).group(1)
            got = node(self.HARNESS, {"fns": swipe_functions(text), "stem": stem, "cases": {k: {"row": c[0], "list": c[1], "root": c[2]} for k, c in cases.items()}})
            for name, (stock, own, official) in got.items():
                with self.subTest(side=side, row=name):
                    self.assertEqual("Stem" in stock, name == "local track", stock)
                    self.assertEqual(stock[:2], ["Deck 1", "Prepare"], "only the Stems action may go")
                    self.assertEqual((bool(own), official), cases[name][3:5])

    def test_the_tap_goes_the_official_way_and_never_ends_in_silence(self):
        for side in ("Left", "Right"):
            text = swipe_text(side)
            actions = "leftActions" if side == "Left" else "rightActions"
            path = bp.ROOT + f"Views/BrowseView/Components/Components/Swipe{side}Item.qml"
            commit = next(new for old, new in bp.edits(False)[path] if old == f"        {actions}[actionIndex].trigger(row.index)\n")
            script = r"""
const {fns, commit, actions, answers} = JSON.parse(require('node:fs').readFileSync(0, 'utf8')), out = [];
for (const [name, provider, uri, lib, scope, answer] of answers) {
    const calls = [], CollectionCategoryOfflineLibrary = 'offline', trackList = {}, scRowScope = scope, scStemsRow = false, scDeck = 0, actionCommitMessages = ['a', 'm'];
    const root = {scStemsTarget: 'lan', scScope: scope, scTidalLoggedIn: true, scT: s => s, scReRoute: () => false, scReNotice: s => calls.push(['notice', s]),
        scStemOfficial: (...a) => { calls.push(['official', ...a]); return answer }, scStemStream: id => { calls.push(['import', id]); return true }};
    const row = {index: 4, isStreamingTrack: true, streamingProviderName: provider, modelData: {trackId: 77, uri, song: 'Song', artist: 'A', length: '3:20'}};
    const Planck = {librarianController: {collectionController: {getTrackUrisFromUniversalIds: () => lib}, stemsQueueManager: {startRenderTracks: id => calls.push(['render', id])}}};
    let scStemBusy = false, textCommitValid = '';
    const leftActions = [{display: {label: 'Deck 1'}, trigger: () => calls.push(['stock'])}], rightActions = leftActions, actionIndex = 1;
    eval(fns + commit);
    out.push([name, calls, scStemBusy]);
}
console.log(JSON.stringify(out));
"""
            got = node(script, {"fns": swipe_functions(text), "commit": commit, "actions": actions, "answers": [
                ["Apple Music", "AppleMusic", "streaming://AppleMusic/Track/5", "", "deezer", True],
                ["uri only in the library", "AppleMusic", "", "uri=streaming://AppleMusic/Track/6#x", "deezer", True],
                ["real TIDAL", "TIDAL", "streaming://TIDAL/Track/99", "", "tidal", "busy"],
                ["no address", "AppleMusic", "", "", "deezer", False],
                ["EngineX row", "TIDAL", "streaming://TIDAL/Track/99", "", "deezer", True]]})
            self.assertEqual(got, [
                ["Apple Music", [["official", "streaming://AppleMusic/Track/5", "Song", "A", "3:20"]], False],
                ["uri only in the library", [["official", "streaming://AppleMusic/Track/6", "Song", "A", "3:20"]], False],
                ["real TIDAL", [["official", "streaming://TIDAL/Track/99", "Song", "A", "3:20"]], True],
                ["no address", [["official", "", "Song", "A", "3:20"], ["notice", "Download failed"]], False],
                ["EngineX row", [["import", 77]], False]], side)


class OfficialStemsFlowTest(unittest.TestCase):
    PRELUDE = r"""
const assert = require('node:assert/strict');
String.prototype.arg = function(v) { return this.replace('%1', v) };
const xhrs = [], notices = [], loads = [], uris = {}, library = {};
class XMLHttpRequest { open(m, u) { this.url = u } setRequestHeader() {} send() { xhrs.push(this) }
    answer(status, body) { this.readyState = 4; this.status = status; this.responseText = body === undefined ? '' : JSON.stringify(body); this.onreadystatechange() } }
let playing = false, scStemRows = {}, scStemTotal = 0, scStemDone = 0, scStemOfficialIds = {};
console.warn = () => {};
const Planck = {librarianController: {collectionController: {getTrackUrisFromUniversalIds: ids => library[ids[0]] || ''}},
    getProperty: p => ({translator: /TrackUri$/.test(p) ? {string: uris[p.match(/Deck(\d)/)[1]]} : /PlayState$/.test(p) ? {state: playing}
        : new Proxy({}, {set: (o, k, v) => { loads.push([p, v]); return true }})})};
const root = {scScope: 'tidal', scTidalLoggedIn: true, scTidalSynthetic: false, scPerfBlocksOptional: false, scStemMax: 3, scLoadSeq: {}, scFourDeckRole: '',
    scPausedText: () => 'paused', scT: s => s, scReNotice: s => notices.push(s), scStemPending: () => pending, scStemAsk: () => 1, scStemAnswered: () => true,
    scStemMark: (ids, mark) => { for (const i of ids) scStemRows[i] = mark }, scStemHand: (id, rows) => handed.push([id, rows]), scNoteService: () => {},
    scServiceOf: x => x.service || '', scPrioritizeTrack: () => {},
    get scStemOfficialIds() { return scStemOfficialIds }, set scStemOfficialIds(v) { scStemOfficialIds = v }, get scStemRows() { return scStemRows }};
let pending = {}; const handed = [];
"""

    def run_js(self, body):
        names = {"scStemPlace": "mark, total, done", "scStemState": "uid", "scOfficialUri": "uid", "scStemDropped": "info",
                 "scStemOfficial": "uri, title, artist, length", "scStemStream": "uid", "scSwapStemmed": "deck, uri", "scSwapOfficial": "deck, uri, load"}
        fns = []
        for name, args in names.items():
            m = re.search(r"\tfunction " + name + r"\(" + re.escape(args) + r"\) \{[\s\S]*?\n\t\}", bp.SERVICES_MAIN)
            self.assertIsNotNone(m, name)
            fns.append(m.group(0) + f"\nroot.{name} = {name};")
        r = subprocess.run(["node", "-e", self.PRELUDE + "\n".join(fns) + body], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr[-1800:])

    def test_a_tap_asks_for_the_recording_marks_its_row_and_hands_it_to_the_queue(self):
        self.run_js(r"""
library.u1 = 'x?uri=streaming://TIDAL/Track/99#streaming%3A%2F%2FTIDAL%2FTrack%2F99';
assert.equal(scStemOfficial('streaming://TIDAL/Track/99', 'A & B?', 'Ä', '3:20'), true);
let u = new URL(xhrs[0].url);
assert.equal(u.pathname, '/v1/enginex/stems/official');
assert.deepEqual([...u.searchParams], [['uri', 'streaming://TIDAL/Track/99'], ['title', 'A & B?'], ['artist', 'Ä'], ['length', '3:20']]);
xhrs[0].answer(200, {id: 700});
assert.ok(xhrs[1].url.endsWith('/v1/enginex/stems/source?id=700'), xhrs[1].url);
assert.equal(scStemState('u1'), 'wait', 'the tapped official row shows its Stems on their way');
xhrs[1].answer(200, {path: '/data/x.flac', row: 12, trackId: 42});
assert.deepEqual(handed, [[42, ['700', '12']]], 'rendered by the queue, so by the selected Stems target');
// The mark belongs to this service's track only.
library.u2 = 'uri=streaming://TIDAL/Track/100'; library.u3 = 'uri=streaming://AppleMusic/Track/99';
assert.equal(scStemState('u2'), ''); assert.equal(scStemState('u3'), '');
// A track no service has: the row says so.
scStemOfficial('streaming://TIDAL/Track/100', 'T', 'A', '3:20'); xhrs[2].answer(200, {id: 701}); 
globalThis.scStemFailed = {running: true};
xhrs[3].answer(502); assert.equal(scStemState('u2'), 'fail');
// Refused address, full queue, a Performance Mode that pauses Stems: always an answer, never silence.
scStemOfficial('streaming://AppleMusic/Track/7', 'T', 'A', '3:20'); xhrs[4].answer(400); assert.deepEqual(notices, ['Download failed']);
pending = {1: 1, 2: 1, 3: 1}; assert.equal(scStemOfficial('streaming://AppleMusic/Track/7', 'T', 'A', ''), 'busy'); pending = {};
root.scPerfBlocksOptional = true; assert.equal(scStemOfficial('streaming://AppleMusic/Track/7', 'T', 'A', ''), true); assert.equal(notices.pop(), 'paused'); root.scPerfBlocksOptional = false;
for (const bad of ['', 'file:///a.mp3', 'streaming://Dropbox/Track/6']) assert.equal(scStemOfficial(bad, 'T', 'A', ''), false, bad);
assert.equal(xhrs.length, 5);
""")

    def test_rows_dropped_on_the_stems_list(self):
        self.run_js(r"""
library.a = 'uri=streaming://AppleMusic/Track/5'; library.t = 'uri=streaming://TIDAL/Track/9'; library.l = '/Music/a.mp3?trackId=3';
const info = id => ({uniqueID: id, trackName: 'T', artist: 'A', trackLength: '3:20'});
assert.equal(scStemDropped(info('a')), true); assert.equal(scStemDropped(info('t')), true); assert.equal(scStemDropped(info('l')), false);
root.scScope = 'deezer'; assert.equal(scStemDropped(info('t')), false, 'an EngineX row keeps the EngineX import');
assert.equal(xhrs.length, 2);
""")

    def test_loading_the_official_track_loads_its_stemmed_copy(self):
        self.run_js(r"""
const load = (deck, uri) => { const n = xhrs.length; uris[deck] = uri; scSwapStemmed(deck, uri); return xhrs.slice(n) };
const byUri = list => list.find(x => x.url.includes('?uri='));
const copy = {path: '/data/Stems/A - Song #1.flac', ready: true}, want = ['/Client/Librarian/AddToDatabaseAndLoadToDeck1', 'file:///data/Stems/A%20-%20Song%20%231.flac'];
let x = byUri(load(1, 'streaming://AppleMusic/Track/5'));
assert.equal(new URL(x.url).searchParams.get('uri'), 'streaming://AppleMusic/Track/5');
x.answer(200, copy); assert.deepEqual(loads.pop(), want);
// Real TIDAL: by its uri, and the gateway's own track of the same number is still never used.
let both = load(1, 'streaming://TIDAL/Track/9');
both.find(x => x.url.includes('?id=9')).answer(200, {path: '/data/other.flac', ready: true}); assert.equal(loads.length, 0);
byUri(both).answer(200, copy); assert.deepEqual(loads.pop(), want);
// TIDAL's offline library while another service is open: no gateway row of that number, so its uri is asked.
root.scScope = 'deezer';
let n = xhrs.length, first = load(1, 'streaming://TIDAL/Track/77')[0]; assert.ok(first.url.includes('?id=77'));
first.answer(404); byUri(xhrs.slice(n)).answer(200, copy); assert.deepEqual(loads.pop(), want);
// An EngineX row without a copy is answered with its service: no second question.
n = xhrs.length; first = load(1, 'streaming://TIDAL/Track/5')[0]; first.service = 'deezer'; first.answer(404); assert.equal(xhrs.length, n + 1);
// Not ready yet, a playing deck, a newer load, no copy: the official track stays.
byUri(load(1, 'streaming://AppleMusic/Track/5')).answer(200, {path: '/x', ready: false});
x = byUri(load(1, 'streaming://AppleMusic/Track/5')); playing = true; x.answer(200, copy); playing = false;
x = byUri(load(1, 'streaming://AppleMusic/Track/5')); load(1, 'file:///media/USB/a.mp3'); x.answer(200, copy);
byUri(load(1, 'streaming://AppleMusic/Track/5')).answer(404);
assert.deepEqual(loads, []);
""")


if __name__ == "__main__":
    unittest.main()
