"""Exercise the shipped Qt 5 panels and native helper against a loopback deck clock.

The earlier panel runs as is. The native panel runs against stand-ins for Engine's Settings parts
(tools/mods/native-standins), served at Engine's own qrc paths, so its rows load as on a deck."""
import json
import os
import socket
import struct
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from PyQt5.QtGui import QGuiApplication
from PyQt5.QtQml import QQmlEngine, QQmlExpression
from PyQt5.QtQuick import QQuickItem, QQuickView
from PyQt5.QtCore import QObject, QResource, QUrl

sys.path.insert(0, str(Path(__file__).resolve().parent))
import qrc_pack  # noqa: E402

STANDINS = Path(__file__).resolve().parent / "native-standins"

class Clock(BaseHTTPRequestHandler):
    started = time.monotonic()

    def do_GET(self):
        elapsed = time.monotonic() - self.started
        deck = dict(deck=1, source="local", sourceId="local:1", master=True,
                    playing=True, bpm=240, beat=(elapsed * 4) % 4, positionMs=elapsed * 1000,
                    trackKey="test-usb-track", title="Testtrack", lightTag="warmup")
        peer = dict(deck=2, source="peer", sourceId="peer:2", playing=False, cue=True, bpm=128,
                    beat=0, trackKey="peer-usb-track", title="Volgende track", lightTag="peak")
        self.send_response(200)
        self.end_headers()
        self.wfile.write(json.dumps(dict(clockApi=True, decks=[deck, peer])).encode())

    def log_message(self, *unused):
        pass

class FakeMaestro(BaseHTTPRequestHandler):
    """Read-only MCP replies, so the panel can show Maestro's list and playback."""
    cue = lambda name, duration, laser: dict(name=name, duration=duration, params=[
        dict(zone=1, patternId="Beam", brightness=.3), dict(zone=3, patternId=laser, brightness=.6)])
    shows = [dict(id="amber", name="Amber", defaultDuration=60, cues=[cue("Gouden gloed", 45, "All Black")] * 8),
             dict(id="peak", name="Peak Time", defaultDuration=-1, cues=[cue("Peak", -1, "Party")] * 6)]
    groups = [dict(name="Motion", zone=1, enabled=True, fixtureId=["shark"]),
              dict(name="Wash", zone=2, enabled=True, fixtureId=["par1", "par2"]),
              dict(name="Laser", zone=3, enabled=True, fixtureId=["laser"])]
    dimmer = lambda value: dict(name="Dimmer", type="MASTER_DIMMER", staticValue=dict(value=value))
    fixtures = {"shark": [dimmer(60), dict(name="Red", type="RED")],
                "par1": [dimmer(255), dict(name="Red", type="RED")], "par2": [dimmer(255), dict(name="Red", type="RED")],
                "laser": [dict(name="Size X", type="DIMMER")]}

    def update(args):
        msg = json.loads(args["attr_json"])
        FakeMaestro.fixtures[msg["fixture_id"]][int(msg["index"])] = msg["attribute"]
        return msg["attribute"]

    def do_DELETE(self):
        self.send_response(200)
        self.end_headers()

    def do_POST(self):
        req = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        result = {}
        if req["method"] == "tools/call":
            name, args = req["params"]["name"], req["params"].get("arguments", {})
            value = {
                "get_show_list": lambda: dict(show=[dict(id=s["id"], name=s["name"]) for s in self.shows]),
                "get_fixture_groups": lambda: dict(fixtureGroup=self.groups),
                "get_fixture": lambda: dict(id=args["fixture_id"], attribute=self.fixtures[args["fixture_id"]]),
                "update_fixture_attribute": lambda: FakeMaestro.update(args),
                "get_active_stage": lambda: dict(id="stage", name="Panel check"),
                "export_stage": lambda: dict(stage=dict(id=args.get("stage_id"))),
                "get_playback_state": lambda: dict(mode="PATTERN_MODE_SHOW", status="PATTERN_STATUS_PLAYING",
                                                   showId="amber", playIndex=1, currentCue=dict(name="Gouden gloed")),
                "get_show": lambda: next(s for s in self.shows if s["id"] == args.get("show_id")),
            }[name]()
            result = dict(content=[dict(type="text", text=json.dumps(value))])
        body = json.dumps(dict(jsonrpc="2.0", id=req.get("id"), result=result)).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Mcp-Session-Id", "panel-check")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *unused):
        pass

