#!/usr/bin/env python3
"""Can the DJ eject a drive whatever the decks do, and who holds it when it does not go? (discussion 554)

One player (side A of the twin) with the real Engine, stream-sync, the mount hook of this tree and the model's own libmount. The drive
service on the system bus unmounts as edisksd does: a plain umount through the hook, which fails when somebody has something of the drive
open; Engine asks again once a second and gives up after 30 times ("Failed to eject").

    SHADOW_TWIN_WORK=/var/tmp/ej SHADOW_TWIN_BOARD=JP21 python3 tools/shadow-twin/check_eject.py [--states idle,playing] [--times 3]
    ... --up       only start it, for the next runs:  --attach --states ...

A sampler reads the open files, the working folder and the mapped files of every process of the player, ten times a second. For each state: how long
the drive took, how often the unmount was refused, who had what of the drive open then, and whether the decks play on. --fs exfat, vfat (the one it was started with).
Exit code 1 when a drive did not go, or later than --limit seconds after the last thing the DJ pressed."""
import argparse
import collections
import json
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import threading
import time
from contextlib import closing
from pathlib import Path

HERE = Path(__file__).resolve().parent
PACKER = HERE.parent / "az01-packer"
sys.path[:0] = [str(HERE), str(PACKER)]
PORT = 18002
VOLUME = "CARD"


def links(pid: str, maps: bool):
    """(what, path) of everything a process has open."""
    base = f"/proc/{pid}/"
    for what in ("cwd", "root"):
        try:
            yield what, os.readlink(base + what)
        except OSError:
            pass
    try:
        for fd in os.listdir(base + "fd"):
            try:
                yield "fd " + fd, os.readlink(f"{base}fd/{fd}")
            except OSError:
                pass
        if maps:
            with open(base + "maps", encoding="utf-8", errors="replace") as f:
                for line in f:
                    at = line.find("/media/")
                    if at > 0:
                        yield "map", line[line.index("/"):].rstrip("\n")
    except OSError:
        pass


def name_of(pid: str) -> str:
    """As it was started: Engine calls its first thread SceneGraph."""
    try:
        return Path(f"/proc/{pid}/cmdline").read_bytes().split(b"\0")[0].decode(errors="replace").rpartition("/")[2] or "?"
    except OSError:
        return "?"


def holders(volume: str, pids=None, maps: bool = True) -> list:
    """[pid, program, what, path on the drive] of whoever has something of the drive open."""
    mark = f"/root/media/{volume}"
    out = []
    for pid in pids if pids is not None else [p for p in os.listdir("/proc") if p.isdigit()]:
        for what, path in links(pid, maps):
            at = path.find(mark)
            if at >= 0 and path[at + len(mark):at + len(mark) + 1] in ("", "/", " "):
                out.append([pid, name_of(pid), what, path[at + len(mark):] or "/"])
    return out


