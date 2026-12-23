import QtQuick
import QtQuick.Layouts

import EngineOS.UI.Style
import UIKit.Elements

GridLayout {
    id: practiceSpeed
    objectName: "Deck_SpeedInfo"

    property var _practiceShared: null
    readonly property int practiceMode: _practiceShared ? _practiceShared.mode : 1
    readonly property bool practiceActive: practiceMode > 0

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

    required property real speedState
    required property string speedRange

    property alias speedStateTextColor: speedStateText.color
    property alias speedStateTextFont: speedStateText.font

    property alias speedRangeTextColor: speedRangeText.color
    property alias speedRangeTextFont: speedRangeText.font

    property int speedRangeTextHorizontalAlignment: Text.AlignHCenter
    property int speedStateTextHorizontalAlignment: Text.AlignHCenter
    property int textLayoutAlignment: Qt.AlignCenter

    property int speedRangeTextWidth: 56
    property int speedStateTextWidth: 84

    readonly property bool isPositiveSpeed: speedState > 0

    property bool flat: false
    property int separatorHeight: 0
    property alias separatorVisible: separator.visible

    columnSpacing: 16
    rowSpacing: 0
    columns: flat ? (separator.visible ? 3 : 2) : 1

    readonly property int scDeckIdx: typeof deckPerformanceDataContent !== "undefined" && deckPerformanceDataContent && deckPerformanceDataContent.deckView && deckPerformanceDataContent.deckView.deckData ? deckPerformanceDataContent.deckView.deckData.deckIndex : (typeof deckTrackDataContent !== "undefined" && deckTrackDataContent ? deckTrackDataContent.deckIndex : (typeof scDisplay !== "undefined" && scDisplay ? scDisplay.deck : 0))
    readonly property var scFineDeckProp: scDeckIdx > 0 ? Planck.getProperty("/GUI/Scripted/EngineXFineTempoDeck" + scDeckIdx) : null
    readonly property real scFineDeckVal: scFineDeckProp && scFineDeckProp.translator ? scFineDeckProp.translator.value : 0
    TextMetrics { id: scRangeWorstMetrics; font: speedRangeText.font; text: "\u00b1100" }
    readonly property bool scFineTempoBoard: typeof Config !== "undefined" && Config && Config.audio && Config.audio.fx && Config.audio.fx.hasNHFx !== undefined ? !!Config.audio.fx.hasNHFx : (typeof Config !== "undefined" && Config && Config.device ? ["NH08", "NH08S", "NH10"].indexOf(String(Config.device.name)) >= 0 : false)
    TextMetrics { id: scFineRangeWorstMetrics; font: speedRangeText.font; text: scFineTempoBoard ? "FINE \u00b18%" : "" }
    TextMetrics { id: scStateWorstMetrics; font: speedStateText.font; text: "-100.00%" }
    Binding { target: speedRangeText; property: "text"; when: scFineTempoBoard && scFineDeckVal > 0; value: scFineDeckVal < 0.5 ? "FINE 0" : ("FINE \u00b1" + (typeof root !== "undefined" && root ? root.scFineTempoRange : 4) + "%") }
    Binding { target: speedRangeText; property: "color"; when: scFineTempoBoard && scFineDeckVal > 0; value: scFineDeckVal < 0.5 ? "#ffb020" : "#4cd964" }

    Text {
        id: speedRangeText
        objectName: "Deck_SpeedInfo_PitchRange"

        Layout.alignment: textLayoutAlignment
        Layout.minimumWidth: speedRangeTextWidth > 0 ? speedRangeTextWidth : Math.max(speedRangeTextWidth, Math.ceil(scRangeWorstMetrics.width), Math.ceil(scFineRangeWorstMetrics.width))
        Layout.maximumWidth: speedRangeTextWidth > 0 ? Number.POSITIVE_INFINITY : Math.max(speedRangeTextWidth, Math.ceil(scRangeWorstMetrics.width), Math.ceil(scFineRangeWorstMetrics.width))

        text: "±%1".arg(speedRange)
        font: Style.fontH3
        color: Style.font01Color
        textFormat: Text.PlainText
        horizontalAlignment: speedRangeTextHorizontalAlignment
    }

    Separator {
        id: separator

        Layout.alignment: Qt.AlignCenter
        height: separatorHeight
        visible: separatorHeight > 0
        rotation: flat ? 0 : 90
    }

    Text {
        id: speedStateText
        objectName: "Deck_SpeedInfo_PitchValue"
        opacity: practiceSpeed.practiceActive ? 0 : 1

        Layout.alignment: textLayoutAlignment
        Layout.minimumWidth: speedStateTextWidth > 0 ? speedStateTextWidth : Math.max(speedStateTextWidth, Math.ceil(scStateWorstMetrics.width))
        Layout.maximumWidth: speedStateTextWidth > 0 ? speedStateTextWidth : Math.max(speedStateTextWidth, Math.ceil(scStateWorstMetrics.width))

        text: `${isPositiveSpeed ? "+" : ""}${speedState.toFixed(Math.abs(speedState) === 100 ? 0 : 2)}%`
        font: Style.fontH3
        color: Style.font01Color
        textFormat: Text.PlainText
        horizontalAlignment: speedStateTextHorizontalAlignment
    }
}
