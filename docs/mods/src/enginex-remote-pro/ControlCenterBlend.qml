import QtQuick
import QtQuick.Controls
import UIKit.Style
import Planck

Rectangle {
    id: background
    anchors.fill: parent
    z: ZValues.ControlCenter
    opacity: 0
    visible: opacity > 0
    color: Style.surface01Color

    PropertyAnimation {
        id: animation
        target: background
        properties: "opacity"
        from: 1
        to: 0
        easing.type: Easing.InQuint
    }

    Connections {
        target: PlanckGUI.views.controlCenter
        function onIsOpenChanged(isOpen) {
            if (isOpen) {
                animation.restart()
            }
        }
    }

    // EngineX Remote Pro: keep a single persistent RemoteBridge instance alive in Engine's
    // Overlay layer so live deck telemetry, remote control, and AutoMix queue run 24/7.
    property var remoteProBridge: null
    readonly property var remoteProLayer: background.Overlay.overlay
    onRemoteProLayerChanged: createRemoteProBridge()
    Component.onCompleted: createRemoteProBridge()
    Component.onDestruction: if (remoteProBridge) remoteProBridge.destroy()
    function createRemoteProBridge() {
        if (remoteProBridge || !remoteProLayer) return
        const c = Qt.createComponent("file:///data/enginex/ui/mods-overlay/EngineXMods/enginex-remote-pro/RemoteBridge.qml")
        if (c.status === Component.Ready) remoteProBridge = c.createObject(remoteProLayer)
        else console.warn("enginex-remote-pro: " + c.errorString())
    }
}
