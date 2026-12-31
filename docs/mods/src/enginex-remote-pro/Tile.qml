import QtQuick
import "qrc:/Skins/Embedded/Views/ControlCenter/Tabs/ControlCenter/Entries/Base"

CCButtonEntry {
    id: tile
    property bool activeQueue: false
    property int queueCount: 0
    property int clients: 0
    property bool screenLocked: false

    text: screenLocked
          ? "Cabina BLOQUEADA"
          : (activeQueue
              ? ("Remote · AutoMix (" + queueCount + ")")
              : (clients > 0 ? ("Remote Pro (" + clients + ")") : "Remote Pro"))
    icon.source: "qrc:/Skins/UIKit/Icons/Wifi.png"

    function refreshStatus() {
        const x = new XMLHttpRequest()
        x.open("GET", "http://127.0.0.1:17910/health")
        x.onreadystatechange = function() {
            if (x.readyState !== 4 || x.status !== 200) return
            try {
                const st = JSON.parse(x.responseText)
                tile.activeQueue = !!st.autoMixEnabled
                tile.queueCount = st.queueCount || 0
                tile.clients = st.clients || 0
                tile.screenLocked = !!st.screenLocked
            } catch (e) {}
        }
        x.send()
    }

    function findBridge() {
        const overlay = tile.Overlay ? tile.Overlay.overlay : null
        if (!overlay || !overlay.children) return null
        for (let i = 0; i < overlay.children.length; i++) {
            if (overlay.children[i] && overlay.children[i].objectName === "EngineXRemotePro_Bridge") {
                return overlay.children[i]
            }
        }
        return null
    }

    Component.onCompleted: refreshStatus()
    Timer {
        interval: 2500
        repeat: true
        running: tile.visible
        onTriggered: tile.refreshStatus()
    }

    onClicked: {
        const b = findBridge()
        if (b && typeof b.openPanel === "function") {
            b.openPanel()
        }
    }
}
