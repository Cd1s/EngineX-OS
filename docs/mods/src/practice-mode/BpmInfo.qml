import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

import EngineOS.UI.Style
import Planck

Control {
    id: bpmInfo
    objectName: "BpmInfo"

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

    required property int deckIndex

    readonly property BpmInfoViewInterface bpmInfoView: deckIndex > 0
        ? PlanckGUI.views.bpmInfoViewController.bpmInfoViews[deckIndex - 1]
        : null

    readonly property var deckController: PlanckGUI.deck[deckIndex - 1] || null
    readonly property bool syncEnabled: (typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).sync === "boolean" ? root.scShadowHeadOf(deckIndex).sync : (deckController && deckController.syncInfoViewController.syncEnabled))

    Layout.minimumWidth: implicitWidth
    property bool tappable: true
    readonly property var scDeckView: deckIndex > 0 && typeof PlanckGUI !== "undefined" && PlanckGUI.views && PlanckGUI.views.performanceViewController && PlanckGUI.views.performanceViewController.deckController ? PlanckGUI.views.performanceViewController.deckController.deckViews[deckIndex - 1] : null
    readonly property var scDeckData: scDeckView ? scDeckView.deckData : null
    readonly property var scLoaded: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/Track/SongLoaded".arg(deckIndex)) : null
    readonly property var scLoading: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/Track/SongLoading".arg(deckIndex)) : null
    readonly property var scOrigBpm: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/OriginalBPM".arg(deckIndex)) : null
    readonly property var scBpm: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/CurrentBPM".arg(deckIndex)) : null
    readonly property var scAnalyzed: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/Track/SongAnalyzed".arg(deckIndex)) : null
    readonly property var scSpeed: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/SpeedState".arg(deckIndex)) : null
    readonly property var scMetaBpm: deckIndex > 0 ? Planck.getProperty("/Engine/Deck%1/Track/MetaDataBPM".arg(deckIndex)) : null
    readonly property bool scBpmPending: !!(bpmInfoView && ((scDeckData && typeof scDeckData.songLoaded === "boolean" ? scDeckData.songLoaded : !!(scLoaded && scLoaded.translator && scLoaded.translator.state)) || !!(typeof scLoading !== "undefined" && scLoading && scLoading.translator && scLoading.translator.state)) && !(typeof root !== "undefined" && root && root.scShadowHeadOf && typeof deckIndex !== "undefined" && root.scShadowHeadOf(deckIndex) && root.scShadowHeadOf(deckIndex).liveBpm > 0) && scAnalyzed && scAnalyzed.translator && scAnalyzed.translator.state === false && !(scMetaBpm && scMetaBpm.translator && scMetaBpm.translator.string && parseFloat(scMetaBpm.translator.string.trim().replace(",", ".")) > 0) && !(scOrigBpm && scOrigBpm.translator && scOrigBpm.translator.unnormalized > 0 && Math.abs(scOrigBpm.translator.unnormalized - 120) >= 0.005) && ((!!scBpm2 && !scBpm2.length) || (!(scOrigBpm && scOrigBpm.translator && scOrigBpm.translator.unnormalized > 0) && !(scBpm && scBpm.translator && scBpm.translator.unnormalized > 0))))
    readonly property var scBpm2: {
        const dec = typeof root !== "undefined" && root && root.scBpmDecimals === 1 ? 1 : 2
        const loading = !!(typeof scLoading !== "undefined" && scLoading && scLoading.translator && scLoading.translator.state)
        const loaded = scDeckData && typeof scDeckData.songLoaded === "boolean"
            ? scDeckData.songLoaded
            : (scLoaded && scLoaded.translator && typeof scLoaded.translator.state === "boolean"
                ? scLoaded.translator.state
                : !!(bpmInfoView && bpmInfoView.bpmText && bpmInfoView.bpmText !== "-"))
        if (!bpmInfoView || (!loaded && !loading)) return null
        const peer = typeof root !== "undefined" && root && root.scShadowHeadOf && typeof deckIndex !== "undefined" ? root.scShadowHeadOf(deckIndex) : null
        if (peer && peer.liveBpm > 0) return peer.liveBpm.toFixed(dec).split(".")
        if (scAnalyzed && scAnalyzed.translator && scAnalyzed.translator.state
            && scBpm && scBpm.translator && scBpm.translator.unnormalized > 0)
            return dec === 1 ? null : scBpm.translator.unnormalized.toFixed(2).split(".")
        const orig = scOrigBpm && scOrigBpm.translator ? scOrigBpm.translator.unnormalized : 0
        const cur = scBpm && scBpm.translator ? scBpm.translator.unnormalized : 0
        const pitch = scDeckData && typeof scDeckData.speedState === "number"
            ? scDeckData.speedState
            : (scSpeed && scSpeed.translator
                ? (typeof scSpeed.translator.unnormalized === "number"
                    ? scSpeed.translator.unnormalized
                    : (parseFloat(scSpeed.translator.string) || 0))
                : 0)
        const metaRaw = scMetaBpm && scMetaBpm.translator && scMetaBpm.translator.string ? scMetaBpm.translator.string.trim() : ""
        const meta = metaRaw ? (parseFloat(metaRaw.replace(",", ".")) || 0) : 0
        const textRaw = bpmInfoView.bpmText && bpmInfoView.bpmText !== "-" ? (bpmInfoView.bpmText + (bpmInfoView.bpmFractionalText || "")).trim() : ""
        const textVal = textRaw ? (parseFloat(textRaw.replace(",", ".")) || 0) : 0
        const pitchFactor = 1 + pitch / 100
        const curBase = (cur > 0 && pitchFactor > 0.1) ? cur / pitchFactor : cur
        const isPlaceholder120 = (orig > 0 && Math.abs(orig - 120) < 0.005)
            || (!orig && cur > 0 && (Math.abs(cur - 120) < 0.05 || Math.abs(curBase - 120) < 0.05))
            || (!orig && !cur && textVal > 0 && Math.abs(textVal - 120) < 0.05)
        if (scAnalyzed && scAnalyzed.translator && scAnalyzed.translator.state === false && (isPlaceholder120 || (loading && !orig && !cur)))
            return meta > 0 ? (meta * pitchFactor).toFixed(dec).split(".") : []
        const metaTol = !/[.,]/.test(metaRaw) ? 0.5001 : (/^[+-]?\d+[.,]\d$/.test(metaRaw) ? 0.0501 : 0.001)
        const synced = orig > 0
            ? (cur > 0 && Math.abs(cur - orig) >= 0.001)
            : (cur > 0 && meta > 0 && Math.abs(cur - meta) > metaTol)
        if (dec === 1 && pitch === 0 && !synced) return null
        if (orig > 0) {
            const live = synced ? cur : orig * pitchFactor
            return Math.max(0, live).toFixed(dec).split(".")
        }
        if (cur > 0 && meta > 0) {
            const live = synced ? cur : cur * pitchFactor
            return Math.max(0, live).toFixed(dec).split(".")
        }
        const base = (cur > 0 ? cur : 0) || (meta > 0 ? meta : 0) || (textVal > 0 ? textVal : 0)
        if (base <= 0) return null
        return Math.max(0, base * pitchFactor).toFixed(dec).split(".")
    }
    property int layoutAlignment: Qt.AlignCenter

    font: Style.fontH0
    property font fractionTextFont: font
    property color fractionTextColor: Style.font02Color
    property int fractionTextTopPadding: 0
    property color syncColor: Style.active01Color

    contentItem: RowLayout {
        spacing: 0
        Row {
            Layout.alignment: bpmInfo.layoutAlignment
            Text {
                objectName: "Deck_Bpm"
                opacity: bpmInfo.practiceActive ? 0 : 1

                color: bpmInfo.syncEnabled ? bpmInfo.syncColor : Style.font02Color
                font: bpmInfo.font
                readonly property bool scCalculating: (!!bpmInfo.scBpm2 && !bpmInfo.scBpm2.length) || bpmInfo.scBpmPending
                width: scCalculating ? Math.min(implicitWidth, bpmInfo.font.pixelSize > 0 ? 3 * bpmInfo.font.pixelSize : 96) : implicitWidth
                fontSizeMode: scCalculating ? Text.HorizontalFit : Text.FixedSize
                text: scCalculating ? (Math.scI18n ? Math.scI18n.t("Calculating") : "Calculating") : bpmInfo.scBpm2 ? bpmInfo.scBpm2[0] : bpmInfoView && bpmInfoView.bpmText
            }

            Text {
                objectName: "Deck_Bpm_FractionalText"
                opacity: bpmInfo.practiceActive ? 0 : 1

                topPadding: bpmInfo.fractionTextTopPadding
                color: bpmInfo.syncEnabled ? bpmInfo.syncColor : fractionTextColor
                font: bpmInfo.fractionTextFont
                text: bpmInfo.scBpmPending || (bpmInfo.scBpm2 && !bpmInfo.scBpm2.length) ? "" : bpmInfo.scBpm2 ? "." + bpmInfo.scBpm2[1] : bpmInfoView && bpmInfoView.bpmFractionalText
            }
        }
    }

    Rectangle {
        id: practiceBadge
        visible: bpmInfo.practiceActive
        anchors.centerIn: parent
        width: 62
        height: 24
        radius: 5
        color: bpmInfo.practiceMode === 2 ? "#3b2816" : "#22303c"
        border.color: bpmInfo.practiceMode === 2 ? "#ff9f43" : "#4da3ff"
        border.width: 1

        Text {
            anchors.centerIn: parent
            text: bpmInfo.practiceMode === 2 ? "EAR 2" : "EAR 1"
            color: bpmInfo.practiceMode === 2 ? "#ffc078" : "#7cc0ff"
            font.pixelSize: 13
            font.bold: true
        }
    }

    function _cyclePractice() {
        _initPracticeShared()
        if (_practiceShared) {
            _practiceShared.mode = (_practiceShared.mode + 1) % 3
            _practiceShared.showMovingMask = 0
        }
    }

    // Stock's tap area. Normal: a tap does what stock does, a long press starts EAR 1. EAR 1 / EAR 2: a tap goes on to the next stage.
    Loader {
        anchors.centerIn: parent
        width: parent.width
        height: parent.height + 32
        active: bpmInfo.tappable
        visible: active
        sourceComponent: MouseArea {
            onClicked: {
                if (bpmInfo.practiceActive) bpmInfo._cyclePractice()
                else bpmInfoView && bpmInfoView.onBpmClicked()
            }
            onPressAndHold: bpmInfo._cyclePractice()
        }
    }
}
