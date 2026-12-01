#!/usr/bin/env python3
"""Unit tests for Show Linked Player automatic Waveforms-driven switch (#201)."""

from __future__ import annotations

import importlib.util
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BUILD_PACKS = ROOT / "tools/ui-mod/build_packs.py"

sys.path.insert(0, str(ROOT / "tools/az01-packer"))
import legacy_names as legacy

SPEC = importlib.util.spec_from_file_location("ui_mod_build_packs", BUILD_PACKS)
bp = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(bp)

QRC = Path(legacy.LAB) / "5.3.0/qrc"


def _extract_fn(src: str, name: str) -> str:
    m = re.search(rf"(?m)^\tfunction {re.escape(name)}\([^\n]*\) \{{", src)
    assert m is not None, f"missing function {name}"
    start = m.start()
    pos = m.end()
    depth = 1
    while pos < len(src) and depth > 0:
        ch = src[pos]
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
        pos += 1
    assert depth == 0, f"unclosed function {name}"
    return src[start:pos]


def _extract_prop(src: str, name: str) -> str:
    m = re.search(rf"(?m)^\t(?:readonly )?property [^\n]* {re.escape(name)}:\s*([^\n]+)", src)
    assert m is not None, f"missing property {name}"
    return m.group(1).strip()


def _extract_handler(src: str, name: str) -> str:
    m = re.search(rf"(?m)^\t{re.escape(name)}:\s*\{{", src)
    assert m is not None, f"missing handler {name}"
    pos = m.end()
    depth = 1
    while pos < len(src) and depth > 0:
        ch = src[pos]
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
        pos += 1
    assert depth == 0, f"unclosed handler {name}"
    return src[m.end() : pos - 1]


