"""Exercise the language selectors without booting Engine or mounting a firmware image."""
import json
from pathlib import Path
import re
import shutil
import subprocess
import unittest

HERE = Path(__file__).resolve().parent
SHOTS = (HERE / "doc-shots.sh").read_text(encoding="utf-8")
SWITCH = (HERE / "lang-switch-probe.qml").read_text(encoding="utf-8")
LANGS = list(json.loads(re.search(r"property var names: \((.*)\)", SWITCH)[1]))


class GermanSandbox(unittest.TestCase):
    def test_language_arguments_and_overlap(self):
        check = SHOTS[SHOTS.index("    pair=${DOC_SHOT_LANG_SWITCH}"):SHOTS.index("    lang_run()")]
        for pair in ("en:de", "de:en", "de:de", "zh-Hans:zh-Hant", "es:de", "de:bad", "xyz:de"):
            with self.subTest(pair=pair):
                r = subprocess.run(["bash", "-ec", 'DOC_SHOT_LANG_SWITCH=$1\n' + check, "probe", pair],
                                   capture_output=True, text=True)
                self.assertEqual(r.returncode, int(pair in ("de:bad", "xyz:de")), r.stderr)
        self.assertEqual(re.search(r"for pack in \$\{DOC_SHOT_PACKS:-([^}]+)\}", SHOTS)[1].split(), LANGS)

    @unittest.skipUnless(shutil.which("node"), "requires node")
    def test_language_row_and_tour(self):
        monkey = (HERE / "ui-monkey-probe.qml").read_text(encoding="utf-8")
        languages = json.loads(re.search(r"property var languages: (.*)", monkey)[1])
        self.assertEqual(languages, LANGS)
        self.assertIn("de", languages)
        groups = re.findall(r"for l in ([^;]+); do cp", (HERE / "ui-monkey.sh").read_text())
        self.assertEqual(len(groups), 2)
        for group in groups:
            self.assertEqual(group.split(), languages)
        js = SWITCH[SWITCH.index("    function languageEntry()"):SWITCH.index("    function buttonFor(")]
        js += monkey[monkey.index("    function langSteps()"):monkey.index("\n    }", monkey.index("    function langSteps()")) + 6]
        subprocess.run(["node"], input='const languages = ' + json.dumps(languages) + ';\n' + js + """
const assert = require("node:assert/strict");
const names = Object.fromEntries(languages.map(l => [l, l]));
const row = { ids: languages, selected() {} };
function find(test) { return [{ ids: ["en", "de"], selected() {} }, row].find(test) }
assert.equal(languageEntry(), row);
const seen = new Set(), stuck = 0, dead = 0, errors = 0;
function setLang(l) { seen.add(l) }
function add(label, delay, fn) { fn() }
function qHome() {}
function say() {}
langSteps();
assert.deepEqual(seen, new Set(languages));
""", text=True, check=True)

    def test_german_keyboard_is_staged_and_rendered(self):
        self.assertIn("keyboard-german/keyboard_layouts/de_DE", SHOTS)
        self.assertIn("de_DE", re.search(r"for state in ([^;]+); do", SHOTS)[1].split())
        keyboard = (HERE / "keyboard-shot-probe.qml").read_text(encoding="utf-8")
        self.assertIn("de_DE", json.loads(re.search(r"activeLocales = (.*)", keyboard)[1]))


if __name__ == "__main__":
    unittest.main()
