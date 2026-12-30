#!/usr/bin/env python3
"""The community theme for the XDJ-AZ look (#457) used with a finger, in the real Engine: the list's double tap, its column names, and the pitch value.

    SHADOW_TWIN_WORK=/var/tmp/<fresh> SHADOW_TWIN_BOARD=JC11 SHADOW_TWIN_CARD=card0 SHADOW_TWIN_PANEL=90 enginex-run sandbox -- \\
        python3 tools/shadow-twin/check_theme_list.py --pictures <folder> <package.tar.gz>
"""
import json
import os
import subprocess
import sys
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import check_mod_screens  # noqa: E402
import check_glide  # noqa: E402
import check_open_decks  # noqa: E402
import check_track_screen as page  # noqa: E402
import twin  # noqa: E402

SIDE = check_mod_screens.SIDE
JS = """(() => {""" + page.HELP + """ %s })()"""
LIST = """
 const head = find(top, o => o.objectName === "Browser_TrackList_ColumnHeader"), names = [], rows = [];
 const texts = (o, out) => { if (!o || o.visible === false) return; if (typeof o.text === "string" && o.text && o.font !== undefined) out.push([o.text, box(o), String(o.color)]); for (const c of o.children || []) texts(c, out) };
 if (head) texts(head, names);
 for (let i = 0; i < 12; i++) { const r = find(top, o => o.objectName === "EmbeddedTracklistRowDelegate" && o.index === i); if (!r) continue; const t = []; texts(r, t);
  const m = r.modelData || {}; rows.push({i: i, box: box(r), song: String(m.song || ""), bpm: String(m.bpm || ""), key: String(m.key || ""), texts: t}) }
 const load = find(top, o => typeof o.text === "string" && /^LOAD [1-4]$/.test(o.text) && o.visible), l = [];
 if (load) { const go = o => { if (!o || o.visible === false) return; if (/^LOAD [1-4]$/.test(String(o.text || ""))) l.push([o.text, box(o)]); for (const c of o.children || []) go(c) }; go(top) }
 const c = Planck.librarianController.currentCollectionController, i = root.rtTr("/Client/Librarian/" + c.who() + "/CurrentIndex");
 return JSON.stringify({head: head ? box(head) : null, names: names, rows: rows, load: l, at: i ? i.unnormalized : -1, role: String(c.getLastSortingRole()), order: Number(c.getLastSortOrder()), panel: [p.width, p.height]});
"""


# The theme draws the pitch value itself, not as Engine's SpeedInfo: any text of that shape that a DJ can see.
PITCH = "typeof o.text === 'string' && /^[+-]?[0-9]+[.][0-9][0-9]%%$/.test(o.text) && o.width > 0 && o.visible"
PITCHES = """
 const out = []; const go = o => { if (!o || o.visible === false || o.opacity === 0) return; if (""" + PITCH.replace("%%", "%") + """) out.push([o.text, box(o)]); for (const c of o.children || []) go(c) };
 go(top); return JSON.stringify(out);
"""
OWN_VALUE = "find(top, o => " + PITCH.replace("%%", "%") + " && Number(o.text.replace('%', '')) !== 0)"
DECK = "JSON.stringify({speed: root.rtTr('/Engine/Deck1/Speed').value, glides: root.scGlideActive(1), on: root.scGlideToOriginal})"


def bare(text: str) -> str:
    """A name without its spaces: a line of the log that wraps loses one."""
    return text.replace(" ", "")