def drive_service(root: str, port: str, fs: str, *images: str) -> None:
    """Runs in player A's namespaces. A drive is an image; Mount and Unmount run the model's own programs with the hook, as edisksd's libmount does."""
    import dbus
    import dbus.service
    from dbus.mainloop.glib import DBusGMainLoop
    from gi.repository import GLib
    from http.server import BaseHTTPRequestHandler, HTTPServer
    import edisksd_fixture as fx

    def note(**what) -> None:
        print(json.dumps({"t": time.time(), **what}), flush=True)

    def inside(*cmd: str) -> subprocess.CompletedProcess:
        return subprocess.run(["chroot", root, "/usr/bin/env", "-i", "PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LD_PRELOAD=/tmp/edisksd-hook.so", *cmd],
                              capture_output=True, text=True)

    class Real(fx.Drive):
        def __init__(self, bus, root, source, number):
            self.node = f"sd{chr(97 + number)}1"
            super().__init__(bus, root, source.with_suffix(""), number)
            self.image, self.lock = source, threading.Lock()

        def values(self):
            v = super().values()
            v[fx.FS]["Type"] = fs
            return v

        def tell(self):
            self.PropertiesChanged(fx.FS, {"Mountpoints": self.values()[fx.FS]["Mountpoints"]}, [])

        @dbus.service.method(fx.FS, in_signature="a{sv}", out_signature="s", async_callbacks=("done", "fail"))
        def Mount(self, options, done, fail):
            threading.Thread(target=self.go_in, args=(done, fail), daemon=True).start()

        def go_in(self, done, fail):
            at = time.monotonic()
            loop = subprocess.run(["losetup", "-f", "--show", str(self.image)], check=True, capture_output=True, text=True).stdout.strip()
            dev, point = Path(root) / "dev" / self.node, self.folder()
            dev.unlink(missing_ok=True)
            subprocess.run(["mknod", str(dev), "b", "7", loop.removeprefix("/dev/loop")], check=True)
            point.mkdir(parents=True, exist_ok=True)
            options = "nosuid,nodev,noexec," + {"vfat": "utf8=1,shortname=mixed", "exfat": "iocharset=utf8"}[fs]
            r = inside("mount", "-t", fs, "-o", options, f"/dev/{self.node}", f"/media/{self.name}")
            subprocess.run(["losetup", "-d", loop], check=False)
            note(did="mount", drive=self.name, rc=r.returncode, s=round(time.monotonic() - at, 2), said=(r.stdout + r.stderr).strip()[-900:])

            def answer():
                if r.returncode:
                    fail(dbus.DBusException(r.stderr[-200:] or "mount failed"))
                    return
                self.mounted = True
                self.tell()
                done(f"/media/{self.name}")
            GLib.idle_add(answer)

        @dbus.service.method(fx.FS, in_signature="a{sv}", async_callbacks=("done", "fail"))
        def Unmount(self, options, done, fail):
            threading.Thread(target=self.go_out, args=(done, fail), daemon=True).start()

        def go_out(self, done, fail):
            with self.lock:
                before = holders(self.name)
                at = time.monotonic()
                r = inside("umount", f"/media/{self.name}")
                took = time.monotonic() - at
                after = holders(self.name) if r.returncode else []
            said = (r.stdout + r.stderr).strip()
            note(did="unmount", drive=self.name, rc=r.returncode, s=round(took, 3), said=said[-700:], before=before, after=after)

            def answer():
                if r.returncode:
                    fail(dbus.DBusException("Operation failed: target is busy" if "busy" in said else said[-200:], name=fx.NAME + ".Error.Failed"))
                    return
                self.mounted = False
                self.tell()
                done()
            GLib.idle_add(answer)

        def drop(self):
            if self.mounted:
                r = inside("umount", "-l", f"/media/{self.name}")
                note(did="let go", drive=self.name, rc=r.returncode)
                self.mounted = False

    DBusGMainLoop(set_as_default=True)
    bus = dbus.bus.BusConnection(f"unix:path={root}/run/dbus/system_bus_socket")
    held = dbus.service.BusName(fx.NAME, bus)  # noqa: F841 (the name goes with the object)
    manager = fx.Manager(bus, root, os.path.dirname(images[0]))
    manager.sources = [Path(i) for i in images]

    def plug(name):
        number = next(i for i, p in enumerate(manager.sources) if p.stem == name)
        if name not in manager.drives:
            d = manager.drives[name] = Real(bus, root, manager.sources[number], number)
            manager.InterfacesAdded(dbus.ObjectPath(d.path), d.values())

    class Control(BaseHTTPRequestHandler):
        def do_GET(self):
            what, _, name = self.path.lstrip("/").partition("?")
            GLib.idle_add({"plug": plug, "pull": manager.pull}[what], name)
            self.send_response(200)
            self.end_headers()

        def log_message(self, *args):
            pass
    threading.Thread(target=HTTPServer(("127.0.0.1", int(port)), Control).serve_forever, daemon=True).start()
    note(did="ready")
    GLib.MainLoop().run()


if len(sys.argv) > 1 and sys.argv[1] == "--drive-service":
    drive_service(*sys.argv[2:])
    sys.exit(0)

