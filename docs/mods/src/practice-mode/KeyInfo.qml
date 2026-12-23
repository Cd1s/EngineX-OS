import EngineOS.UI.Controls 1.0
import EngineOS.UI.Style 1.0
import Planck 1.0
import QtQuick 2.15
import QtQuick.Layouts 1.15

Item {
    id: keyinfo
    objectName: "KeyInfo"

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

    property alias font: keyText.font
    required property int deckIndex
    property KeyEditorControllerInterface keyEditorController

    readonly property var scHead: typeof root !== "undefined" && root && root.scShadowHeadOf ? root.scShadowHeadOf(deckIndex) : null
    readonly property string currentKey: scHead && scHead.keyName ? (scHead.keyName === "-" ? "" : scHead.keyName)
        : keyEditorController ? keyEditorController.getViewModel().currentKey : ""
    readonly property bool keyLockEnabled: keyEditorController && keyEditorController.getViewModel().keyLockEnabled
    readonly property bool keyInfoButtonEnabled: keyEditorController &&
        keyEditorController.getViewModel().keyInfoButtonEnabled
    readonly property int offset: scHead && scHead.title ? scHead.keyOffset : keyEditorController ? keyEditorController.getViewModel().keyOffset : 0
    readonly property int offsetWidth: offsetLabel.visible ? offsetMetrics.width + 8 : 0
    property int extraTouchHeight: 0
    property alias offsetFont: offsetLabel.font
    property bool displayOffset: false
    property alias icon: icon
    property int horizontalSpacing: 18
    readonly property int internalSpacing: 5

    property int horizontalAlignment: Qt.AlignHCenter

    Layout.preferredWidth: horizontalSpacing * 2 + keyText.width + icon.width + offsetWidth + 4

    RowLayout {
        anchors.left: keyinfo.horizontalAlignment === Qt.AlignLeft ? parent.left : undefined
        anchors.right: keyinfo.horizontalAlignment === Qt.AlignRight ? parent.right : undefined
        anchors.horizontalCenter: keyinfo.horizontalAlignment === Qt.AlignHCenter ? parent.horizontalCenter : undefined
        anchors.verticalCenter: parent.verticalCenter
        enabled: keyInfoButtonEnabled
        spacing: 0

        Item {
            Layout.fillWidth: true
            Layout.preferredHeight: 1
        }

        Text {
            id: keyText
            opacity: keyinfo.practiceActive ? 0 : 1

            text: keyMetrics.text
            font: keyMetrics.font
            Layout.alignment: Qt.AlignBaseline
            Layout.topMargin: keyMetrics.height % 2 ? 0 : 1
            color: root.getColorForKey(text, Style.font01Color)

            readonly property int pixelHeight: font.pixelSize
            TextMetrics {
                id: keyMetrics

                font: Style.fontH0
                text: currentKey || "-"
            }
        }

        Item {
            Layout.preferredWidth: internalSpacing
            Layout.preferredHeight: 1
        }

        ColoredImage {
            id: icon

            source: "qrc:/Skins/UIKit/Icons/KeyLock2.png"
            color: keyLockEnabled ? keyText.color : Style.disabled01Color

            property real scale: (keyText.pixelHeight * 0.75) / src.implicitHeight
            implicitHeight: src.implicitHeight * scale
            implicitWidth: src.implicitWidth * scale
            Layout.bottomMargin: icon.implicitHeight % 2 ? 2 : 3
        }

        Item {
            Layout.preferredWidth: offsetLabel.visible ? internalSpacing : 0
            Layout.preferredHeight: 1
        }

        Text {
            id: offsetLabel

            objectName: "KeyOffset"
            opacity: keyinfo.practiceActive ? 0 : 1
            Layout.alignment: Qt.AlignTop
            Layout.topMargin: (keyText.height - offsetLabel.height) / 4
            Layout.leftMargin: 4
            color: Style.font02Color
            font: offsetMetrics.font
            visible: offset !== 0 && displayOffset
            text: offsetMetrics.text

            TextMetrics {
                id: offsetMetrics

                font: Style.fontH3
                text: (offset > 0 ? "+" : "") + offset.toString()
            }
        }

        Item {
            Layout.fillWidth: true
            Layout.preferredHeight: 1
        }
    }

    MouseArea {
        anchors.centerIn: keyinfo
        height: parent.height + extraTouchHeight
        width: parent.width
        enabled: !keyinfo.practiceActive
        onClicked: keyEditorController && keyEditorController.onKeyInfoClicked()
    }
}
