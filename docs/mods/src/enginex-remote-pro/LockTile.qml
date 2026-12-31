import QtQuick
import QtQuick.Controls
import UIKit.Style

// 1-Tap Control Center tile to lock the Denon Prime 4 screen (adapts to Day/Night mode!).
Rectangle {
    id: lockTile
    objectName: "EngineXRemotePro_LockTile"
    radius: 16

    readonly property color hostSurface: Style.surface01Color
    readonly property bool isLight: (typeof Style.Theme !== "undefined" && Style.theme === Style.Theme.Light) ||
        (0.2126 * hostSurface.r + 0.7152 * hostSurface.g + 0.0722 * hostSurface.b > 0.5)
    readonly property color accentCol: isLight ? "#00A352" : Style.active01Color

    color: tapArea.pressed ? Style.surface04Color : Style.surface02Color
    border.width: 1.5
    border.color: tapArea.pressed ? accentCol : Style.surface04Color

    onIsLightChanged: tileLockCanvas.requestPaint()

    function triggerLock() {
        const x = new XMLHttpRequest()
        x.open("POST", "http://127.0.0.1:17910/internal/panel/screen-lock")
        x.setRequestHeader("Content-Type", "application/json")
        x.send(JSON.stringify({ locked: true }))

        const layers = [typeof root !== "undefined" && root ? root.Overlay.overlay : null, lockTile.Overlay ? lockTile.Overlay.overlay : null]
        for (let k = 0; k < layers.length; k++) {
            const l = layers[k]
            if (!l || !l.children) continue
            for (let i = 0; i < l.children.length; i++) {
                const ch = l.children[i]
                if (ch && ch.objectName === "EngineXRemotePro_Bridge" && typeof ch.lockNow === "function") {
                    ch.lockNow()
                    return
                }
            }
        }
    }

    Column {
        anchors.centerIn: parent
        width: parent.width - 16
        spacing: 5

        Canvas {
            id: tileLockCanvas
            anchors.horizontalCenter: parent.horizontalCenter
            width: 30
            height: 30
            antialiasing: true
            onPaint: {
                var ctx = getContext("2d")
                ctx.clearRect(0, 0, width, height)
                var col = String(lockTile.accentCol)
                var bg = String(Style.surface02Color)
                var cx = width / 2

                ctx.beginPath()
                ctx.strokeStyle = col
                ctx.lineWidth = 2.4
                ctx.lineCap = "round"
                ctx.moveTo(cx - 5.5, 13)
                ctx.lineTo(cx - 5.5, 9.5)
                ctx.arc(cx, 9.5, 5.5, Math.PI, 0, false)
                ctx.lineTo(cx + 5.5, 13)
                ctx.stroke()

                var bx = cx - 9, by = 12.5, bw = 18, bh = 14, br = 4
                ctx.beginPath()
                ctx.moveTo(bx + br, by)
                ctx.lineTo(bx + bw - br, by)
                ctx.quadraticCurveTo(bx + bw, by, bx + bw, by + br)
                ctx.lineTo(bx + bw, by + bh - br)
                ctx.quadraticCurveTo(bx + bw, by + bh, bx + bw - br, by + bh)
                ctx.lineTo(bx + br, by + bh)
                ctx.quadraticCurveTo(bx, by + bh, bx, by + bh - br)
                ctx.lineTo(bx, by + br)
                ctx.quadraticCurveTo(bx, by, bx + br, by)
                ctx.closePath()
                ctx.fillStyle = col
                ctx.fill()

                ctx.beginPath()
                ctx.fillStyle = bg
                ctx.arc(cx, by + 6, 1.9, 0, Math.PI * 2)
                ctx.fill()
                ctx.beginPath()
                ctx.strokeStyle = bg
                ctx.lineWidth = 1.8
                ctx.lineCap = "round"
                ctx.moveTo(cx, by + 7)
                ctx.lineTo(cx, by + 10.5)
                ctx.stroke()
            }
            Component.onCompleted: requestPaint()
        }

        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: "Bloquear Pantalla"
            font: Style.fontH3
            color: Style.font01Color
            elide: Text.ElideRight
        }
    }

    MouseArea {
        id: tapArea
        anchors.fill: parent
        onClicked: lockTile.triggerLock()
    }
}