def check_panel(tmp):
    app = QGuiApplication(sys.argv)
    with tarfile.open("maestro-dmx-studio.tar.gz") as archive:
        manifest = json.load(archive.extractfile("mod.json"))
        for name in list(manifest["qmlFiles"]) + ["bin/enginex-mod-helper-arm64"]:
            archive.extract(name, tmp, filter="data")
    # Its own id, folder and port: the official DMX Studio can sit next to it.
    assert manifest["id"] == "maestro-dmx-studio", manifest["id"]
    assert all(dst.startswith("EngineXMods/maestro-dmx-studio/") for dst in manifest["qmlFiles"].values()), manifest["qmlFiles"]
    for name in ("Panel.qml", "LegacyPanel.qml"):
        assert "127.0.0.1:17841/" in (tmp / name).read_text(), name
    clock = ThreadingHTTPServer(("127.0.0.1", 0), Clock)
    threading.Thread(target=clock.serve_forever, daemon=True).start()
    fake = ThreadingHTTPServer(("127.0.0.1", 0), FakeMaestro)
    threading.Thread(target=fake.serve_forever, daemon=True).start()
    binary = tmp / "bin/enginex-mod-helper-arm64"
    helper = subprocess.Popen([binary, "maestro-dmx-studio", "serve", tmp],
        env=dict(os.environ, ENGINEX_MOD_STATE=str(tmp), ENGINEX_WEBUI_URL="http://127.0.0.1:%d" % clock.server_port))
    try:
        subprocess.run([binary, "maestro-dmx-studio", "health", tmp], check=True)
        view = QQuickView()
        view.setSource(QUrl.fromLocalFile(str(tmp / "LegacyPanel.qml")))
        if view.status() != QQuickView.Ready:
            raise RuntimeError("\n".join(error.toString() for error in view.errors()))
        view.show()
        root = view.rootObject()
        def js(code):
            expr = QQmlExpression(QQmlEngine.contextForObject(root), root, code)
            result, unused = expr.evaluate()
            if expr.hasError():
                raise RuntimeError(expr.error().toString())
            return result
        def wait_until(condition, diagnostic):
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline:
                app.processEvents()
                if condition():
                    return
                time.sleep(.015)
            raise RuntimeError("Timeout: " + diagnostic())
        def wait_for(code):
            wait_until(lambda: js(code), lambda: code + " / " + str(js("JSON.stringify([root.message,root.actionError,root.state.maestro])")))
        wait_for("root.helperOnline && root.state.maestro.valid")
        assert js("maestroPane.visible && !root.showTools")
        js("maestroPane.toolsRequested()")
        wait_for("root.showTools && tabs.currentIndex === 1 && !maestroPane.visible")
        js("tabs.currentIndex = 0")
        wait_for("maestroPane.visible && !root.showTools")
        js("root.request({action:'start'})")
        wait_for("root.toolsError.indexOf('Fixtures & Output') >= 0")
        assert js("!root.actionError && !root.outputConfigured")
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as rx:
            rx.bind(("127.0.0.1", 0))
            rx.settimeout(1)
            js("maestroPane.openSettings(); maestroPane.configure(Object.assign({}, {host:'127.0.0.1',port:%d,mcpPort:%d,phrase:16,shows:{warmup:'Amber',peak:'Peak Time',oud:'Removed Show'}})); maestroPane.settingUp=false" % (rx.getsockname()[1], fake.server_port))
            wait_for("root.state.maestro.config.shows.warmup === 'Amber'")
            js("maestroPane.command({action:'maestroStart'})")
            wait_for("root.state.maestro.sent === 'Amber'")
            assert rx.recv(256) == b"/show/name\0\0,s\0\0Amber\0\0\0"
            assert rx.recv(256) == b"/show/play\0\0,\0\0\0"
            wait_for("root.state.maestro.catalog.reachable && root.state.maestro.catalog.shows.length === 2")
            assert js("maestroPane.playing.show === 'Amber' && maestroPane.playing.count === 8")
            assert js("maestroPane.showInfo('Amber').auto && maestroPane.showInfo('Amber').seconds === 360")
            assert js("maestroPane.showInfo('Peak Time').laser && !maestroPane.showInfo('Peak Time').auto")
            assert js("maestroPane.routeProblem('Removed Show') !== '' && maestroPane.routeProblem('Amber') === ''")
            assert js("root.state.maestro.config.leadMs === 300")
            assert js("maestroPane.energyRange(maestroPane.showInfo('Amber')) === '30' && maestroPane.energyRange(maestroPane.showInfo('Peak Time')) === '45'")
            assert js("maestroPane.playing.energy === 30")
            assert js("maestroPane.beatsLeft >= 1 && maestroPane.beatsLeft <= 16")
            assert js("maestroPane.energyColor(0).b > maestroPane.energyColor(0).r && maestroPane.energyColor(100).r > maestroPane.energyColor(100).b")
            js("maestroPane.dimSet(2, 70)")
            wait_for("maestroPane.dimGroups.length === 3 && maestroPane.dimGroups[1].percent === 70 && maestroPane.dimGroups[2].fixtures === 0")
            assert FakeMaestro.fixtures["par1"][0]["staticValue"]["value"] == 179
            assert FakeMaestro.fixtures["shark"][0]["staticValue"]["value"] == 60
            js("maestroPane.globalSet(80)")
            wait_for("root.state.maestro.dim.global === 80")
            assert rx.recv(256) == b"/global/brightness\0\0,f\0\0" + struct.pack(">f", 0.8)
            js("maestroPane.screen = 2; maestroPane.setShowInput('Peak Time')")
            badges = view.rootObject().findChild(QQuickItem, "assignmentBadges")
            actions = view.rootObject().findChild(QQuickItem, "assignmentActions")
            title = view.rootObject().findChild(QQuickItem, "assignmentTitle")
            wait_until(
                lambda: badges.isVisible() and badges.height() > 0
                and title.y() + title.height() < badges.y()
                and badges.y() + badges.height() <= actions.y(),
                lambda: "assignment layout (y, height): "
                + str([(item.y(), item.height()) for item in (title, badges, actions)]),
            )
            js("maestroPane.screen = 0")
            show = view.rootObject().findChild(QQuickItem, "showControl")
            details = view.rootObject().findChild(QQuickItem, "showDetails")
            footer = view.rootObject().findChild(QQuickItem, "showActions")
            wait_until(
                lambda: show.isVisible() and show.width() > 0
                and details.width() >= show.width() - 24
                and footer.width() == show.width(),
                lambda: "show control widths: " + str([item.width() for item in (show, details, footer)]),
            )
            for index, screen in enumerate(("show-control", "deck-mix", "tags", "brightness")):
                js("maestroPane.screen = %d" % index)
                app.processEvents()
                view.requestUpdate()
                for unused in range(6):
                    app.processEvents()
                    time.sleep(.02)
                assert view.grabWindow().save("maestro-" + screen + ".png")
            js("maestroPane.openSettings()")
            for unused in range(6):
                app.processEvents()
                time.sleep(.02)
            assert view.grabWindow().save("maestro-output.png")
            js("maestroPane.settingUp = false")
            js("maestroPane.command({action:'maestroStop'})")
            wait_for("!root.state.maestro.armed")
        view.close()
        check_native(app, tmp)
    finally:
        helper.terminate()
        helper.wait(timeout=5)
        clock.shutdown()
        clock.server_close()
        fake.shutdown()
        fake.server_close()