import rb_stick  # noqa: E402
import twin  # noqa: E402
from check_link_ondemand import browse_rows, list_sources, start_side_custom, wait_for, wait_ui_pack_ready  # noqa: E402
from check_rb_no_reanalysis import Bench, console_ready, squeeze  # noqa: E402

SIDE = "A"
SONGS = [("one", "m4a"), ("two", "m4a"), ("three", "mp3"), ("four", "flac"), ("five", "m4a"), ("six", "mp3"), ("seven", "wav"), ("eight", "aiff")]
STATE = """(() => {
 const g = p => root.rtTr(p) || {}, d = "/Client/Librarian/DevicesController/", out = {decks: []};
 out.blocker = g(d + "EjectionBlocker").unnormalized; out.going = !!g(d + "EjectionInProgress").state; out.failed = !!g(d + "EjectionFailed").state;
 for (let n = 1; n < 5; n++) { const t = "/Engine/Deck" + n; out.decks.push([g(t + "/Track/SongLoaded").state ? 1 : 0, g(t + "/PlayState").state ? 1 : 0,
  g(t + "/Track/SongAnalyzed").state ? 1 : 0, Math.round((g(t + "/Track/TrackPosition").value || 0) / 441) / 100, String(g(t + "/Track/FileName").string || "")]) }
 return JSON.stringify(out);
})()"""


class Sampler(threading.Thread):
    """What is open on the drive, ten times a second: when it was opened, when closed."""

    def __init__(self):
        super().__init__(daemon=True)
        self.open: dict = {}
        self.closed: list = []
        self.stop, self.ticks, self.slowest = False, 0, 0.0

    def run(self):
        pids, looked = [], 0.0
        space = os.readlink(f"/proc/{twin.init_pid_of(SIDE)}/ns/mnt")
        while not self.stop:
            at = time.time()
            if at - looked > 0.5:
                looked, pids = at, []
                for p in os.listdir("/proc"):
                    try:
                        if p.isdigit() and os.readlink(f"/proc/{p}/ns/mnt") == space:
                            pids.append(p)
                    except OSError:
                        pass
            seen = set()
            for pid, name, what, path in holders(VOLUME, pids, maps=self.ticks % 10 == 0):
                key = (name, what, path)
                seen.add(key)
                self.open.setdefault(key, at)
            for key in [k for k in self.open if k not in seen and (k[1] != "map" or self.ticks % 10 == 0)]:
                self.closed.append((self.open.pop(key), at, *key))
            self.ticks += 1
            took = time.time() - at
            self.slowest = max(self.slowest, took)
            time.sleep(max(0.02, 0.1 - took))

    def long(self, since: float, least: float = 1.0) -> list:
        """[seconds, program, path] of what was open for longer than that, longest first."""
        now, best = time.time(), collections.defaultdict(float)
        for a, b, name, what, path in [*self.closed, *((a, now, *k) for k, a in self.open.items())]:
            if b >= since and b - a >= least:
                key = (name, what.split()[0], path)
                best[key] = max(best[key], b - a)
        return sorted(((round(s, 1), *k) for k, s in best.items()), reverse=True)


