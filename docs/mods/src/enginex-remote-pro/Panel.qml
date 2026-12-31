import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: panel
    anchors.fill: parent
    z: 999
    color: "#CC090E12"
    visible: false

    property var bridge: null
    property string deckIp: "..."
    property string modVersion: "1.0.0"
    property bool autoMixOn: false
    property int autoMixBars: 4
    property string statusLine: "Esperando conexión del móvil..."
    property var queueItems: []
    property int connectedClients: 0
    property bool screenLocked: false

    function show() {
        visible = true
        refresh()
    }
    function hide() { visible = false }

    function postAction(path, bodyObj) {
        const x = new XMLHttpRequest()
        x.open("POST", "http://127.0.0.1:17910" + path)
        x.setRequestHeader("Content-Type", "application/json")
        x.onreadystatechange = function() {
            if (x.readyState === 4) refresh()
        }
        x.send(JSON.stringify(bodyObj || {}))
    }

    function refresh() {
        const x = new XMLHttpRequest()
        x.open("GET", "http://127.0.0.1:17910/internal/panel")
        x.onreadystatechange = function() {
            if (x.readyState !== 4 || x.status !== 200) return
            try {
                const d = JSON.parse(x.responseText)
                panel.deckIp = d.ip || "127.0.0.1"
                panel.autoMixOn = !!(d.autoMix && d.autoMix.enabled)
                panel.autoMixBars = (d.autoMix && d.autoMix.bars) || 4
                panel.statusLine = (d.autoMix && d.autoMix.statusText) || "Listo"
                panel.queueItems = Array.isArray(d.queue) ? d.queue : []
                panel.connectedClients = d.clients || 0
                panel.screenLocked = !!(d.screenLock && d.screenLock.locked)
            } catch (e) {}
        }
        x.send()
    }

    Timer {
        interval: 1500
        repeat: true
        running: panel.visible
        onTriggered: panel.refresh()
    }

    MouseArea { anchors.fill: parent; onClicked: panel.hide() }

    Rectangle {
        width: Math.min(parent.width - 80, 820)
        height: Math.min(parent.height - 60, 560)
        anchors.centerIn: parent
        radius: 20
        color: "#0E161B"
        border.color: "#2AA694"
        border.width: 2

        MouseArea { anchors.fill: parent }

        ColumnLayout {
            anchors.fill: parent
            anchors.margins: 24
            spacing: 16

            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    spacing: 2
                    Text {
                        text: "EngineX Remote Pro"
                        color: "#FFFFFF"
                        font.pixelSize: 28
                        font.bold: true
                    }
                    Text {
                        text: "App Android: " + panel.deckIp + ":17910  ·  Móviles: " + panel.connectedClients
                        color: "#94B2BC"
                        font.pixelSize: 16
                    }
                }
                Item { Layout.fillWidth: true }
                Rectangle {
                    width: 176; height: 42; radius: 12
                    color: panel.screenLocked ? "#EF4444" : "#E9A626"
                    Text {
                        anchors.centerIn: parent
                        text: panel.screenLocked ? "Desbloquear" : "Bloquear pantalla"
                        color: "#091014"; font.pixelSize: 15; font.bold: true
                    }
                    MouseArea {
                        anchors.fill: parent
                        onClicked: {
                            panel.postAction("/internal/panel/screen-lock", { locked: !panel.screenLocked })
                            if (!panel.screenLocked) panel.hide()
                        }
                    }
                }
                Rectangle {
                    width: 44; height: 44; radius: 22
                    color: "#1B2931"
                    Text { anchors.centerIn: parent; text: "✕"; color: "#FFFFFF"; font.pixelSize: 20; font.bold: true }
                    MouseArea { anchors.fill: parent; onClicked: panel.hide() }
                }
            }

            Rectangle {
                Layout.fillWidth: true
                height: 76
                radius: 14
                color: "#142027"
                border.color: panel.autoMixOn ? "#2AA694" : "#253640"
                border.width: 1

                RowLayout {
                    anchors.fill: parent
                    anchors.margins: 14
                    spacing: 12

                    ColumnLayout {
                        Layout.fillWidth: true
                        spacing: 2
                        Text {
                            text: panel.autoMixOn ? ("AutoMix Cola ACTIVO · " + panel.autoMixBars + " compases") : "AutoMix Cola en pausa"
                            color: panel.autoMixOn ? "#38D9C0" : "#E2E8F0"
                            font.pixelSize: 18
                            font.bold: true
                        }
                        Text {
                            text: panel.statusLine
                            color: "#94B2BC"
                            font.pixelSize: 14
                            elide: Text.ElideRight
                            Layout.fillWidth: true
                        }
                    }

                    Rectangle {
                        width: 145; height: 46; radius: 12
                        color: panel.autoMixOn ? "#D97706" : "#2AA694"
                        Text {
                            anchors.centerIn: parent
                            text: panel.autoMixOn ? "Pausar" : "Activar"
                            color: "#091014"; font.pixelSize: 16; font.bold: true
                        }
                        MouseArea {
                            anchors.fill: parent
                            onClicked: panel.postAction("/internal/panel/automix", { enabled: !panel.autoMixOn })
                        }
                    }

                    Rectangle {
                        width: 155; height: 46; radius: 12
                        color: "#00B4D8"
                        Text {
                            anchors.centerIn: parent
                            text: "Mezclar ahora"
                            color: "#091014"; font.pixelSize: 16; font.bold: true
                        }
                        MouseArea {
                            anchors.fill: parent
                            onClicked: panel.postAction("/internal/panel/mix-now", {})
                        }
                    }
                }
            }

            Text {
                text: "Próximas en cola (" + panel.queueItems.length + ")"
                color: "#E9A626"
                font.pixelSize: 17
                font.bold: true
            }

            ListView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                spacing: 8
                model: panel.queueItems

                delegate: Rectangle {
                    width: ListView.view.width
                    height: 54
                    radius: 10
                    color: "#162229"
                    RowLayout {
                        anchors.fill: parent
                        anchors.margins: 10
                        spacing: 12
                        Text {
                            text: (index + 1) + "."
                            color: "#64748B"
                            font.pixelSize: 16
                            font.bold: true
                            Layout.preferredWidth: 28
                        }
                        ColumnLayout {
                            Layout.fillWidth: true
                            spacing: 1
                            Text {
                                text: modelData.title || "Sin título"
                                color: "#FFFFFF"
                                font.pixelSize: 16
                                font.bold: true
                                elide: Text.ElideRight
                                Layout.fillWidth: true
                            }
                            Text {
                                text: (modelData.artist || "") + "  ·  " + (modelData.source || "USB")
                                color: "#94B2BC"
                                font.pixelSize: 13
                                elide: Text.ElideRight
                                Layout.fillWidth: true
                            }
                        }
                        Text {
                            text: modelData.status || "en cola"
                            color: modelData.status === "ready" || modelData.status === "loaded" ? "#38D9C0" : "#E9A626"
                            font.pixelSize: 13
                            font.bold: true
                        }
                    }
                }
            }
        }
    }
}