class Theme(check_mod_screens.Screens):
    taken = 0
    begin = check_open_decks.OpenDecks.begin
    picture = check_open_decks.OpenDecks.picture

    def tour(self, name: str) -> None:
        self.args.pictures, keep = None, self.args.pictures
        super().tour(name)
        self.args.pictures = keep

    def js(self, body: str):
        return twin.evj(SIDE, JS % body)

    def look(self) -> dict:
        return self.js(LIST)

    def set_glide_rate(self, rate: float) -> None:
        self.ask("POST", f"/v1/enginex/ui?glideToOriginal=true&glideRate={rate}")
        check_glide.wait_for(
            lambda: abs(float(twin.evj(SIDE, "JSON.stringify(Number(root.scGlideRate))")) - rate) < 1e-6,
            timeout=15,
            label=f"glideRate={rate}",
        )

    def finger(self, what: str, held: float = 0.08) -> bool:
        if not twin.evj(SIDE, page.FINGER % (what, "press")):
            return False
        time.sleep(held)
        return twin.evj(SIDE, page.FINGER % (what, "release"))

    def row(self, i: int, times: int = 1) -> None:
        for n in range(times):
            self.finger(page.ROW % i, 0.05)
            if n < times - 1:
                time.sleep(0.05)
        time.sleep(0.9)

    def column(self, name: str) -> dict:
        ok = self.finger(f'find(top, o => typeof o.text === "string" && o.text.indexOf({json.dumps(name)}) === 0 && o.parent && o.parent.parent && find(o.parent.parent.parent || o.parent.parent, x => x === o))')
        time.sleep(1.2)
        got = self.look()
        got["touched"] = ok
        return got

    def browse(self) -> None:
        twin.ev(SIDE, "root.closeDialogs(); root.rtTr('/GUI/ShowBrowseView').state = true; 'browse'")
        time.sleep(1.5)

    def check(self, name: str, mods: list[str], plain: dict[str, int]) -> None:
        super().switch(mods[0], True)
        have = {m["id"]: m for m in json.loads(self.console("GET", "/v1/enginex/mods"))["mods"]}[mods[0]]
        print("     ", json.dumps({k: have.get(k) for k in ("version", "carried", "hiddenBy", "quarantined")}, ensure_ascii=False), flush=True)
        self.say(not (have.get("carried") or {}).get("asIs") and not have.get("hiddenBy") and not have.get("quarantined"), "every page is fitted to this version", have)
        self.say(True, f"Engine comes up with the theme ({self.restart():.0f} s)")
        self.plug()
        self.browse()
        s = self.look()
        self.say(bool(s["head"]), "the row with the column names is there", s["names"])
        self.picture("list")
        if s["head"] and s["rows"]:
            over = [n for n in s["names"] if n[1][2] > s["head"][2] + 1 or n[1][0] < s["head"][0] - 1]
            self.say(not over, "every column name lies inside its row", over)
            self.say(s["rows"][0]["box"][1] >= s["head"][3] - 1, "the first song starts below the names", [s["head"], s["rows"][0]["box"]])
            words = {bare(n[0]).rstrip("▲▼"): n[1] for n in s["names"]}
            r = s["rows"][0]
            for col, value in (("BPM", r["bpm"]), ("Key", r["key"]), ("Time", next((x[0] for x in r["texts"] if ":" in x[0]), ""))):
                at = next((t[1] for t in r["texts"] if t[0] == value and value), None)
                if col == "Time" and col not in words:
                    continue  # 3.2.0 has no name there
                if at and col in words:
                    print(f"      column {col}: the name at x {words[col][0]}-{words[col][2]}, the value {value!r} at x {at[0]}-{at[2]}", flush=True)
                    self.say(at[0] < words[col][2] + 12 and words[col][0] - 12 < at[2], f"the name {col} stands over its values", [words[col], at])
        # one tap chooses, two open the load buttons
        self.row(1)
        s = self.look()
        self.say(s["at"] == 1 and not s["load"], "one tap chooses the song and opens nothing", {"at": s["at"], "load": s["load"]})
        self.row(1, 2)
        s = self.look()
        self.say(len(s["load"]) in (2, 4), f"two taps open the load buttons: {[x[0] for x in s['load']]}", s["load"])
        self.picture("load")
        if s["load"]:
            self.finger('find(top, o => o.text === "LOAD 2")')
            time.sleep(3)
            d = self.state()["decks"][1]
            self.say(bool(d[0]), f"LOAD 2 puts the song on deck 2: {d[4]}", d)
            self.browse()
            self.say(not self.look()["load"], "the load buttons are gone after the load", self.look()["load"])
        # sorting by a column
        for col, key in (("BPM", "bpm"), ("Key", "key"), ("Track", "song"), ("Time", "length")):
            for turn in (1, 2):
                was = self.look()
                if col not in [bare(n[0]).rstrip("▲▼") for n in was["names"]]:
                    print("      no column", col, flush=True)
                    break
                want = 1 if was["role"] == key and was["order"] == 0 else 0  # a tap on the column that is sorted already turns the order round
                s = self.column(col)
                values = [r.get(key, "") for r in s["rows"]]
                num = [float(v) for v in values if v.replace(".", "", 1).isdigit()]
                ok = s["role"] == key and s["order"] == want
                self.say(ok, f"{col}, tap {turn}: Engine sorts by {s['role']}, {'up' if s['order'] == 0 else 'down'}", {"touched": s["touched"], "role": s["role"], "order": s["order"], "before": [was["role"], was["order"]]})
                if key == "bpm" and len(num) > 1:
                    self.say(num == sorted(num, reverse=want == 1), f"{col}, tap {turn}: the list is in that order: {num}", values)
                shown = [bare(n[0]) for n in s["names"]]
                self.say(col + ("▲" if s["order"] == 0 else "▼") in shown and sum(n[-1] in "▲▼" for n in shown) == 1, f"{col}, tap {turn}: the arrow says so: {shown}", shown)
        self.picture("sorted")
        # the pitch value: hold it, and the tempo glides back (only with the switch on)
        self.ask("POST", "/v1/enginex/ui?glideToOriginal=true&glideRate=5")
        time.sleep(3)
        for deck in (1, 2):
            self.load(deck - 1, deck)
            self.play(deck)
        for view in ("2deck", "4deck", "vertical"):
            self.set_glide_rate(5)
            try:
                twin.switch_view_one(SIDE, view)
            except Exception as e:  # noqa: BLE001
                print("      no such view:", view, e, flush=True)
                continue
            time.sleep(1.5)
            twin.ev(SIDE, "root.rtTr('/GUI/ShowBrowseView').state = false; 'decks'")
            time.sleep(0.8)
            twin.ev(SIDE, "(() => { const t = root.rtTr('/Engine/Deck1/Speed'); t.softValue = 0.35; t.value = 0.35 })(); 'speed'")
            time.sleep(0.8)
            seen = self.js(PITCHES)
            stock = bool(twin.evj(SIDE, check_glide.VALUES)["at"])
            value = check_glide.VALUE % 1 if stock else OWN_VALUE
            hit = self.finger(value, 1.35)
            now = twin.evj(SIDE, DECK)
            self.say(bool(hit) and now["glides"], f"{view}: holding the pitch value of deck 1 lets it glide", {"touched": hit, **now, "seen": seen, "stock": stock})
            if now["glides"]:
                end = time.monotonic() + 40
                while time.monotonic() < end and twin.evj(SIDE, DECK)["glides"]:
                    time.sleep(0.3)
                now = twin.evj(SIDE, DECK)
                self.say(now["speed"] == 0.5 and not now["glides"], f"{view}: it ends at exactly 0 %", now)
                twin.ev(SIDE, "(() => { const t = root.rtTr('/Engine/Deck1/Speed'); t.softValue = 0.35; t.value = 0.35 })(); 'speed'")
                time.sleep(0.8)
                self.set_glide_rate(0.5)
                self.finger(value, 1.35)
                time.sleep(0.4)
                self.finger(value, 0.08)
                time.sleep(0.4)
                now = twin.evj(SIDE, DECK)
                self.say(not now["glides"] and 0.35 < now["speed"] < 0.5, f"{view}: a tap stops it where it is", now)
            twin.ev(SIDE, "root.scGlideCancel(1); 'stop'")
            self.picture("deck-" + view)
        new = {k: n for k, n in self.complaints().items() if k not in plain}
        broken = [k for k in new if check_mod_screens.BROKEN.search(k)]
        self.say(not broken, "every page can be loaded", broken)
        for k, n in sorted(new.items()):
            print(f"     new with the theme ({n}x): {k}", flush=True)


check_mod_screens.Screens = Theme
if __name__ == "__main__":
    sys.exit(check_mod_screens.main())
