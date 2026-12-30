"""Check the real dictionaries and QML transformer without a vendor image."""
import json
import re
import unittest
from pathlib import Path

import build_packs as packs


class GermanPackTests(unittest.TestCase):
    def test_choice_and_round_trip(self):
        rows = packs.load_dict()
        self.assertIn("de", packs.LANGUAGES)
        self.assertIn('"Deutsch"', packs.LANGUAGE_ENTRY)
        dictionaries = {k: json.loads(v) for k, v in packs.encoded_dicts(rows).items()}
        keyed = packs.keyed_rows(rows)
        tokens = re.compile(r'%\d+|\$\{[^}]+\}|\\n|<br\s*/>')
        for en, values in rows.items():
            de = values["de"]
            self.assertEqual(sorted(tokens.findall(en)), sorted(tokens.findall(de)), en)
            self.assertEqual(en.endswith(" "), de.endswith(" "), en)
            self.assertEqual(dictionaries["de"][en], de)
            for lang in packs.LANGUAGES:
                key = en if en in keyed["de"] else de
                self.assertEqual(dictionaries[lang][key], packs.spelling_of(rows, en, lang), en)

    def test_live_and_ultra(self):
        rows = packs.load_dict()
        table = {en: t["de"] for en, t in rows.items()}
        source = 'text: "Language"\ntext: "Account"\ntext: track.title'
        static = packs.translate(source, table, {"Account"})
        self.assertEqual(static, 'text: "Sprache"\ntext: "Account"\ntext: track.title')
        live = packs.translate(source, table, {"Account"}, live=True, rows=rows)
        self.assertIn('Math.scI18n.t("Sprache")', live)
        self.assertIn('text: "Account"\ntext: track.title', live)

    def test_only_compact_search_cancel_is_abbreviated(self):
        rows = packs.load_dict()
        self.assertEqual(rows["Cancel"]["de"], "Abbrechen")
        for lang in packs.LANGUAGES:
            table = {en: packs.spelling_of(rows, en, lang) for en in rows}
            source = 'labelText: "Cancel"\ntext: "Cancel"'
            normal = packs.translate(source, table, set(), live=True, rows=rows)
            compact = packs.translate(source, table, set(), live=True, rows=rows, search_lang=lang)
            self.assertNotIn("Abbr.", normal)
            self.assertEqual(normal.splitlines()[1], compact.splitlines()[1])
            entry = compact.splitlines()[0]
            options = json.loads(entry.split(".pick(", 1)[1].split(") : ", 1)[0])
            self.assertEqual(options, {"en": "Cancel", "de": "Abbr.", "zh-Hans": "取消",
                                       "zh-Hant": "取消", "es": "Cancelar"})
            self.assertTrue(entry.endswith(" : " + json.dumps(options[lang], ensure_ascii=False) + ")"))

    def test_restart_recognizes_pack(self):
        hook = (Path(__file__).parent / "engine_ui_hook.c").read_text()
        body = hook.split("static void pack_dir(char *out, size_t size) {", 1)[1].split("\n}", 1)[0]
        self.assertIn('char lang[16] = "en"', body)
        self.assertIn('!strcmp(line + 5, "de")', body)


if __name__ == "__main__":
    unittest.main()
