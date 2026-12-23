import QtQuick 2.9
import StateMap 1.0
import EngineOS.UI.Style 1.0

WaveformOverview {
    id: waveformOverview

    property var _practiceShared: null
    readonly property int practiceMode: _practiceShared ? _practiceShared.mode : 1
    readonly property bool practiceActive: practiceMode > 0
    readonly property bool practiceHideFixed: practiceMode >= 2 && !isInGridEditor && enabled
    opacity: practiceHideFixed ? 0 : 1

    function _initPracticeShared() {
        if (_practiceShared) return
        try {
            if (Math.__practiceState && typeof Math.__practiceState.mode === "number") {
                _practiceShared = Math.__practiceState
                return
            }
        } catch (e0) {}
        var host = (typeof root !== "undefined" && root) ? root : null
        if (!host) {
            var p = parent
            while (p && p.parent) p = p.parent
            host = (p && p.contentItem) ? p.contentItem : p
        }
        if (!host) return
        try {
            var st = Qt.createQmlObject(
                "import QtQuick 2.0; QtObject { property int mode: 1; property int showMovingMask: 0 }",
                host
            )
            if (st) {
                try { Math.__practiceState = st } catch (e1) {}
                _practiceShared = st
            }
        } catch (e2) {}
    }

    onParentChanged: if (!_practiceShared) _initPracticeShared()
    Component.onCompleted: _initPracticeShared()

    property bool isInGridEditor: false
    readonly property bool isRightDeck: deckIndex % 2 == 0
    property alias needleLockMouseAreaPressed: needleLockMouseArea.pressed
    property alias backgroundColor: background.color

    invisibleActiveAreaWidthAtBeginning: 0
    invisibleActiveAreaWidthAtEnd: 0
    isActiveDeck: true
    markerScale: 0.75

    Rectangle {
        id: background
        z: -1
        anchors.fill: parent
        color: Style.surface01Color
    }

    MouseArea {
        id: needleLockMouseArea

        readonly property QObjProperty pNeedleLock: Planck.getProperty(
            "/Client/Preferences/Profile/Application/NeedleLock"
        )
        readonly property bool needleLock: pNeedleLock && pNeedleLock.translator ? pNeedleLock.translator.state : false

        readonly property QObjProperty pPlayState: Planck.getProperty(
            "/Engine/Deck%1/PlayState".arg(waveformOverview.deckIndex)
        )
        readonly property bool playState: pPlayState && pPlayState.translator ? pPlayState.translator.state : false

        readonly property QObjProperty pExternalScratchWheelTouch: Planck.getProperty(
            "/Engine/Deck%1/ExternalScratchWheelTouch".arg(waveformOverview.deckIndex)
        )
        readonly property bool externalScratchWheelTouch: pExternalScratchWheelTouch &&
        pExternalScratchWheelTouch.translator
            ? pExternalScratchWheelTouch.translator.state
            : false

        readonly property QObjProperty pMotorizedPlatterScratch: Planck.getProperty(
            "/Engine/Deck%1/MotorizedPlatterScratch".arg(waveformOverview.deckIndex)
        )
        readonly property bool motorizedPlatterScratch: pMotorizedPlatterScratch && pMotorizedPlatterScratch.translator
            ? pMotorizedPlatterScratch.translator.state
            : false

        readonly property QObjProperty pShowBrowseView: Planck.getProperty("/GUI/ShowBrowseView")
        readonly property bool playerViewVisible: pShowBrowseView.translator
            ? pShowBrowseView.translator.state === false
            : true

        anchors.fill: waveformOverview.scrubMouseArea
        acceptedButtons: Qt.AllButtons
        hoverEnabled: true
        onPressed: mouse => {
            mouse.accepted = true
            forceActiveFocus()
        }
        onClicked: mouse => {
            mouse.accepted = true
        }
        onDoubleClicked: mouse => {
            mouse.accepted = true
        }
        onPressAndHold: mouse => {
            mouse.accepted = true
        }
        onReleased: mouse => {
            mouse.accepted = true
        }
        onWheel: wheel => {
            wheel.accepted = true
        }
        enabled: waveformOverview.practiceHideFixed || (needleLock &&
            playState &&
            !externalScratchWheelTouch &&
            !motorizedPlatterScratch &&
            (Config.device.hasSideScreens || playerViewVisible))
    }
}
