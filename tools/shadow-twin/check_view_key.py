#!/usr/bin/env python3
"""VIEW on the panel: from the library to the decks and back, whatever was done before (#618).

    SHADOW_TWIN_WORK=/var/tmp/<fresh> SHADOW_TWIN_BOARD=JC11 enginex-run sandbox -- python3 tools/shadow-twin/check_view_key.py [--stock screens]

Every press comes in as the panel's own MIDI message (../az01-packer/controller-seq-fixture.c). After each thing that a DJ does in the library VIEW has to
show the decks, and pressed again the library. A line says FAIL when it does not, with what the screen counts as an open window then."""
import argparse
import json
import os
import sys
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import check_eject  # noqa: E402
import check_instant_double_knob as knob  # noqa: E402
import check_track_screen as page  # noqa: E402
import twin  # noqa: E402
from check_link_ondemand import list_sources, wait_for  # noqa: E402

SIDE = check_eject.SIDE
VIEW = {"JC11": (15, 7), "JC11S": (15, 7)}
KNOB = {"JC11": (15, 6, 5), "JC11S": (15, 6, 5)}  # channel, press, turn
NOW = """(() => {
 const t = p => { const q = root.rtTr(p); return q ? q : {} }, b = Planck.librarianController.browserSourceControllerPtr();
 return JSON.stringify({library: !!t("/GUI/ShowBrowseView").state, window: !!t("/GUI/HasOpenDialogs").state, dialog: !!root.dialogOpen,
  overlay: root.currentOverlay ? String(root.currentOverlay) : "", foreground: !!root.foregroundHasChildren, fx: !!root.djFxSelectDialogOpen, keyboard: !!Qt.inputMethod.visible,
  source: !!PlanckGUI.views.sourceScreenView.visible, focus: String(t("/Qml/ControlFocus/FocusArea").string || ""), list: String(t("/Client/Librarian/Collections").string || ""),
  kind: String(t("/Client/Librarian/CollectionCategories").string || ""), device: String(t("/Client/Librarian/DevicesController/CurrentDevice").string || ""), legacy: !!b.usesLegacyUI});
})()"""
JS = """(() => {""" + page.HELP + """ %s })()"""