class ShowLinkedPlayerTests(unittest.TestCase):
    def test_switch_entry_and_notes_in_four_deck_entries(self):
        e = bp.FOUR_DECK_ENTRIES
        self.assertIn("id: scLinkedViewEntry", e)
        self.assertIn('objectName: "EngineX_ShowLinkedPlayer"', e)
        self.assertIn('text: "Show Linked Player"', e)
        self.assertIn("EntryBase.SwitchEntry {", e)
        self.assertIn("checkedExternally: !!root.scFourDeckOn", e)
        self.assertIn('onClicked: root.scRestartCall("fourDeckWaveform=" + (root.scFourDeckOn ? 0 : 1))', e)
        self.assertNotIn('"Paired Player"', e)
        self.assertNotIn("pairedView=", e)

        self.assertIn("visible: root.scIsPlayerBoard && !root.scFourDeckOn", e)
        self.assertIn('text: "Single / Dual layer: Shift + Layer, or Layout > PERFORMANCE LAYOUT > Deck Layout"', e)

        note_start = e.index("id: scLinkedViewNote")
        note = e[note_start : e.index("\n\t\t},", note_start)]
        self.assertIn("visible: root.scIsPlayerBoard && root.scFourDeckOn", note)
        self.assertIn('"4 waveforms: all four decks"', note)
        self.assertIn('"2 waveforms: your deck and the other player\'s deck"', note)
        self.assertIn('"2 waveforms: needs 4-Deck Role Auto, 1+3, 2+4, 1 or 2"', note)
        self.assertIn("[root.scLinkedViewNoteIndex]", note)
        self.assertIn('"This player: Deck %1".arg(root.scOwnDeckLabel)', note)

        # 4-Deck Role shows only 2-Waveforms-meaningful choices when Waveforms = 2,
        # warns plainly on both units on conflict, and Shadow Deck Mode keeps its gating.
        self.assertIn("id: scFourDeckRoleEntry", e)
        self.assertIn('objectName: "EngineX_FourDeckRole"', e)
        self.assertIn('text: "4-Deck Role"', e)
        self.assertIn('root.scWaveformsTwo ? ["auto", "13", "24", "1", "2"] : ["auto", "13", "24", "12", "34", "1", "2"]', e)
        self.assertIn('root.scWaveformsTwo ? ["Auto", "1+3", "2+4", "1", "2"] : ["Auto", "1+3", "2+4", "1+2", "3+4", "1", "2"]', e)
        self.assertIn("currentValue: roleIdx >= 0 ? values[roleIdx] : \"\"", e)

        c_start = e.index("id: scFourDeckRoleNote")
        c_note = e[c_start : e.index("\n\t\t},", c_start)]
        self.assertIn('objectName: "EngineX_FourDeckRoleConflictNote"', c_note)
        self.assertIn("visible: root.scIsPlayerBoard && root.scFourDeckOn && root.scRoleConflict !== 0", c_note)
        self.assertIn('color: "#ffb74d"', c_note)
        self.assertIn('"Both players are on Deck %1 — change 4-Deck Role on one player".arg(root.scRoleConflictLabel)', c_note)

        self.assertIn('text: "Shadow Deck Mode"', e)
        self.assertEqual(e.count("visible: root.scIsPlayerBoard && root.scFourDeckOn"), 5)

        # Consoles keep their own Linked View (Stock / Line In) row untouched.
        self.assertIn('id: scConsoleLineEntry', bp.CONSOLE_LINE_ENTRIES)
        self.assertIn('values: ["Stock", "Line In"]', bp.CONSOLE_LINE_ENTRIES)

    def test_live_waveforms_switch_and_deck_count_coupling_js(self):
        if not shutil.which("node"):
            self.skipTest("node not installed")
        src = bp.SERVICES_MAIN
        role_ok_expr = _extract_prop(src, "scPairedRoleOk")
        paired_on_expr = _extract_prop(src, "scPairedOn")
        note_idx_expr = _extract_prop(src, "scLinkedViewNoteIndex")
        swap_expr = _extract_prop(src, "scPairedSwap")
        on_paired_body = _extract_handler(src, "onScPairedOnChanged")
        fn_bindings = "\n".join(
            f"  root.{name} = function(...args) {{\n"
            f"    with (root) {{\n"
            f"      const fn = ({re.sub(rf'^\\s*function\\s+{re.escape(name)}', 'function', _extract_fn(src, name))});\n"
            f"      return fn.apply(root, args);\n"
            f"    }}\n"
            f"  }};"
            for name in ("scLayerPath", "scSettingIsTwo", "scPairedLanes", "scSyncLinkedWaveforms", "scViewControls", "scViewOf", "scViewApply")
        )

        js = f"""
const assert = require('node:assert/strict');
function makeHarness(isPlayer, role, initialViews) {{
  let dcNames = ['2 Decks', '4 Decks'];
  let wcNames = ['2 Waveforms', '4 Waveforms'];
  let dcIdx = 1, wcIdx = 1;
  let calls = [], restartCalls = [], polls = 0, libChanges = 0;
  let _waveformsTwo = false, _linkedSyncing = false;
  let _fourDeckRole = role, _fourDeckOn = role !== '' && isPlayer;
  let _pairedEmpty = 0, _shadowIdle = true, _shadowVer = 9, _shadowRespVer = 'v9', _shadowPollAt = 500;
  const _shadowEmptyArray = [];

  function makeSetting(names, getIdx, setIdx, onSig) {{
    const handlers = [];
    return {{
      settingNames: names,
      get currentIndex() {{ return getIdx(); }},
      get currentName() {{ return names[getIdx()]; }},
      setCurrentIndex(i) {{
        setIdx(i);
        for (const h of handlers) h();
      }},
      settingChanged: {{ connect(fn) {{ handlers.push(fn); }} }},
    }};
  }}
  function firePairedTransition(prevOn) {{
    const nextOn = root.scPairedOn;
    if (prevOn !== nextOn) {{
      with (root) {{ {on_paired_body} }}
    }}
  }}
  const wc = makeSetting(wcNames, () => wcIdx, i => {{ wcIdx = i; }});
  const dc = makeSetting(dcNames, () => dcIdx, i => {{ dcIdx = i; }});
  const vc = {{
    deckController: {{ deckCountSetting: dc, deckStyleSetting: null, albumArtVisible: false }},
    waveformController: {{ waveformCountSetting: wc, waveformOrientationSetting: null }},
    layoutController: null,
    libraryView: {{ visibleSettingValue: false, performanceLibraryEnableClicked() {{ libChanges++; }} }},
  }};
  globalThis.PlanckGUI = {{ views: {{ performanceViewController: vc, isPortrait: false }} }};
  globalThis.Planck = {{ getProperty: () => null }};
  globalThis.Qt = undefined;

  const root = {{
    get scIsPlayerBoard() {{ return isPlayer; }},
    get scFourDeckRole() {{ return _fourDeckRole; }},
    set scFourDeckRole(v) {{ _fourDeckRole = v; }},
    get scFourDeckOn() {{ return _fourDeckOn; }},
    get scShadowEmptyArray() {{ return _shadowEmptyArray; }},
    get scWaveformsTwo() {{ return _waveformsTwo; }},
    set scWaveformsTwo(v) {{
      const prevOn = root.scPairedOn;
      _waveformsTwo = v;
      firePairedTransition(prevOn);
    }},
    get scLinkedSyncing() {{ return _linkedSyncing; }},
    set scLinkedSyncing(v) {{ _linkedSyncing = v; }},
    get scPairedEmpty() {{ return _pairedEmpty; }},
    set scPairedEmpty(v) {{ _pairedEmpty = v; }},
    get scShadowIdle() {{ return _shadowIdle; }},
    set scShadowIdle(v) {{ _shadowIdle = v; }},
    get scShadowVer() {{ return _shadowVer; }},
    set scShadowVer(v) {{ _shadowVer = v; }},
    get scShadowResponseVersion() {{ return _shadowRespVer; }},
    set scShadowResponseVersion(v) {{ _shadowRespVer = v; }},
    get scShadowPollAt() {{ return _shadowPollAt; }},
    set scShadowPollAt(v) {{ _shadowPollAt = v; }},
    scViews: initialViews || {{}},
    scViewQuiet: 0, scViewLast: '', scViewDirty: false,
    scViewPrefs: [],
    scShadowPoll() {{ polls++; }},
    scRestartCall(q) {{ restartCalls.push(q); }},
    scCall(q) {{ calls.push(q); }},
    get scPairedRoleOk() {{ with (this) {{ return ({role_ok_expr}); }} }},
    get scPairedOn() {{ with (this) {{ return ({paired_on_expr}); }} }},
    get scLinkedViewNoteIndex() {{ with (this) {{ return ({note_idx_expr}); }} }},
    get scPairedSwap() {{ with (this) {{ return ({swap_expr}); }} }},
  }};
{fn_bindings}

  wc.settingChanged.connect(() => root.scSyncLinkedWaveforms('waveform'));
  dc.settingChanged.connect(() => root.scSyncLinkedWaveforms('deck'));
  return {{
    root, dc, wc,
    get calls() {{ return calls; }},
    get restartCalls() {{ return restartCalls; }},
    get polls() {{ return polls; }},
  }};
}}

// 1. Player board role 13: live 4 Waveforms <-> 2 Waveforms switching without restarts.
const p13 = makeHarness(true, '13', {{}});
assert.deepEqual(p13.root.scViewOf(1), {{ pads: false, deckCount: '4 Decks', waveformCount: '4 Waveforms' }});
assert.equal(p13.root.scViewApply(p13.root.scViewOf(1)), true);
assert.equal(p13.wc.currentName, '4 Waveforms');
assert.equal(p13.dc.currentName, '4 Decks');
assert.equal(p13.root.scWaveformsTwo, false);
assert.equal(p13.root.scPairedOn, false);
assert.equal(p13.root.scPairedSwap, false);
assert.equal(p13.root.scLinkedViewNoteIndex, 0);

// Switch Waveforms to 2 Waveforms -> switches to Paired Player live and wakes shadow poll.
p13.wc.setCurrentIndex(0);
assert.equal(p13.dc.currentName, '2 Decks');
assert.equal(p13.root.scWaveformsTwo, true);
assert.equal(p13.root.scPairedOn, true);
assert.equal(p13.root.scPairedSwap, false);
assert.equal(p13.root.scLinkedViewNoteIndex, 1);
assert.equal(p13.root.scShadowIdle, false);
assert.equal(p13.root.scShadowVer, 0);
assert.equal(p13.polls, 1);
assert.equal(p13.restartCalls.length, 0);

// Switch Waveforms back to 4 Waveforms -> switches back to 4 Decks live.
p13.wc.setCurrentIndex(1);
assert.equal(p13.dc.currentName, '4 Decks');
assert.equal(p13.root.scWaveformsTwo, false);
assert.equal(p13.root.scPairedOn, false);
assert.equal(p13.root.scLinkedViewNoteIndex, 0);
assert.equal(p13.restartCalls.length, 0);

// Changing Decks directly also aligns Waveforms & mode.
p13.dc.setCurrentIndex(0);
assert.equal(p13.wc.currentName, '2 Waveforms');
assert.equal(p13.root.scPairedOn, true);

// 2. Player board roles 13, 24, 1, and 2 all keep scPairedSwap = false so Deck 1 stays top/left in 2 Waveforms.
for (const r of ['13', '24', '1', '2']) {{
  const h = makeHarness(true, r, {{}});
  h.root.scViewApply({{ pads: false, deckCount: '2 Decks', waveformCount: '2 Waveforms' }});
  assert.equal(h.root.scPairedOn, true, r);
  assert.equal(h.root.scPairedSwap, false, r);
  assert.equal(h.root.scLinkedViewNoteIndex, 1, r);
  h.wc.setCurrentIndex(1);
  assert.equal(h.root.scPairedOn, false, r);
  assert.equal(h.root.scPairedSwap, false, r);
}}

// 3. Incompatible 4-Deck Role (12 / 34): 2 Waveforms disables pairing, keeps 4 Decks & shows role note (index 2).
for (const r of ['12', '34']) {{
  const h = makeHarness(true, r, {{}});
  h.root.scViewApply(h.root.scViewOf(1));
  assert.equal(h.root.scLinkedViewNoteIndex, 0, r);
  h.wc.setCurrentIndex(0);
  assert.equal(h.root.scPairedOn, false, r);
  assert.equal(h.root.scPairedSwap, false, r);
  assert.equal(h.dc.currentName, '4 Decks', r);
  assert.equal(h.root.scLinkedViewNoteIndex, 2, r);
  h.dc.setCurrentIndex(0);
  assert.equal(h.dc.currentName, '4 Decks', r);
  h.wc.setCurrentIndex(1);
  assert.equal(h.dc.currentName, '4 Decks', r);
  assert.equal(h.root.scLinkedViewNoteIndex, 0, r);
}}

// 4. Saved views preserve switching and fill missing waveformCount with 4 Decks / 4 Waveforms.
const sv = makeHarness(true, '13', {{
  '1': {{ pads: false, scWave: 'rgb' }},
  '2': {{ pads: false, deckCount: '2 Decks', waveformCount: '2 Waveforms' }},
}});
assert.deepEqual(sv.root.scViewOf(1), {{ deckCount: '4 Decks', waveformCount: '4 Waveforms', pads: false, scWave: 'rgb' }});
sv.root.scViewApply(sv.root.scViewOf(2));
assert.equal(sv.root.scPairedOn, true);
assert.equal(sv.root.scLinkedViewNoteIndex, 1);
sv.root.scViewApply(sv.root.scViewOf(1));
assert.equal(sv.root.scPairedOn, false);
assert.equal(sv.dc.currentName, '4 Decks');
assert.equal(sv.wc.currentName, '4 Waveforms');

// 5. Board without Paired Player:
// 5a. If 4-deck role were set on a non-player board, forces 4 Decks / 4 Waveforms and scPairedOn=false.
const nonPlayer4 = makeHarness(false, '12', {{}});
nonPlayer4.wc.setCurrentIndex(0);
assert.equal(nonPlayer4.dc.currentName, '4 Decks');
assert.equal(nonPlayer4.wc.currentName, '4 Waveforms');
assert.equal(nonPlayer4.root.scPairedOn, false);
assert.equal(nonPlayer4.root.scLinkedViewNoteIndex, 0);

// 5b. Normal console or Stock player (role == ''): never forces 4 Decks / 4 Waveforms.
for (const isP of [false, true]) {{
  const stock = makeHarness(isP, '', {{}});
  stock.dc.setCurrentIndex(0);
  stock.wc.setCurrentIndex(0);
  assert.equal(stock.dc.currentName, '2 Decks');
  assert.equal(stock.wc.currentName, '2 Waveforms');
  assert.equal(stock.root.scPairedOn, false);
}}
console.log('JS_SHOW_LINKED_PLAYER_PASS');
"""
        res = subprocess.run(["node", "-e", js], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr + res.stdout)
        self.assertIn("JS_SHOW_LINKED_PLAYER_PASS", res.stdout)

    def test_i18n_and_translate_for_show_linked_player(self):
        rows = bp.load_dict()
        dicts = {lang: bp.json.loads(payload) for lang, payload in bp.encoded_dicts(rows).items()}
        keys = (
            "Show Linked Player",
            "4 waveforms: all four decks",
            "2 waveforms: your deck and the other player's deck",
            "2 waveforms: needs 4-Deck Role Auto, 1+3, 2+4, 1 or 2",
            "This player: Deck %1",
            "Both players are on Deck %1 — change 4-Deck Role on one player",
        )
        for key in keys:
            self.assertIn(key, rows, key)
            for lang in ("zh-Hans", "zh-Hant", "es"):
                self.assertTrue(rows[key][lang].strip(), (key, lang))
                self.assertIn(f'"{rows[key][lang]}"', bp.translate(f'\t\t\ttext: "{key}"', {k: rows[k][lang] for k in rows}, set()))
                self.assertEqual(dicts[lang][rows[key][lang]], rows[key][lang], (key, lang))
                self.assertEqual(dicts[lang][key], rows[key][lang], (key, lang))
                self.assertEqual(dicts["en"][rows[key][lang]], key, (key, lang))
        note_line = next(l for l in bp.FOUR_DECK_ENTRIES.splitlines() if "scLinkedViewNoteIndex" in l)
        conflict_line = next(l for l in bp.FOUR_DECK_ENTRIES.splitlines() if "Both players are on Deck %1" in l)
        for lang in ("zh-Hans", "zh-Hant", "es"):
            table = {k: rows[k][lang] for k in rows}
            translated = bp.translate(note_line, table, set())
            for key in keys[1:5]:
                self.assertIn(rows[key][lang], translated, (lang, key))
            self.assertIn(rows[keys[5]][lang], bp.translate(conflict_line, table, set()), lang)

    def test_paired_role_choice_and_conflict_foolproofing_js(self):
        if not shutil.which("node"):
            self.skipTest("node not installed")
        src = bp.SERVICES_MAIN
        e = bp.FOUR_DECK_ENTRIES
        own_label_expr = _extract_prop(src, "scOwnDeckLabel")
        conflict_label_expr = _extract_prop(src, "scRoleConflictLabel")
        r_start = e.index("id: scFourDeckRoleEntry")
        r_block = e[r_start : e.index("\n\t\t},", r_start)]
        ids_expr = re.search(r"readonly property var ids:\s*([^\n]+)", r_block).group(1).strip()
        vals_expr = re.search(r"values:\s*([^\n]+)", r_block).group(1).strip()
        idx_expr = re.search(r"readonly property int roleIdx:\s*([^\n]+)", r_block).group(1).strip()
        cur_expr = re.search(r"currentValue:\s*([^\n]+)", r_block).group(1).strip()
        fns = "\n".join(
            _extract_fn(src, name)
            for name in ("scLayerPath", "scPairedLanes", "scPairedFollow", "scRoleConflictMask", "scRoleConflictText")
        )
        js = f"""
const assert = require('node:assert/strict');
function makeUnit(isPlayer, roleSetting, activeRole, twoWf) {{
  let layers = {{ '/GUI/Decks/DeckLeft/Layer': {{ index: 0 }}, '/GUI/Decks/DeckRight/Layer': {{ index: 0 }} }};
  let pairedEmpty = 0, roleConflict = 0;
  const root = {{
    scIsPlayerBoard: isPlayer,
    scFourDeckOn: true,
    scFourDeckRoleSetting: roleSetting,
    scFourDeckRole: activeRole,
    scWaveformsTwo: twoWf,
    get scPairedEmpty() {{ return pairedEmpty; }},
    set scPairedEmpty(v) {{ pairedEmpty = v; }},
    get scRoleConflict() {{ return roleConflict; }},
    set scRoleConflict(v) {{ roleConflict = v; }},
    scTr(p) {{ return layers[p] || null; }},
    get scOwnDeckLabel() {{ with (this) {{ return ({own_label_expr}); }} }},
    get scRoleConflictLabel() {{ with (this) {{ return ({conflict_label_expr}); }} }},
  }};
  root.scLayerPath = function(r) {{ with (root) {{ return ({_extract_fn(src, "scLayerPath").replace("function scLayerPath", "function")})(r); }} }};
  root.scPairedLanes = function(r, l, d) {{ with (root) {{ return ({_extract_fn(src, "scPairedLanes").replace("function scPairedLanes", "function")})(r, l, d); }} }};
  root.scPairedFollow = function(d) {{ with (root) {{ return ({_extract_fn(src, "scPairedFollow").replace("function scPairedFollow", "function")})(d); }} }};
  root.scRoleConflictMask = function(r, c, d) {{ with (root) {{ return ({_extract_fn(src, "scRoleConflictMask").replace("function scRoleConflictMask", "function")})(r, c, d); }} }};
  root.scRoleConflictText = function(m) {{ with (root) {{ return ({_extract_fn(src, "scRoleConflictText").replace("function scRoleConflictText", "function")})(m); }} }};
  function roleRow() {{
    const ids = (function() {{ with (root) {{ return ({ids_expr}); }} }})();
    const values = (function() {{ with (root) {{ return ({vals_expr}); }} }})();
    const roleIdx = (function() {{ const _ids = ids; with (root) {{ return ({idx_expr.replace('ids.', '_ids.')}); }} }})();
    const currentValue = (function() {{ const _vals = values, _ri = roleIdx; with (root) {{ return ({cur_expr.replace('values[', '_vals[').replace('roleIdx', '_ri')}); }} }})();
    return {{ ids, values, currentValue }};
  }}
  return {{ root, layers, roleRow }};
}}

// 1. Auto on both units in 2 Waveforms: 13 (1+3) vs 24 (2+4), role choices match 2 Waveforms, no conflict.
const autoL = makeUnit(true, 'auto', '13', true);
const autoR = makeUnit(true, 'auto', '24', true);
assert.deepEqual(autoL.roleRow().ids, ['auto', '13', '24', '1', '2']);
assert.deepEqual(autoL.roleRow().values, ['Auto', '1+3', '2+4', '1', '2']);
assert.equal(autoL.roleRow().currentValue, 'Auto');
assert.equal(autoL.root.scOwnDeckLabel, '1+3');
assert.equal(autoR.root.scOwnDeckLabel, '2+4');
assert.equal(autoL.root.scRoleConflictMask('13', undefined, [{{ deck: 2, active: true }}, {{ deck: 4 }}]), 0);
assert.equal(autoR.root.scRoleConflictMask('24', undefined, [{{ deck: 1, active: true }}, {{ deck: 3 }}]), 0);

// 2. Left = 2, Right = 1 in 2 Waveforms (and mixed 2/13 or 24/1): zero conflict, clear active-deck labels, single-role forces Layer A.
for (const [ls, la, rs, ra, wl, wr] of [
  ['2', '2', '1', '1', '2', '1'],
  ['24', '24', '13', '13', '2+4', '1+3'],
  ['2', '2', 'auto', '13', '2', '1+3'],
  ['24', '24', '1', '1', '2+4', '1'],
]) {{
  const l = makeUnit(true, ls, la, true);
  const r = makeUnit(true, rs, ra, true);
  assert.equal(l.root.scOwnDeckLabel, wl);
  assert.equal(r.root.scOwnDeckLabel, wr);
  assert.equal(l.root.scRoleConflictMask(la, undefined, [{{ deck: parseInt(ra[0]), active: true }}]), 0);
  assert.equal(r.root.scRoleConflictMask(ra, undefined, [{{ deck: parseInt(la[0]), active: true }}]), 0);
}}

// Single role resets previous Layer B index on its own side so it stays on Deck 1 or Deck 2.
for (const [role, path, expSide, expDeck] of [
  ['1', '/GUI/Decks/DeckLeft/Layer', '/GUI/Decks/DeckRight/Layer', 2],
  ['2', '/GUI/Decks/DeckRight/Layer', '/GUI/Decks/DeckLeft/Layer', 1],
]) {{
  const u = makeUnit(true, role, role, true);
  u.layers[path].index = 1;
  u.root.scPairedFollow([{{ deck: expDeck, key: 'k', active: true }}]);
  assert.equal(u.layers[path].index, 0, role);
  assert.equal(u.root.scOwnDeckLabel, role);
  assert.equal(u.roleRow().currentValue, role);
}}

// 3. Both on 1 (explicit or Auto vs 1): BOTH units detect conflict = [1], Auto stays 'auto' and keeps pairing.
for (const [sA, aA, cA, dA, sB, aB, cB, dB, lblA, lblB] of [
  ['1', '1', [1], [{{ deck: 2, src: 1 }}], '1', '1', [1], [{{ deck: 2, src: 1 }}], '1', '1'],
  ['auto', '13', [1], [{{ deck: 2, src: 1 }}], '1', '1', [1], [{{ deck: 2, src: 1 }}], '1', '1'],
  ['2', '2', [2], [{{ deck: 1, src: 2 }}], '2', '2', [2], [{{ deck: 1, src: 2 }}], '2', '2'],
  ['auto', '24', [2], [{{ deck: 1, src: 2 }}], '2', '2', [2], [{{ deck: 1, src: 2 }}], '2', '2'],
  ['13', '13', [1, 3], [{{ deck: 2, src: 1 }}, {{ deck: 4, src: 3 }}], '13', '13', [1, 3], [{{ deck: 2, src: 1 }}, {{ deck: 4, src: 3 }}], '1+3', '1+3'],
]) {{
  const uA = makeUnit(true, sA, aA, true);
  const uB = makeUnit(true, sB, aB, true);
  const mA = uA.root.scRoleConflictMask(aA, cA, dA);
  const mB = uB.root.scRoleConflictMask(aB, cB, dB);
  const mA_fb = uA.root.scRoleConflictMask(aA, undefined, dA);
  const mB_fb = uB.root.scRoleConflictMask(aB, undefined, dB);
  assert.notEqual(mA, 0, aA); assert.notEqual(mB, 0, aB);
  assert.equal(mA, mA_fb); assert.equal(mB, mB_fb);
  uA.root.scRoleConflict = mA; uB.root.scRoleConflict = mB;
  assert.equal(uA.root.scRoleConflictLabel, lblA);
  assert.equal(uB.root.scRoleConflictLabel, lblB);
  assert.equal(uA.root.scFourDeckRoleSetting, sA);
  assert.equal(uB.root.scFourDeckRoleSetting, sB);
  assert.notEqual(uA.root.scPairedLanes(aA, 0, dA), null);
}}

// 4. 4 Waveforms keeps all 7 role choices; switching saved 12/34 into 2 Waveforms leaves currentValue empty (never highlights Auto).
const wf4 = makeUnit(true, '12', '12', false);
assert.deepEqual(wf4.roleRow().ids, ['auto', '13', '24', '12', '34', '1', '2']);
assert.equal(wf4.roleRow().currentValue, '1+2');
assert.equal(wf4.root.scOwnDeckLabel, '1+2');
const wf2 = makeUnit(true, '12', '12', true);
assert.equal(wf2.roleRow().currentValue, '');

// 5. Console (non-player) and Line-In entries never trigger conflict.
const con = makeUnit(false, '12', '12', true);
assert.equal(con.root.scRoleConflictMask('12', [1], [{{ deck: 1, lineIn: true, src: 1 }}]), 0);
assert.equal(autoL.root.scRoleConflictMask('13', undefined, [{{ deck: 2, lineIn: true, src: 1 }}]), 0);
"""
        res = subprocess.run(["node", "-e", js], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr + res.stdout)

    def test_paired_2_waveforms_keeps_deck1_top_left_for_all_roles(self):
        if not shutil.which("node"):
            self.skipTest("node not installed")
        old_root = bp.ROOT
        try:
            bp.ROOT = "Skins/Embedded/"
            mw_patches = bp.edits(False)["Skins/EngineOS/UI/CompositeControls/PerformanceView/MainViewResponsiveWaveforms.qml"]
        finally:
            bp.ROOT = old_root

        stock_mw = (
            "    readonly property int deckGroupMode: deckControl.deckGroupMode\n"
            "            decksSwapped: responsiveWaveform.deckControl.decksSwapped\n"
            "            deckViewsModel: responsiveWaveform.deckControl.topDeckViews\n"
            "            decksSwapped: responsiveWaveform.deckControl.decksSwapped\n"
            "            playheadPosition: 0\n"
            "            decksSwapped: responsiveWaveform.deckControl.decksSwapped\n"
            "            deckViewsModel: responsiveWaveform.deckControl.bottomDeckViews\n"
            "                decksSwapped: responsiveWaveform.deckControl.decksSwapped\n"
            "            active: responsiveWaveform.padViewController && (!bottomDecks.visible || Config.device.hasSideScreens)\n"
            "                id: bottomPads\n"
        )
        patched_mw = stock_mw
        for old, new in mw_patches:
            patched_mw = patched_mw.replace(old, new)
        self.assertNotIn("scDecksSwapped", patched_mw)
        self.assertNotIn("scPairedSwap", patched_mw)
        self.assertEqual(patched_mw.count("decksSwapped: responsiveWaveform.deckControl.decksSwapped"), 4)

        m_sw = re.search(r"^\s*decksSwapped:\s*([^\n]+)", patched_mw, re.M)
        self.assertIsNotNone(m_sw)
        effective_expr = m_sw.group(1).strip()
        sc_swap_decl = re.search(r"readonly property bool scDecksSwapped:\s*([^\n]+)", patched_mw)
        sc_swap_decl_expr = sc_swap_decl.group(1).strip() if sc_swap_decl else "null"

        src = bp.SERVICES_MAIN
        role_ok_expr = _extract_prop(src, "scPairedRoleOk")
        paired_on_expr = _extract_prop(src, "scPairedOn")
        swap_expr = _extract_prop(src, "scPairedSwap")
        fn_bindings = "\n".join(
            f"  root.{name} = function(...args) {{\n"
            f"    with (root) {{\n"
            f"      const fn = ({re.sub(rf'^\\s*function\\s+{re.escape(name)}', 'function', _extract_fn(src, name))});\n"
            f"      return fn.apply(root, args);\n"
            f"    }}\n"
            f"  }};"
            for name in ("scLayerPath", "scPairedLanes")
        )
        js = f"""
const assert = require('node:assert/strict');
function evalOrder(role, waveformsTwo, stockDecksSwapped) {{
  const root = {{
    scIsPlayerBoard: true,
    scFourDeckRole: role,
    scWaveformsTwo: waveformsTwo,
    scShadowEmptyArray: [],
    get scPairedRoleOk() {{ with (this) {{ return ({role_ok_expr}); }} }},
    get scPairedOn() {{ with (this) {{ return ({paired_on_expr}); }} }},
    get scPairedSwap() {{ with (this) {{ return ({swap_expr}); }} }},
  }};
{fn_bindings}
  const deckControl = {{ decksSwapped: stockDecksSwapped }};
  const responsiveWaveform = {{
    deckControl,
    scDecksSwapped: ({sc_swap_decl_expr}),
  }};
  const effectiveSwapped = ({effective_expr});
  // Mirror HorizontalWaveforms.qml ListModel [3, 1, 2, 4] + TopToBottom vs BottomToTop and Decks.qml LeftToRight vs RightToLeft.
  const model = [3, 1, 2, 4];
  const orderedAll = effectiveSwapped ? model.slice().reverse() : model.slice();
  const visibleWfs = waveformsTwo ? orderedAll.filter(d => d === 1 || d === 2) : orderedAll;
  const topHeaders = effectiveSwapped ? [2, 1] : [1, 2];
  return {{
    pairedOn: root.scPairedOn,
    pairedSwap: root.scPairedSwap,
    effectiveSwapped,
    visibleWfs,
    topHeaders,
  }};
}}

for (const role of ['13', '24', '1', '2']) {{
  // 2 Waveforms (Show Linked Player On): both units match Deck 1 top/left, Deck 2 bottom/right.
  const two = evalOrder(role, true, false);
  assert.equal(two.pairedOn, true, role);
  assert.equal(two.pairedSwap, false, role);
  assert.equal(two.effectiveSwapped, false, role);
  assert.deepEqual(two.visibleWfs, [1, 2], role);
  assert.deepEqual(two.topHeaders, [1, 2], role);

  // Manual stock Deck Swap still works when toggled by the user.
  const twoSwapped = evalOrder(role, true, true);
  assert.equal(twoSwapped.effectiveSwapped, true, role);
  assert.deepEqual(twoSwapped.visibleWfs, [2, 1], role);
  assert.deepEqual(twoSwapped.topHeaders, [2, 1], role);

  // 4 Waveforms keeps stock [3, 1, 2, 4] order and [1, 2] header order.
  const four = evalOrder(role, false, false);
  assert.equal(four.pairedOn, false, role);
  assert.equal(four.effectiveSwapped, false, role);
  assert.deepEqual(four.visibleWfs, [3, 1, 2, 4], role);
  assert.deepEqual(four.topHeaders, [1, 2], role);
}}
"""
        res = subprocess.run(["node", "-e", js], capture_output=True, text=True)
        self.assertEqual(res.returncode, 0, res.stderr + res.stdout)

    def test_build_packs_four_languages_and_layer_fast_intact(self):
        if not QRC.is_dir():
            self.skipTest("5.3.0 qrc fixture not available")
        rows = bp.load_dict()
        with tempfile.TemporaryDirectory(prefix="show-linked-player-") as tmp:
            out = Path(tmp) / "packs"
            subprocess.run(
                ["python3", str(BUILD_PACKS), "--qrc", str(QRC), "--out", str(out)],
                check=True,
                capture_output=True,
                text=True,
            )
            for lang in ("en", "zh-Hans", "zh-Hant", "es"):
                tab = (out / lang / "Skins/Embedded/Views/ControlCenter/Tabs/LayoutManagerTab.qml").read_text(encoding="utf-8")
                main = (out / lang / "Skins/Embedded/EmbeddedMain.qml").read_text(encoding="utf-8")
                dp = (out / lang / "Skins/EngineOS/UI/CompositeControls/DeckPads/DeckPads.qml").read_text(encoding="utf-8")
                dt = (out / lang / "Skins/EngineOS/UI/CompositeControls/DeckTrackData/DeckTrackData.qml").read_text(encoding="utf-8")
                mw = (out / lang / "Skins/EngineOS/UI/CompositeControls/PerformanceView/MainViewResponsiveWaveforms.qml").read_text(encoding="utf-8")
                expected_label = "Show Linked Player" if lang == "en" else rows["Show Linked Player"][lang]
                expected_note = "4 waveforms: all four decks" if lang == "en" else rows["4 waveforms: all four decks"][lang]
                expected_own = "This player: Deck %1" if lang == "en" else rows["This player: Deck %1"][lang]
                expected_conflict = (
                    "Both players are on Deck %1 — change 4-Deck Role on one player"
                    if lang == "en"
                    else rows["Both players are on Deck %1 — change 4-Deck Role on one player"][lang]
                )
                self.assertIn(expected_label, tab, lang)
                self.assertIn(expected_note, tab, lang)
                self.assertIn(expected_own, tab, lang)
                self.assertIn(expected_conflict, tab, lang)
                self.assertNotIn("Paired Player", tab, lang)
                self.assertIn("scSyncLinkedWaveforms", main, lang)
                self.assertIn("scPersistentDecks", dp, lang)
                self.assertIn("scCanMini", dt, lang)
                self.assertIn("persistent: true", mw, lang)
                self.assertNotIn("scDecksSwapped", mw, lang)
                self.assertIn("decksSwapped: responsiveWaveform.deckControl.decksSwapped", mw, lang)


if __name__ == "__main__":
    unittest.main()
