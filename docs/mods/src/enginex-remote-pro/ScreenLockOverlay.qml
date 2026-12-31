import QtQuick
import QtQuick.Layouts
import UIKit.Style

// EngineX Remote Pro — Authentic Denon Engine OS Booth Screen Lock (Day & Night Mode).
// - Adapts automatically to Engine OS Day Mode (Light) and Night Mode (Dark), plus OLED Dim Mode.
// - Crisp anti-aliased Canvas vector padlock + machined Denon Jog Platter LCD.
// - Reliable single-tap local PIN keypad (z: 20 / z: 30 above backdrop shield).
Item {
    id: lockRoot
    objectName: "EngineXRemotePro_ScreenLock"
    anchors.fill: parent
    z: 25000
    visible: locked

    property bool locked: false
    property bool dimMode: false
    property string customMessage: "Cabina bloqueada · Solo control autorizado"
    property string pinCode: "2468"
    property string deckIp: "192.168.0.15"

    property string nowPlayingTitle: ""
    property string nowPlayingArtist: ""
    property int nowPlayingDeck: 0
    property bool nowPlayingActive: false
    property real nowPlayingBpm: 0
    property real nowPlayingProgress: 0
    property string nowPlayingRem: ""
    property bool autoMixOn: false
    property string nextTrackLabel: ""
    property string clockText: ""

    property bool showPinPad: false
    property string enteredPin: ""
    property string pinError: ""
    property bool touchWarn: false
    property real platterAngle: 0

    signal unlockedLocally()

    // Automatic Engine OS Day Mode (Light) vs Night Mode (Dark) detection!
    readonly property color hostSurface: Style.surface01Color
    readonly property bool isLight: !dimMode && (
        (typeof Style.Theme !== "undefined" && Style.theme === Style.Theme.Light) ||
        (0.2126 * hostSurface.r + 0.7152 * hostSurface.g + 0.0722 * hostSurface.b > 0.5)
    )

    // Adaptive Denon Light / Dark / Dim palette
    readonly property color bgBackdrop:     dimMode ? "#FA040507" : (isLight ? "#F5ECF0F5" : "#F4080A0D")
    readonly property color barSurface:     dimMode ? "#07080A"   : (isLight ? "#FFFFFF"   : "#101318")
    readonly property color cardSurface:    dimMode ? "#0C0E12"   : (isLight ? "#F3F6FA"   : "#151921")
    readonly property color keySurface:     dimMode ? "#12151C"   : (isLight ? "#E6ECF4"   : "#1B2029")
    readonly property color keyPressed:     dimMode ? "#202633"   : (isLight ? "#CFD9E6"   : "#28303E")
    readonly property color lineColor:      dimMode ? "#1B1F27"   : (isLight ? "#CFD7E3"   : "#242A35")
    readonly property color textPrimary:    isLight ? "#0E131B"   : "#F4F7FA"
    readonly property color textSecondary:  isLight ? "#4E5B6E"   : "#8E99AA"
    readonly property color engineGreen:    isLight ? "#00A352"   : "#00E676"
    readonly property color alertRed:       isLight ? "#D92626"   : "#FF453A"
    readonly property color platterRimBg:   isLight ? "#DCE3ED"   : "#0E1116"
    readonly property color platterGroove:  isLight ? "#C1CBD9"   : "#1B2029"
    readonly property color platterLcdBg:   isLight ? "#FFFFFF"   : "#06080B"

    function deckAccentColor(d) {
        if (d === 1) return isLight ? "#006CE6" : "#0A84FF"
        if (d === 2) return engineGreen
        if (d === 3) return isLight ? "#3B4554" : "#E5E7EB"
        if (d === 4) return isLight ? "#D95D00" : "#FF7A00"
        return engineGreen
    }

    readonly property color activeRingColor: touchWarn ? alertRed : deckAccentColor(nowPlayingDeck)

    function updateClock() {
        const d = new Date()
        const hh = (d.getHours() < 10 ? "0" : "") + d.getHours()
        const mm = (d.getMinutes() < 10 ? "0" : "") + d.getMinutes()
        clockText = hh + ":" + mm
    }

    function flashTouchWarning() {
        touchWarn = true
        warnTimer.restart()
    }

    function openPinModal() {
        showPinPad = true
        enteredPin = ""
        pinError = ""
        pinIdleTimer.restart()
    }

    function closePinModal() {
        showPinPad = false
        enteredPin = ""
        pinError = ""
    }

    function pressDigit(digit) {
        pinIdleTimer.restart()
        pinError = ""
        if (enteredPin.length >= 4) return
        enteredPin = enteredPin + digit
        if (enteredPin.length === 4) {
            const expected = (pinCode && pinCode.length >= 4) ? pinCode : "2468"
            if (enteredPin === expected) {
                enteredPin = ""
                showPinPad = false
                locked = false
                unlockedLocally()
            } else {
                pinError = "PIN INCORRECTO"
                enteredPin = ""
            }
        }
    }

    function backspaceDigit() {
        pinIdleTimer.restart()
        pinError = ""
        if (enteredPin.length > 0) {
            enteredPin = enteredPin.substring(0, enteredPin.length - 1)
        }
    }

    onLockedChanged: {
        updateClock()
        closePinModal()
        touchWarn = false
        lockIconCanvas.requestPaint()
    }
    onIsLightChanged: lockIconCanvas.requestPaint()
    onTouchWarnChanged: lockIconCanvas.requestPaint()
    onNowPlayingDeckChanged: lockIconCanvas.requestPaint()

    Timer {
        interval: 15000
        repeat: true
        running: lockRoot.locked
        onTriggered: lockRoot.updateClock()
    }

    Timer {
        interval: 33
        repeat: true
        running: lockRoot.locked && lockRoot.nowPlayingActive && !lockRoot.dimMode
        onTriggered: lockRoot.platterAngle = (lockRoot.platterAngle + 5.5) % 360
    }

    Timer {
        id: warnTimer
        interval: 1500
        repeat: false
        onTriggered: lockRoot.touchWarn = false
    }

    Timer {
        id: pinIdleTimer
        interval: 15000
        repeat: false
        onTriggered: lockRoot.closePinModal()
    }

    // Full-screen touch shield (z: 1 — never blocks higher-z PIN unlock controls)
    Rectangle {
        anchors.fill: parent
        z: 1
        color: lockRoot.bgBackdrop

        MouseArea {
            anchors.fill: parent
            preventStealing: true
            hoverEnabled: true
            onPressed: function(mouse) {
                mouse.accepted = true
                if (!lockRoot.showPinPad) lockRoot.flashTouchWarning()
            }
            onReleased: function(mouse) { mouse.accepted = true }
            onPositionChanged: function(mouse) { mouse.accepted = true }
            onWheel: function(wheel) { wheel.accepted = true }
        }
    }

    // =========================================================================
    // TOP DENON ENGINE OS STATUS BAR (z: 5)
    // =========================================================================
    Rectangle {
        id: topBar
        z: 5
        anchors.top: parent.top
        anchors.left: parent.left
        anchors.right: parent.right
        height: 58
        color: lockRoot.barSurface
        opacity: lockRoot.dimMode ? 0.5 : 1.0

        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 28
            anchors.rightMargin: 28
            spacing: 14

            Rectangle {
                width: 4; height: 24; radius: 2
                color: lockRoot.touchWarn ? lockRoot.alertRed : lockRoot.engineGreen
            }

            Text {
                text: "DENON DJ"
                color: lockRoot.textPrimary
                font.family: Style.fontH2.family
                font.pixelSize: 20
                font.bold: true
                font.letterSpacing: 3
            }

            Text {
                text: "PRIME 4  ·  " + (lockRoot.isLight ? "DAY MODE" : "ENGINE OS")
                color: lockRoot.textSecondary
                font.family: Style.fontH3.family
                font.pixelSize: 14
                font.bold: true
                font.letterSpacing: 1.5
            }

            Item { Layout.fillWidth: true }

            Rectangle {
                visible: lockRoot.autoMixOn
                radius: 5
                color: lockRoot.isLight ? "#DFF5EA" : "#112B1E"
                border.color: lockRoot.engineGreen
                border.width: 1
                implicitWidth: amTopTxt.implicitWidth + 18
                implicitHeight: 28
                Text {
                    id: amTopTxt
                    anchors.centerIn: parent
                    text: "AUTOMIX"
                    color: lockRoot.engineGreen
                    font.family: Style.fontH3.family
                    font.pixelSize: 12
                    font.bold: true
                    font.letterSpacing: 1.2
                }
            }

            Rectangle {
                radius: 5
                color: lockRoot.touchWarn ? (lockRoot.isLight ? "#FDE2E2" : "#3A1214") : lockRoot.cardSurface
                border.color: lockRoot.touchWarn ? lockRoot.alertRed : lockRoot.lineColor
                border.width: 1
                implicitWidth: lockBadgeRow.implicitWidth + 20
                implicitHeight: 28
                Row {
                    id: lockBadgeRow
                    anchors.centerIn: parent
                    spacing: 7
                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        width: 8; height: 8; radius: 4
                        color: lockRoot.touchWarn ? lockRoot.alertRed : (lockRoot.isLight ? "#D97706" : "#FF9F0A")
                    }
                    Text {
                        text: "LOCKED"
                        color: lockRoot.touchWarn ? lockRoot.alertRed : lockRoot.textPrimary
                        font.family: Style.fontH3.family
                        font.pixelSize: 12
                        font.bold: true
                        font.letterSpacing: 1.5
                    }
                }
            }

            Text {
                text: lockRoot.clockText
                color: lockRoot.textPrimary
                font.family: Style.fontH2.family
                font.pixelSize: 20
                font.bold: true
            }
        }

        Rectangle {
            anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
            height: 1
            color: lockRoot.lineColor
        }
    }

    // =========================================================================
    // CENTERPIECE: DENON PRIME 4 PLATTER LCD + SLEEK VECTOR PADLOCK
    // =========================================================================
    Item {
        z: 5
        anchors.top: topBar.bottom
        anchors.bottom: bottomDeckBar.top
        anchors.left: parent.left
        anchors.right: parent.right
        opacity: lockRoot.dimMode ? 0.36 : 1.0
        visible: !lockRoot.showPinPad

        ColumnLayout {
            anchors.centerIn: parent
            spacing: 22

            Item {
                Layout.alignment: Qt.AlignHCenter
                width: 296
                height: 296

                // Machined Platter Bevel
                Rectangle {
                    anchors.fill: parent
                    radius: width / 2
                    color: lockRoot.platterRimBg
                    border.color: lockRoot.lineColor
                    border.width: 2
                }

                // Illuminated Denon Jog LED Ring
                Rectangle {
                    anchors.centerIn: parent
                    width: 268
                    height: 268
                    radius: width / 2
                    color: "transparent"
                    border.color: lockRoot.activeRingColor
                    border.width: 4
                    opacity: lockRoot.nowPlayingActive ? 1.0 : 0.75
                }

                // Brushed Concentric Vinyl Grooves
                Repeater {
                    model: 3
                    Rectangle {
                        anchors.centerIn: parent
                        width: 246 - index * 14
                        height: width
                        radius: width / 2
                        color: "transparent"
                        border.color: lockRoot.platterGroove
                        border.width: 1
                    }
                }

                // Rotating Jog Cue Marker
                Item {
                    anchors.fill: parent
                    rotation: lockRoot.platterAngle
                    Rectangle {
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.top: parent.top
                        anchors.topMargin: 12
                        width: 5
                        height: 24
                        radius: 2.5
                        color: lockRoot.touchWarn ? lockRoot.alertRed : (lockRoot.isLight ? "#0E131B" : "#FFFFFF")
                    }
                }

                // Center Prime 4 LCD Glass Screen
                Rectangle {
                    anchors.centerIn: parent
                    width: 184
                    height: 184
                    radius: width / 2
                    color: lockRoot.platterLcdBg
                    border.color: lockRoot.lineColor
                    border.width: 2

                    ColumnLayout {
                        anchors.centerIn: parent
                        spacing: 6

                        // Sleek Anti-Aliased Vector Padlock Icon (Canvas)
                        Canvas {
                            id: lockIconCanvas
                            Layout.alignment: Qt.AlignHCenter
                            width: 44
                            height: 44
                            antialiasing: true
                            onPaint: {
                                var ctx = getContext("2d")
                                ctx.clearRect(0, 0, width, height)
                                var accent = String(lockRoot.activeRingColor)
                                var innerBg = String(lockRoot.platterLcdBg)
                                var cx = width / 2

                                // Smooth semicircular vector shackle
                                ctx.beginPath()
                                ctx.strokeStyle = accent
                                ctx.lineWidth = 3.2
                                ctx.lineCap = "round"
                                ctx.moveTo(cx - 8.5, 19)
                                ctx.lineTo(cx - 8.5, 13.5)
                                ctx.arc(cx, 13.5, 8.5, Math.PI, 0, false)
                                ctx.lineTo(cx + 8.5, 19)
                                ctx.stroke()

                                // Chamfered rounded vector lock body
                                var bx = cx - 13.5
                                var by = 18.5
                                var bw = 27
                                var bh = 20.5
                                var br = 5.5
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
                                ctx.fillStyle = accent
                                ctx.fill()

                                // Precision keyhole silhouette
                                ctx.beginPath()
                                ctx.fillStyle = innerBg
                                ctx.arc(cx, by + 8.5, 2.7, 0, Math.PI * 2)
                                ctx.fill()

                                ctx.beginPath()
                                ctx.strokeStyle = innerBg
                                ctx.lineWidth = 2.4
                                ctx.lineCap = "round"
                                ctx.moveTo(cx, by + 9.5)
                                ctx.lineTo(cx, by + 15)
                                ctx.stroke()
                            }
                            Component.onCompleted: requestPaint()
                        }

                        Text {
                            Layout.alignment: Qt.AlignHCenter
                            text: lockRoot.nowPlayingBpm > 0 ? lockRoot.nowPlayingBpm.toFixed(1) : "LOCKED"
                            color: lockRoot.textPrimary
                            font.family: Style.fontH0.family
                            font.pixelSize: lockRoot.nowPlayingBpm > 0 ? 32 : 22
                            font.bold: true
                            font.letterSpacing: lockRoot.nowPlayingBpm > 0 ? 0 : 2
                        }

                        Text {
                            Layout.alignment: Qt.AlignHCenter
                            text: lockRoot.nowPlayingDeck > 0
                                  ? ("BPM  ·  DECK " + lockRoot.nowPlayingDeck)
                                  : "PRIME 4 PROTECTED"
                            color: lockRoot.activeRingColor
                            font.family: Style.fontH3.family
                            font.pixelSize: 12
                            font.bold: true
                            font.letterSpacing: 1.4
                        }
                    }
                }
            }

            ColumnLayout {
                Layout.alignment: Qt.AlignHCenter
                spacing: 6

                Text {
                    Layout.alignment: Qt.AlignHCenter
                    text: lockRoot.touchWarn ? "PANTALLA BLOQUEADA" : (lockRoot.customMessage || "CABINA BLOQUEADA")
                    color: lockRoot.touchWarn ? lockRoot.alertRed : lockRoot.textPrimary
                    font.family: Style.fontH1.family
                    font.pixelSize: 24
                    font.bold: true
                }

                Text {
                    Layout.alignment: Qt.AlignHCenter
                    text: lockRoot.touchWarn
                          ? "Usa EngineX Remote en tu móvil o pulsa DESBLOQUEAR PIN abajo a la derecha"
                          : ("EngineX Remote activo en " + lockRoot.deckIp)
                    color: lockRoot.textSecondary
                    font.family: Style.fontH3.family
                    font.pixelSize: 15
                }
            }
        }
    }

    // =========================================================================
    // BOTTOM ENGINE OS DECK BAR + HARDWARE PIN UNLOCK KEY (z: 20)
    // =========================================================================
    Rectangle {
        id: bottomDeckBar
        z: 20
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        height: 108
        color: lockRoot.barSurface
        opacity: lockRoot.dimMode ? 0.55 : 1.0

        Rectangle {
            anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right
            height: 1
            color: lockRoot.lineColor
        }

        Rectangle {
            anchors.top: parent.top; anchors.left: parent.left
            height: 3
            width: parent.width * Math.max(0, Math.min(1, lockRoot.nowPlayingProgress))
            color: lockRoot.deckAccentColor(lockRoot.nowPlayingDeck)
            visible: lockRoot.nowPlayingTitle !== ""
        }

        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 24
            anchors.rightMargin: 24
            spacing: 18

            Rectangle {
                width: 54; height: 54; radius: 8
                color: lockRoot.nowPlayingDeck > 0 ? lockRoot.deckAccentColor(lockRoot.nowPlayingDeck) : lockRoot.cardSurface
                border.color: lockRoot.nowPlayingDeck > 0 ? lockRoot.deckAccentColor(lockRoot.nowPlayingDeck) : lockRoot.lineColor
                border.width: 1
                Text {
                    anchors.centerIn: parent
                    text: lockRoot.nowPlayingDeck > 0 ? String(lockRoot.nowPlayingDeck) : "—"
                    color: lockRoot.nowPlayingDeck > 0 ? "#FFFFFF" : lockRoot.textSecondary
                    font.family: Style.fontH1.family
                    font.pixelSize: 26
                    font.bold: true
                }
            }

            ColumnLayout {
                Layout.fillWidth: true
                spacing: 3

                Text {
                    Layout.fillWidth: true
                    text: lockRoot.nowPlayingTitle !== "" ? lockRoot.nowPlayingTitle : "Sin pista reproduciendo"
                    color: lockRoot.textPrimary
                    font.family: Style.fontH2.family
                    font.pixelSize: 21
                    font.bold: true
                    elide: Text.ElideRight
                }

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 14
                    Text {
                        visible: lockRoot.nowPlayingArtist !== ""
                        text: lockRoot.nowPlayingArtist
                        color: lockRoot.textSecondary
                        font.family: Style.fontH3.family
                        font.pixelSize: 15
                        elide: Text.ElideRight
                    }
                    Text {
                        visible: lockRoot.nextTrackLabel !== ""
                        text: "NEXT: " + lockRoot.nextTrackLabel
                        color: lockRoot.engineGreen
                        font.family: Style.fontH3.family
                        font.pixelSize: 14
                        font.bold: true
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }
                }
            }

            Text {
                visible: lockRoot.nowPlayingRem !== ""
                text: lockRoot.nowPlayingRem
                color: lockRoot.textPrimary
                font.family: Style.fontH1.family
                font.pixelSize: 24
                font.bold: true
            }

            Rectangle {
                width: 224; height: 58; radius: 10
                color: pinBtnArea.pressed ? lockRoot.keyPressed : lockRoot.keySurface
                border.color: pinBtnArea.pressed ? lockRoot.engineGreen : lockRoot.lineColor
                border.width: 1.5

                Rectangle {
                    anchors.top: parent.top
                    anchors.horizontalCenter: parent.horizontalCenter
                    width: 72; height: 3; radius: 1.5
                    color: lockRoot.engineGreen
                }

                Text {
                    anchors.centerIn: parent
                    text: "DESBLOQUEAR PIN"
                    color: lockRoot.textPrimary
                    font.family: Style.fontH3.family
                    font.pixelSize: 15
                    font.bold: true
                    font.letterSpacing: 1
                }

                MouseArea {
                    id: pinBtnArea
                    anchors.fill: parent
                    onClicked: lockRoot.openPinModal()
                }
            }
        }
    }

    // =========================================================================
    // DAY/NIGHT ADAPTIVE DENON 4-DIGIT PIN KEYPAD MODAL (z: 30)
    // =========================================================================
    Item {
        z: 30
        anchors.fill: parent
        visible: lockRoot.showPinPad

        Rectangle {
            anchors.fill: parent
            color: lockRoot.isLight ? "#AA0F172A" : "#CC040507"
            MouseArea { anchors.fill: parent; onClicked: lockRoot.closePinModal() }
        }

        Rectangle {
            anchors.centerIn: parent
            width: 430; height: 540; radius: 14
            color: lockRoot.barSurface
            border.color: lockRoot.lineColor
            border.width: 1.5

            MouseArea { anchors.fill: parent }

            Rectangle {
                anchors.top: parent.top; anchors.left: parent.left; anchors.right: parent.right
                height: 3.5
                color: lockRoot.pinError !== "" ? lockRoot.alertRed : lockRoot.engineGreen
            }

            ColumnLayout {
                anchors.fill: parent
                anchors.margins: 24
                spacing: 16

                RowLayout {
                    Layout.fillWidth: true
                    ColumnLayout {
                        spacing: 2
                        Text {
                            text: "DESBLOQUEO DE CABINA"
                            color: lockRoot.textPrimary
                            font.family: Style.fontH2.family
                            font.pixelSize: 19
                            font.bold: true
                            font.letterSpacing: 1.2
                        }
                        Text {
                            text: lockRoot.pinError !== "" ? lockRoot.pinError : "Introduce tu PIN de 4 dígitos"
                            color: lockRoot.pinError !== "" ? lockRoot.alertRed : lockRoot.textSecondary
                            font.family: Style.fontH3.family
                            font.pixelSize: 14
                        }
                    }
                    Item { Layout.fillWidth: true }
                    Rectangle {
                        width: 44; height: 44; radius: 8
                        color: closePinArea.pressed ? lockRoot.keyPressed : lockRoot.keySurface
                        border.color: lockRoot.lineColor
                        border.width: 1
                        Text { anchors.centerIn: parent; text: "✕"; color: lockRoot.textPrimary; font.pixelSize: 20; font.bold: true }
                        MouseArea { id: closePinArea; anchors.fill: parent; onClicked: lockRoot.closePinModal() }
                    }
                }

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 14
                    Repeater {
                        model: 4
                        Rectangle {
                            Layout.fillWidth: true
                            height: 54; radius: 8
                            color: lockRoot.cardSurface
                            border.color: lockRoot.pinError !== ""
                                          ? lockRoot.alertRed
                                          : (index < lockRoot.enteredPin.length ? lockRoot.engineGreen : lockRoot.lineColor)
                            border.width: index < lockRoot.enteredPin.length ? 2 : 1

                            Rectangle {
                                anchors.centerIn: parent
                                width: 14; height: 14; radius: 7
                                color: lockRoot.engineGreen
                                visible: index < lockRoot.enteredPin.length
                            }
                        }
                    }
                }

                GridLayout {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    columns: 3
                    rowSpacing: 10
                    columnSpacing: 10

                    Repeater {
                        model: ["1", "2", "3", "4", "5", "6", "7", "8", "9", "CLR", "0", "⌫"]
                        Rectangle {
                            Layout.fillWidth: true
                            Layout.fillHeight: true
                            radius: 10
                            color: keyTouch.pressed ? lockRoot.engineGreen : lockRoot.keySurface
                            border.color: keyTouch.pressed ? lockRoot.engineGreen : lockRoot.lineColor
                            border.width: 1

                            Text {
                                anchors.centerIn: parent
                                text: modelData
                                color: keyTouch.pressed
                                       ? "#FFFFFF"
                                       : (modelData === "CLR" ? (lockRoot.isLight ? "#C25900" : "#FF9F0A") : lockRoot.textPrimary)
                                font.family: Style.fontH1.family
                                font.pixelSize: modelData === "CLR" ? 18 : 26
                                font.bold: true
                            }

                            MouseArea {
                                id: keyTouch
                                anchors.fill: parent
                                onClicked: {
                                    if (modelData === "CLR") {
                                        lockRoot.enteredPin = ""
                                        lockRoot.pinError = ""
                                        pinIdleTimer.restart()
                                    } else if (modelData === "⌫") {
                                        lockRoot.backspaceDigit()
                                    } else {
                                        lockRoot.pressDigit(modelData)
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