class View(check_eject.Eject):
    failed = 0

    def say(self, ok: bool, text: str, more="") -> bool:
        print(f"{'PASS' if ok else 'FAIL'} {text}{'' if ok else '  ' + json.dumps(more, ensure_ascii=False)}", flush=True)
        self.failed += not ok
        return ok

    def now(self) -> dict:
        return twin.evj(SIDE, NOW)

    def js(self, body: str):
        return twin.evj(SIDE, JS % body)

    def finger(self, what: str, held: float = 0.1) -> bool:
        if not twin.evj(SIDE, page.FINGER % (what, "press")):
            return False
        time.sleep(held)
        return twin.evj(SIDE, page.FINGER % (what, "release"))

    def view(self) -> dict:
        ch, note = VIEW[twin.BOARD]
        knob.panel(SIDE, f"/press?ch={ch}&note={note}&ms=70")
        time.sleep(1.1)  # the official module waits for a second press
        return self.now()

    def turn(self, n: int = 1) -> None:
        ch, _push, cc = KNOB[twin.BOARD]
        knob.panel(SIDE, f"/cc?ch={ch}&cc={cc}&val={1 if n > 0 else 127}")
        time.sleep(0.25)

    def push(self) -> None:
        ch, note, _cc = KNOB[twin.BOARD]
        knob.panel(SIDE, f"/press?ch={ch}&note={note}&ms=60")
        time.sleep(0.8)

    def library(self) -> dict:
        s = self.now()
        for _ in range(3):
            if s["library"] and not s["window"]:
                break
            twin.ev(SIDE, "root.closeDialogs(); root.rtTr('/GUI/ShowBrowseView').state = true; 'library'")
            time.sleep(0.8)
            s = self.now()
        return s

    def both(self, what: str) -> None:
        """From the library to the decks with one press, and back with one."""
        before = self.now()
        away = self.view()
        ok = self.say(before["library"] and not away["library"], f"{what}: VIEW shows the decks", {"before": before, "after": away})
        if not ok:
            print("     once more:", json.dumps(self.view()), flush=True)
            twin.ev(SIDE, "root.rtTr('/GUI/ShowBrowseView').state = false; 'decks'")
            time.sleep(0.6)
        back = self.view()
        self.say(back["library"], f"{what}: VIEW shows the library again", back)
        self.library()

    def source(self, name: str) -> dict:
        """The Source page with a finger, and a tap on that drive."""
        twin.ev(SIDE, "PlanckGUI.views.sourceScreenView.onQuickSourceButtonClicked(); 'source'")
        time.sleep(1.2)
        rows = list_sources(SIDE)
        at = next((r["i"] for r in rows if name in json.dumps(r)), None)
        if at is None:
            print("     no such source:", name, json.dumps(rows)[:600], flush=True)
            return self.now()
        hit = self.finger(f'(() => {{ const c = find(top, o => o.objectName === "ConnectedSource"); return c && c.itemAtIndex ? c.itemAtIndex({at}) : null }})()')
        time.sleep(2.5)
        s = self.now()
        print(f"     source {name}: row {at}, touched {hit}: {json.dumps(s)}", flush=True)
        if s["source"]:
            twin.ev(SIDE, "PlanckGUI.views.sourceScreenView.close(); 'closed'")
            time.sleep(0.8)
        return self.now()

    def run(self) -> int:
        self.build = twin.prepare_build_source(local=True)
        self.sizes, self.songs = {}, []
        self.up()
        self.songs = self.songs_of_card()
        self.plug()
        rows = list_sources(SIDE)
        print("     sources:", json.dumps(rows)[:900], flush=True)
        self.library()
        self.both("just the list")
        self.both("once more")
        for i, d in enumerate((1, 2)):
            self.load(i, d)
        self.library()
        self.both("two songs loaded")
        self.play(1)
        time.sleep(1)
        self.both("one song plays")
        self.turn()
        self.turn()
        self.both("after the knob")
        names = [check_eject.VOLUME] + [n for n in ("Internal", "PRIME 4", "az01") if n in json.dumps(rows)]
        for n in names + names[:1]:
            self.source(n)
            self.library()
            self.both(f"after the source {n}")
        # through the Source page without choosing anything
        twin.ev(SIDE, "PlanckGUI.views.sourceScreenView.onQuickSourceButtonClicked(); 'source'")
        time.sleep(1.0)
        s = self.view()
        self.say(not s["source"], "VIEW closes the Source page", s)
        self.library()
        self.both("after the Source page")
        # a row with the finger, its details by holding it, the search
        self.finger(page.ROW % 1)
        time.sleep(0.6)
        self.both("after a tap on a row")
        self.finger(page.ROW % 1, held=1.2)
        time.sleep(1.0)
        print("     held:", json.dumps(self.now()), flush=True)
        self.view()
        self.library()
        self.both("after the details of a song")
        for n in (1, 2, 3):
            self.source(names[n % len(names)])
            self.play(1, n % 2 == 0)
            self.both(f"changing the source, round {n}")
        print("RESULT", "FAILED" if self.failed else "all passed", flush=True)
        return 1 if self.failed else 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--stock", default="")
    ap.add_argument("--reuse", action="store_true")
    ap.add_argument("--demo", default="")
    args = ap.parse_args()
    for name, value in {"card": "demo", "drive": [], "same_name": False, "pair": False, "mount_hook": "", "states": "", "seconds": 150.0, "fs": "exfat", "engine_env": "", "attach": False, "up": False}.items():
        setattr(args, name, value)
    assert os.environ.get("SHADOW_TWIN_WORK"), "set a fresh SHADOW_TWIN_WORK"
    knob.give_a_panel()
    v = View(args)
    try:
        return v.run()
    finally:
        twin.cmd_down(argparse.Namespace(clean=False, purge=False))


if __name__ == "__main__":
    sys.exit(main())
