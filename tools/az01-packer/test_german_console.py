"""Language selection, text integrity and keyboard packaging, without hardware."""
import json
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
WEB = ROOT / "pkg/webui"


class GermanConsole(unittest.TestCase):
    @unittest.skipUnless(shutil.which("node"), "requires node")
    def test_browser_language_and_placeholders(self):
        page = (WEB / "index.html").read_text(encoding="utf-8")
        self.assertIn('<option value="de">Deutsch</option>', page)
        self.assertIn('<button data-lang="de">Deutsch</button>', page)
        js = page[page.index("const T={"):page.index("\n", page.index("function t(k,"))]
        driver = r"""
const assert = require("node:assert/strict");
const vm = require("node:vm");
const lookup = new vm.Script(SOURCE + "\n;({lang, T, LANGS, t})");
for (const [locale, saved, query, expected] of [
    ["de-DE", null, "", "de"], ["de-AT", null, "", "de"], ["de", null, "", "de"],
    ["en-US", "de", "", "de"], ["de-CH", "es", "", "es"], ["es", "en", "?lang=de", "de"],
    ["en-US", null, "?lang=xx", "en"], ["zh-TW", null, "", "zh-Hant"], ["zh-CN", null, "", "zh-Hans"]
]) {
    const localStorage = {getItem: () => savedChoice, setItem: (_, v) => { savedChoice = v }};
    let savedChoice = saved;
    const {lang, T, LANGS, t} = lookup.runInNewContext({
        location: {search:query}, URLSearchParams, localStorage, navigator: {language: locale}
    });
    assert.equal(lang, expected);
    if (lang !== "de") continue;
    assert.equal(t("deckLang"), "Decksprache");
    assert.equal(t("stemsMgrCut"), "Unvollständig");
    assert.equal(LANGS.indexOf("de"), 4);
    const slots = text => (text.match(/\{\d+\}/g) || []).sort();
    for (const [key, values] of Object.entries(T)) {
        assert.equal(values.length, LANGS.length, key);
        assert.ok(values[4].trim(), key);
        assert.deepEqual(slots(values[4]), slots(values[0]), key);
    }
}
"""
        subprocess.run(["node"], input=driver.replace("SOURCE", json.dumps(js)), text=True, check=True)

    def test_keyboard_archive(self):
        root = ROOT / "docs/mods/src/keyboard-german"
        manifest = json.loads((root / "mod.json").read_text())
        with tempfile.TemporaryDirectory() as tmp:
            archive = Path(tmp) / (manifest["id"] + "-" + manifest["version"] + ".tar.gz")
            subprocess.run(["sh", root / "pack.sh", archive], check=True)
            with tarfile.open(archive) as tar:
                expected = ["mod.json", "LICENSE", "README.md", *manifest["qmlFiles"]]
                self.assertCountEqual(tar.getnames(), expected)
                for name in expected:
                    self.assertEqual(tar.extractfile(name).read(), (root / name).read_bytes())
                for source, target in manifest["qmlFiles"].items():
                    self.assertEqual(source, target)
                    self.assertTrue(target.startswith("keyboard_layouts/de_DE/"))
        qml = (root / "keyboard_layouts/de_DE/main.qml").read_text()
        rows = ["".join(re.findall('text: "(.)"', s)) for s in qml.split("KeyboardRow {")[1:]]
        self.assertEqual(rows[:3], ["qwertzuiopü", "asdfghjklöä", "yxcvbnm,.ß"])


if __name__ == "__main__":
    unittest.main()