class Eject(Bench):
    hooked = False

    def tell(self, what: str) -> None:
        subprocess.run(["nsenter", "-t", str(twin.init_pid_of(SIDE)), "-m", "-n", "-p", "--", "curl", "-sf", f"http://127.0.0.1:{PORT}/{what}?{VOLUME}"], check=True)

    def said(self, since: float = 0.0) -> list[dict]:
        """What the drive service did."""
        out = []
        for line in (twin.WORK / "drives.log").read_text(errors="replace").splitlines():
            if line.startswith("{"):
                d = json.loads(line)
                if d["t"] >= since:
                    out.append(d)
        return out

    def state(self) -> dict:
        return twin.evj(SIDE, STATE)

    def mounted(self) -> bool:
        return any(line.split()[4].endswith(f"/{SIDE}/root/media/{VOLUME}") for line in self.in_ns("cat", "/proc/self/mountinfo").stdout.splitlines())

    def make_card(self) -> Path:
        """demo: the official library every unit has (13 analysed songs in M4A, with their Stems and covers), on a card of its own.
        kinds: one song of each kind of file, not analysed yet. rekordbox: the same songs as an export of rekordbox."""
        kind = self.args.card
        image = twin.WORK / "drives" / f"{VOLUME}.img"
        pristine = twin.WORK / "drives" / f"{kind}-{self.args.fs}.pristine"
        image.parent.mkdir(exist_ok=True)
        if not pristine.is_file():
            content, mnt = twin.WORK / "content", twin.WORK / "fill"
            shutil.rmtree(content, ignore_errors=True)
            if kind != "demo":
                rb_stick.write_stick(content, [rb_stick.Spec(n, codec, bpm=120 + i, seconds=self.args.seconds) for i, (n, codec) in enumerate(SONGS)], "device")
            made = pristine.with_suffix(".new")
            made.unlink(missing_ok=True)
            subprocess.run(["truncate", "-s", "1G", str(made)], check=True)
            subprocess.run([*{"vfat": ["mkfs.vfat", "-F", "32", "-n"], "exfat": ["mkfs.exfat", "-L"]}[self.args.fs], VOLUME, str(made)], check=True, stdout=subprocess.DEVNULL)
            mnt.mkdir(exist_ok=True)
            subprocess.run(["mount", "-o", "loop" + (",utf8=1" if self.args.fs == "vfat" else ""), str(made), str(mnt)], check=True)
            try:
                shutil.copytree(twin.WORK / "base/ro/usr/Engine/Content/DemoDevice" if kind == "demo" else content, mnt, dirs_exist_ok=True, copy_function=shutil.copyfile)
                if kind == "kinds":
                    bridge = twin.WORK / "bin/rb-bridge"
                    if not bridge.exists():
                        bridge.symlink_to("enginex-suite")
                    r = subprocess.run([str(bridge), "--mount-path", str(mnt)], capture_output=True, text=True, env={**os.environ, "ENGINEX_HOOK_REMAINING_MS": "17000"})
                    assert (mnt / "Engine Library/Database2/m.db").is_file(), r.stdout[-600:] + r.stderr[-600:]
                    shutil.rmtree(mnt / "PIONEER")
                    for f in (mnt / "Engine Library/Database2").glob(".rb-bridge*"):
                        f.unlink()
            finally:
                subprocess.run(["umount", str(mnt)], check=True)
            made.rename(pristine)
        subprocess.run(["cp", "--sparse=always", str(pristine), str(image)], check=True)
        (image.parent / "card").write_text(pristine.name)
        return image

    def songs_of_card(self) -> list[tuple[str, str]]:
        """(title, path on the card)"""
        if self.args.card != "demo":
            return [(n, f"Contents/Matrix/{n}.{codec}") for n, codec in SONGS]
        with closing(sqlite3.connect(f"file:{twin.WORK}/base/ro/usr/Engine/Content/DemoDevice/Engine Library/Database2/m.db?mode=ro&immutable=1", uri=True)) as db:
            return [(t, p.removeprefix("../")) for t, p in db.execute("SELECT title, path FROM Track ORDER BY id")]

    def service(self, image: Path) -> None:
        root, tmp = twin.WORK / SIDE / "root", twin.WORK / SIDE / "tmp"
        hook = Path(self.args.mount_hook) if self.args.mount_hook else twin.WORK / "bin/edisksd-hook.so"
        if not hook.is_file():
            twin.sh(f'cd "{self.build[0]}" && {"CROSS= " if twin.ARM64 else ""}OUT="{hook}" sh tools/edisksd-hook/build.sh')
        shutil.copy2(hook, tmp / "edisksd-hook.so")
        shutil.copy2(twin.WORK / "bin/enginex-suite", tmp / "suite")
        self.in_ns("rm", "-rf", str(root / "run/enginex-hfs-views"))
        self.in_ns("cp", "-f", str(tmp / "suite"), str(root / "usr/local/bin/enginex-suite"))
        self.in_ns("mount", "--bind", str(tmp / "suite"), str(root / "usr/local/bin/rb-bridge"))
        log = twin.WORK / "drives.log"
        subprocess.Popen(["nsenter", "-t", str(twin.init_pid_of(SIDE)), "-m", "-n", "-p", "--", sys.executable, str(Path(__file__).resolve()), "--drive-service",
                          str(root), str(PORT), self.args.fs, str(image)], stdout=log.open("w"), stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL)
        wait_for(lambda: "ready" in log.read_text(), timeout=20, label="the drive service")

    def up(self) -> None:
        reuse = self.args.reuse
        twin.cmd_down(argparse.Namespace(clean=False), quiet=True)
        twin.ensure_base_artifacts(*self.build, build_suite=not reuse, build_packs=not reuse, build_hook=not reuse)
        twin.setup_network()
        twin.write_instance_configs(SIDE, "auto", *self.build)
        twin.start_namespace_holder(SIDE, self.build[0])
        self.service(self.make_card())
        start_side_custom(SIDE, self.build[0], extra_env=self.args.engine_env)
        wait_ui_pack_ready(SIDE, evj_fn=console_ready if twin.GEN2 else None)

    # --- what a DJ does ---------------------------------------------------------------------------------------------

    def plug(self) -> None:
        if self.mounted() and not any(VOLUME in json.dumps(x) for x in list_sources(SIDE)):  # an Eject that failed: Engine has let go of the drive for good
            self.unload()
            self.tell("pull")
            wait_for(lambda: not self.mounted(), timeout=20, label="the card is out")
            time.sleep(1.0)
        if not self.mounted():
            self.tell("pull")
            time.sleep(0.4)
            self.tell("plug")
        wait_for(self.mounted, timeout=40, interval=0.2, label="the card is in")
        self.select(VOLUME, len(self.songs))

    def load(self, song: int, deck: int, wait: bool = True) -> None:  # noqa: the bench's own, not Bench.load
        title, path = self.songs[song]
        same = lambda v: squeeze(v.partition(":")[2]) == squeeze(title[:40])  # noqa: E731 (the list's texts come cut at 40 letters)
        shown = wait_for(lambda: (b := browse_rows(SIDE)) and any(same(v) for r in b["rows"] for v in r["vals"]) and b, timeout=15, label=f"the song {title}")
        at = next(r["i"] for r in shown["rows"] if any(same(v) for v in r["vals"]))
        twin.ev(SIDE, f"root.rtTr('/Engine/Deck{deck}/Play').state = false; root.rtTr('/GUI/ShowBrowseView').state = true; "
                      f"root.rtTr('/Client/Librarian/{shown['who']}/CurrentIndex').unnormalized = {at}; 'at'")
        time.sleep(0.15)
        twin.ev(SIDE, f"root.rtPress('/Client/Librarian/LoadToDeck{deck}'); 'load'")
        if wait:
            wait_for(lambda: (d := self.state()["decks"][deck - 1])[0] and squeeze(d[4]) == squeeze(Path(path).name), timeout=30, interval=0.2, label=f"{title} on deck {deck}")

    def copied(self, song: int) -> None:
        """Engine's own copy of the song on the unit is whole."""
        path = self.songs[song][1]
        name = Path(path).name
        folder = twin.WORK / SIDE / "data/inMusicTempFiles"
        size = self.sizes.get(name)
        if size is None:
            size = self.sizes[name] = int(self.in_ns("stat", "-c", "%s", str(twin.WORK / SIDE / "root/media" / VOLUME / path)).stdout)
        wait_for(lambda: any(f.stat().st_size == size for f in folder.iterdir() if f.name.partition("_")[2] == name), timeout=30, interval=0.2, label=f"the copy of {name}")

    def play(self, deck: int, on: bool = True) -> None:
        twin.ev(SIDE, f"root.rtTr('/Engine/Deck{deck}/Play').state = {'true' if on else 'false'}; 'play'")

    def unload(self) -> None:
        for n in (1, 2):
            twin.ev(SIDE, f"root.rtTr('/Engine/Deck{n}/Play').state = false; root.rtPress('/Engine/Deck{n}/Unload'); 'out'")
        time.sleep(1.0)

    def eject(self, limit: float = 42.0) -> dict:
        """The eject button, and "Eject anyway" when Engine asks."""
        got = {"asked": 0}
        t0 = time.time()
        twin.ev(SIDE, f"Planck.librarianController.devicesController.ejectDevice('/media/{VOLUME}'); 'eject'")
        pressed = t0
        while time.time() < pressed + limit:
            if not self.mounted():
                break
            s = self.state()
            if s["failed"]:
                got["failed"] = True
                twin.ev(SIDE, "root.rtPress('/Client/Librarian/DevicesController/CancelEjection'); 'ok'")
                break
            if s["blocker"] and s["going"] and got["asked"] < 3 and time.time() > pressed + (0 if not got["asked"] else 3):
                got["blocker"] = s["blocker"]
                got["asked"] += 1
                pressed = time.time()
                twin.ev(SIDE, "root.rtTr('/Client/Librarian/DevicesController/ForceEjection').state = true; 'anyway'")
            time.sleep(0.1)
        tries = [d for d in self.said(t0) if d["did"] == "unmount"]
        got["went"] = not self.mounted()
        got["s"] = round((tries[-1]["t"] if tries else time.time()) - pressed, 2)
        got["refused"] = sum(1 for d in tries if d["rc"])
        held = collections.Counter()
        for d in tries:
            for _, name, what, path in (d["after"] if d["rc"] else []):
                held[f"{name} {what.split()[0]} {path}"] += 1
        got["held"] = dict(held.most_common(12))
        got["said"] = sorted({re.sub(r"^.*?/bin/umount: ", "", ln)[:300] for d in tries if d["rc"] for ln in d["said"].splitlines()})[:6]
        time.sleep(1.2)
        a = self.state()["decks"]
        time.sleep(1.0)
        got["decks"] = [["empty", "loaded", "stuck", "plays"][x[0] + 2 * x[1] if not x[1] or y[3] == x[3] else 3] if x[0] else "empty" for x, y in zip(a, self.state()["decks"])][:2]
        return got

    # --- the states -------------------------------------------------------------------------------------------------

    def ready_two(self, i: int, copies: bool = True) -> tuple[int, int]:
        a, b = i * 2 % len(self.songs), (i * 2 + 1) % len(self.songs)
        for deck, song in ((1, a), (2, b)):
            self.load(song, deck)
        if copies:
            for song in (a, b):
                self.copied(song)
        return a, b

    def in_idle(self, i):
        self.unload()

    def in_paused(self, i):
        self.ready_two(i)
        time.sleep(1.5)

    def in_playing(self, i):
        self.ready_two(i)
        self.play(1)
        self.play(2)
        time.sleep(3)

    def in_one(self, i):
        """One song at a time, by its kind of file."""
        self.unload()
        song = i % len(self.songs)
        self.load(song, 1)
        self.copied(song)
        self.play(1)
        time.sleep(3)

    def in_just(self, i):
        """Right after the loads: Engine is still copying and working on them."""
        self.ready_two(i, copies=False)
        self.play(1)

    def in_many(self, i):
        """An evening's worth of loads in short."""
        for k in range(self.args.loads):
            self.load((i + k) % len(self.songs), 1 + k % 2)
            self.play(1 + k % 2)
        time.sleep(4)

    def in_after(self, i):
        """What the reporter does when it did not go: songs played, unloaded, then ejected."""
        self.in_playing(i)
        self.unload()

    def run(self) -> int:
        self.build = twin.prepare_build_source(local=True)
        self.sizes: dict[str, int] = {}
        self.songs = self.songs_of_card() if self.args.attach else []
        if not self.args.attach:
            self.up()
            self.songs = self.songs_of_card()
            if self.args.up:
                print("UP", flush=True)
                return 0
        elif self.args.restart:
            self.tell("pull")
            self.stop()
            start_side_custom(SIDE, self.build[0], extra_env=self.args.engine_env)
            wait_ui_pack_ready(SIDE, evj_fn=console_ready if twin.GEN2 else None)
        if self.args.attach and ((twin.WORK / "drives/card").read_text() != f"{self.args.card}-{self.args.fs}.pristine" or self.args.fresh):
            self.tell("pull")
            wait_for(lambda: not self.mounted(), timeout=20, label="the card is out")
            self.make_card()
        sampler = Sampler()
        sampler.start()
        results = []
        for state in self.args.states.split(","):
            for i in range(self.args.times):
                since = time.time()
                try:
                    self.plug()
                    getattr(self, "in_" + state)(i + self.args.first)
                    got = self.eject()
                except (AssertionError, TimeoutError, RuntimeError) as e:
                    got = {"went": False, "error": f"{type(e).__name__}: {str(e)[:500]}"}
                got = {"state": state, "n": i, **got, "long": [x for x in sampler.long(since) if x[1] != "?"][:14]}
                results.append(got)
                print(json.dumps(got, ensure_ascii=False), flush=True)
        sampler.stop = True
        out = twin.WORK / "out"
        out.mkdir(exist_ok=True)
        (out / f"eject-{int(time.time())}.json").write_text(json.dumps(results, indent=1, ensure_ascii=False))
        bad = 0
        for state in self.args.states.split(","):
            rows = [r for r in results if r["state"] == state]
            wrong = [r for r in rows if not r["went"] or r.get("s", 99) > self.args.limit]
            bad += len(wrong)
            times = sorted(r["s"] for r in rows if "s" in r)
            print(f"{'FAIL' if wrong else 'PASS'} {state}: {len(rows) - len(wrong)} of {len(rows)} went within {self.args.limit} s; seconds {times}; "
                  f"refused {[r.get('refused') for r in rows]}; decks after {[r.get('decks') for r in rows]}", flush=True)
        print(f"sampler: {sampler.ticks} looks, slowest {sampler.slowest * 1000:.0f} ms", flush=True)
        return 1 if bad else 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--states", default="idle,paused,playing,just,after")
    ap.add_argument("--times", type=int, default=2)
    ap.add_argument("--first", type=int, default=0, help="the round to begin with (which songs)")
    ap.add_argument("--loads", type=int, default=30)
    ap.add_argument("--limit", type=float, default=6.0)
    ap.add_argument("--seconds", type=float, default=150.0, help="length of the songs")
    ap.add_argument("--fs", default="exfat", choices=("exfat", "vfat"))
    ap.add_argument("--card", default="demo", choices=("demo", "kinds", "rekordbox"), help="what is on the card (make_card)")
    ap.add_argument("--fresh", action="store_true", help="with --attach: a new copy of the card")
    ap.add_argument("--mount-hook", default="", help="a built mount hook to use instead of this tree's")
    ap.add_argument("--engine-env", default="")
    ap.add_argument("--up", action="store_true")
    ap.add_argument("--attach", action="store_true")
    ap.add_argument("--restart", action="store_true", help="with --attach: Engine and stream-sync start again, with the hook that lies in the overlay now")
    ap.add_argument("--reuse", action="store_true", help="take what an earlier run of this work directory built")
    args = ap.parse_args()
    assert os.environ.get("SHADOW_TWIN_WORK"), "set a fresh SHADOW_TWIN_WORK"
    b = Eject(args)
    keep = args.attach or args.up
    try:
        return b.run()
    finally:
        out = twin.WORK / "out"
        out.mkdir(exist_ok=True)
        for f in (twin.WORK / "drives.log", *(twin.WORK / SIDE / "logs" / n for n in ("engine.log", "stream-sync.log"))):
            if f.is_file():
                shutil.copy2(f, out / f.name)
        if not keep:
            twin.cmd_down(argparse.Namespace(clean=False, purge=False))


if __name__ == "__main__":
    sys.exit(main())
