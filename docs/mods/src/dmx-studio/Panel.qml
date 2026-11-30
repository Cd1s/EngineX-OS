import QtQuick 2.12

// MaestroDMX in the Control Center. Talks to the mod's helper, then shows the native page
// (Engine's own Settings parts, MaestroNative.qml); when those parts are unavailable it shows
// the earlier panel (LegacyPanel.qml), which polls the helper itself.
//
// The id is `panel`, never `root`: Engine's own Settings rows translate their text with
// root.scT(), which must reach the main screen's root, not this file.
Item {
    id: panel
    implicitWidth: 1024
    implicitHeight: 640

    property var state: ({})
    property string lastText: ""
    property string message: "DMX Studio is unavailable."
    property bool helperOnline: false
    property string actionError: ""
    property string toolsError: ""
    property bool followDeck: true
    property string clockText: "Beat: manual BPM"
    readonly property bool nativeReady: nativePage.status === Loader.Ready
    readonly property bool usingLegacy: legacyPage.status === Loader.Ready

    function explainError(value) {
        if (!value || typeof value.error !== "string" || !value.error)
            return "DMX Studio did not respond. Try again."
        if (value.error === "configure an output first")
            return "Add and apply an output under DMX Tools before starting DMX."
        return value.error
    }
    function formatClock(c) {
        if (!c) return "Beat: manual BPM"
        if (c.source === "deck") {
            var origin = c.sourceOrigin ? " (" + c.sourceOrigin + ")" : ""
            var st = c.playing ? "" : " (paused, holding)"
            var ph = c.phrase ? " · phrase " + c.phrase : ""
            return "Beat: Deck " + c.deck + origin + st + " · " + Number(c.bpm || 0).toFixed(1) + " BPM · beat " + (Math.floor(c.beat || 0) + 1) + ph
        }
        return "Beat: manual " + (c.bpm || 120) + " BPM" + (c.phrase ? " · phrase " + c.phrase : "")
    }
    function request(body) {
        var xhr = new XMLHttpRequest()
        xhr.open(body ? "POST" : "GET", "http://127.0.0.1:17834/" + (body ? "action" : "status"))
        if (body) xhr.setRequestHeader("Content-Type", "application/json")
        xhr.onreadystatechange = function() {
            if (xhr.readyState !== XMLHttpRequest.DONE) return
            var value = null
            try { value = JSON.parse(xhr.responseText) } catch (error) { }
            if (xhr.status !== 200 || !value) {
                if (!body) {
                    panel.helperOnline = false
                    panel.message = "DMX Studio is unavailable."
                } else if (body.action.indexOf("maestro") === 0) {
                    panel.actionError = panel.explainError(value)
                } else {
                    panel.toolsError = panel.explainError(value)
                }
                return
            }
            panel.helperOnline = true
            if (body && body.action.indexOf("maestro") === 0) panel.actionError = ""
            if (body && body.action.indexOf("maestro") !== 0) panel.toolsError = ""
            if (value.clock) {
                panel.clockText = panel.formatClock(value.clock)
                if (value.clock.followDeck !== undefined) panel.followDeck = !!value.clock.followDeck
            }
            if (!value.config) return
            if (xhr.responseText === panel.lastText) return
            panel.lastText = xhr.responseText
            panel.state = value
            panel.message = value.error || (value.running ? "Output live · 30 Hz" : "Output stopped")
        }
        xhr.send(body ? JSON.stringify(body) : "")
    }

    // The legacy panel polls on its own; this one polls only for the native page.
    Timer {
        interval: 500
        running: panel.visible && panel.nativeReady
        repeat: true
        triggeredOnStart: true
        onTriggered: panel.request(null)
    }

    Loader {
        id: nativePage
        objectName: "maestroNativeLoader"
        anchors.fill: parent
        source: "MaestroNative.qml"
        onLoaded: item.panel = panel
        onStatusChanged: if (status === Loader.Error) console.warn("MaestroDMX: Engine's Settings parts are unavailable, using the earlier panel")
    }
    Loader {
        id: legacyPage
        objectName: "maestroLegacyLoader"
        anchors.fill: parent
        active: nativePage.status === Loader.Error
        source: "LegacyPanel.qml"
    }
}
