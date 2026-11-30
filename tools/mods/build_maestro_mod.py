#!/usr/bin/env python3
"""Build the Maestro build of DMX Studio as its own Mod: id maestro-dmx-studio.

It shares the DMX Studio source but never its id, folder, panel port or update path, so
the official DMX Studio can neither replace it nor collide with it on a deck. On its first
start the helper takes over the settings saved under the old shared id (dmx-studio).

    python3 tools/mods/build_maestro_mod.py --version 2.0.0 --out maestro-dmx-studio.tar.gz \
        [--track-plan demo.json=/path/demo.live-plan.json] [--autostart]
"""
import argparse
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import build_official_mods as b  # noqa: E402

MOD_ID = "maestro-dmx-studio"
SOURCE_ID = "dmx-studio"
NAME = "Maestro DMX Studio"
DESCRIPTION = ("MaestroDMX show selection from the decks: lighting tags, deck clock, "
               "Xone faders, cue feedback and per-group brightness.")
# Matches the helper's port table (docs/mods/src/helper/main.go).
OFFICIAL_PORT, MAESTRO_PORT = 17834, 17841
PACKAGE = "github.com/Cd1s/EngineX-OS/docs/mods/src/dmx-studio"


def build_helpers(out, autostart):
    """b.build_helpers, plus the link-time default that arms OSC when the helper starts."""
    flags = "-s -w -buildid="
    if autostart:
        flags += f" -X {PACKAGE}.defaultMaestroAutoStart=on"
    helpers = {}
    for arch, env in b.HELPERS.items():
        target = out / f"enginex-mod-helper-{arch}"
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", f"-ldflags={flags}",
                        "-o", str(target), "./docs/mods/src/helper"], cwd=b.ROOT, check=True,
                       env=dict(os.environ, CGO_ENABLED="0", GOOS="linux", GOFLAGS="", **env))
        helpers[arch] = target.read_bytes()
    return helpers


def maestro_files(version, helpers, plans=(), homepage="https://github.com/syntrociety/EngineX-OS", shared_id=False):
    """shared_id: keep the id, folder and port of DMX Studio (dmx-studio, 17834), for decks whose
    UI pack only opens the MaestroDMX tab for that id. A higher version upgrades it in place."""
    mod_id = SOURCE_ID if shared_id else MOD_ID
    source = next(m for m in b.MODS if m["id"] == SOURCE_ID)
    files = b.package_files(source, helpers)
    manifest = json.loads(files["mod.json"])
    manifest.update(id=mod_id, version=version, name=NAME, description=DESCRIPTION, official=False,
                    homepage=homepage, author="syntrociety / EngineX DMX Studio contributors",
                    qmlFiles={src: f"EngineXMods/{mod_id}/{src}" for src in manifest["qmlFiles"]})
    files["mod.json"] = b.json_bytes(manifest)
    files["start.sh"] = (b.SRC / "start.sh").read_bytes().replace(b"@MOD_ID@", mod_id.encode())
    # A screen file left out of the package makes the deck fall back to the earlier panel.
    missing = sorted(q.name for q in (b.SRC / SOURCE_ID).glob("*.qml") if q.name not in manifest["qmlFiles"])
    if missing:
        raise SystemExit(f"QML files not packaged (add them to EXTRA_QML in build_official_mods.py): {missing}")
    # Every screen that talks to the helper (the native panel and the earlier one) uses this port.
    old, port = f"127.0.0.1:{OFFICIAL_PORT}/".encode(), f"127.0.0.1:{MAESTRO_PORT}/".encode()
    talking = [name for name in manifest["qmlFiles"] if old in files[name]]
    if "Panel.qml" not in talking or "LegacyPanel.qml" not in talking:
        raise SystemExit(f"expected the helper URL on port {OFFICIAL_PORT} in Panel.qml and LegacyPanel.qml, found it in {talking}")
    for name in talking if not shared_id else []:
        files[name] = files[name].replace(old, port)
    for name, path in plans:
        data = Path(path).read_bytes()
        json.loads(data)
        files[f"track-plans/{name}"] = data
    b.validate(files)
    return files


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--version", required=True, help="numeric, e.g. 2.0.0 (a newer one upgrades in place)")
    ap.add_argument("--out", type=Path, required=True)
    ap.add_argument("--track-plan", action="append", default=[], metavar="NAME=PATH",
                    help="bundle a track plan as track-plans/NAME")
    ap.add_argument("--autostart", action="store_true", help="arm OSC when the helper starts (a saved setting wins)")
    ap.add_argument("--homepage", default="https://github.com/syntrociety/EngineX-OS")
    ap.add_argument("--shared-id", action="store_true",
                    help="build under the id dmx-studio, for decks whose UI pack only knows that id")
    args = ap.parse_args()
    if not all(part.isdigit() for part in args.version.split(".")):
        raise SystemExit("--version must be numeric dot-separated, e.g. 2.0.0")
    plans = []
    for spec in args.track_plan:
        name, sep, path = spec.partition("=")
        if not sep or not name.endswith(".json") or "/" in name:
            raise SystemExit(f"--track-plan expects NAME.json=PATH, got {spec!r}")
        plans.append((name, path))
    with tempfile.TemporaryDirectory() as tmp:
        helpers = build_helpers(Path(tmp), args.autostart)
    files = maestro_files(args.version, helpers, plans, args.homepage, args.shared_id)
    blob = b.archive(files)
    args.out.write_bytes(blob)
    import hashlib
    print(f"{json.loads(files['mod.json'])['id']} {args.version}: {len(files)} files, {len(blob)} bytes, sha256={hashlib.sha256(blob).hexdigest()}")


if __name__ == "__main__":
    main()