def check_native(app, tmp):
    """Panel.qml with Engine's Settings parts present loads the native page and drives the helper."""
    rcc = qrc_pack.from_directory(STANDINS / "qrc")
    assert QResource.registerResourceData(rcc), "stand-in resources not registered"
    view = QQuickView()
    view.engine().addImportPath(str(STANDINS / "imports"))
    view.resize(1280, 720)
    view.setSource(QUrl.fromLocalFile(str(tmp / "Panel.qml")))
    if view.status() != QQuickView.Ready:
        raise RuntimeError("\n".join(error.toString() for error in view.errors()))
    view.show()
    panel = view.rootObject()

    def js(code):
        expr = QQmlExpression(QQmlEngine.contextForObject(panel), panel, code)
        result, unused = expr.evaluate()
        if expr.hasError():
            raise RuntimeError(expr.error().toString())
        return result

    def wait_for(code):
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            app.processEvents()
            if js(code):
                return
            time.sleep(.015)
        raise RuntimeError("Timeout: " + code + " / " + str(js("JSON.stringify([panel.actionError, panel.toolsError, panel.state.maestro])")))

    def find(name):
        # Repeater rows have no QObject parent, so also walk the visual item tree.
        item = panel.findChild(QObject, name)
        stack = [panel]
        while item is None and stack:
            node = stack.pop()
            if node.objectName() == name:
                item = node
            stack.extend(node.childItems())
        assert item is not None, "no " + name
        return item

    def call(name, code):
        # Runs in the item's own QML context, as a tap on it would: emits its signal or calls its function.
        item = find(name)
        expr = QQmlExpression(QQmlEngine.contextForObject(item), item, code)
        expr.evaluate()
        if expr.hasError():
            raise RuntimeError(name + ": " + expr.error().toString())

    def tab(name):
        js("nativePage.item.tabView.selectTab(%s)" % json.dumps(name))
        for unused in range(6):
            app.processEvents()
            time.sleep(.02)

    wait_for("panel.nativeReady && panel.helperOnline && panel.state.maestro && panel.state.maestro.valid")
    assert js("!panel.usingLegacy"), "the earlier panel loaded instead of the native one"
    assert js("nativePage.item.tabView.tabs.count === 6")

    tab("DMX Tools")
    js("panel.request({action:'start'})")
    wait_for("panel.toolsError.indexOf('DMX Tools') >= 0")

    tab("Settings")
    call("maestroFaderMapping", "selected(1)")
    wait_for("(panel.state.maestro.config.deckCC || []).length === 4")
    call("maestroFaderMapping", "selected(0)")
    wait_for("!(panel.state.maestro.config.deckCC || []).length")
    call("maestroMidiOff", "chosen()")
    wait_for("!panel.state.maestro.config.device")

    tab("Tags")
    call("maestroTagInput", "setText('club')")
    wait_for("nativePage.item.model.shows.length === 2")
    call("maestroShowChoice_1", "chosen()")
    call("maestroSaveAssignment", "clicked()")
    wait_for("(panel.state.maestro.config.shows || {}).club === 'Peak Time'")

    tab("Show")
    call("maestroOscSwitch", "clicked()")
    wait_for("panel.state.maestro.armed")
    tab("Settings")
    assert find("maestroSettingsLocked").property("text"), "settings should say why they are locked while OSC runs"

    tab("Brightness")
    slider = find("maestroGlobalSlider")
    slider.setProperty("value", 60)
    call("maestroGlobalSlider", "sliderMoved()")
    wait_for("(panel.state.maestro.dim || {}).global === 60")

    for name in ("Show", "Decks", "Tags", "Brightness", "Settings", "DMX Tools"):
        tab(name)
        view.requestUpdate()
        for unused in range(6):
            app.processEvents()
            time.sleep(.02)
        assert view.grabWindow().save("maestro-native-" + name.lower().replace(" ", "-") + ".png")

    tab("Show")
    call("maestroOscSwitch", "clicked()")
    wait_for("!panel.state.maestro.armed")
    view.close()


with tempfile.TemporaryDirectory() as directory:
    check_panel(Path(directory))
