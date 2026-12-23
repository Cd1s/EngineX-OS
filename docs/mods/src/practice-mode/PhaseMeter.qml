import QtQuick 2.0
import QtQml 2.15

import EngineOS.UI.Style 1.0
import Planck 1.0

Item {
    id: phaseMeter
    objectName: "PhaseMeter"

    property var _practiceShared: null
    readonly property int practiceMode: _practiceShared ? _practiceShared.mode : 1
    readonly property bool practiceActive: practiceMode > 0
    opacity: practiceActive ? 0 : 1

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
    property int deckIndex
    property int numberOfMarkers: 4

    readonly property PhaseMeterViewControllerInterface controller: PlanckGUI.views.getPhaseMeter(deckIndex - 1)

    readonly property bool scShadowPhase: typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).phase === "number"
    readonly property var scMasterTempo: scShadowPhase && typeof Planck !== "undefined" && Planck && Planck.getProperty ? Planck.getProperty("/Engine/Master/MasterTempo") : null
    readonly property double scMasterBpm: scMasterTempo && scMasterTempo.translator ? (Number(scMasterTempo.translator.unnormalized) || 0) : 0
    readonly property double scSrcBpm: scShadowPhase && typeof root !== "undefined" && root && root.scShadowHeadOf ? (Number(root.scShadowHeadOf(deckIndex).phaseBpm) || 0) : 0
    readonly property bool scSrcRun: scShadowPhase && typeof root !== "undefined" && root && root.scShadowHeadOf ? (root.scShadowHeadOf(deckIndex).phaseRun !== false) : false
    readonly property double scPhaseRate: scShadowPhase && isActive && scSrcRun && scMasterBpm > 0 && scSrcBpm > 0 && Math.abs((scMasterBpm - scSrcBpm) / 60) <= 4 ? (scMasterBpm - scSrcBpm) / 60 : 0
    property double scPhaseTarget: 0
    property double scDriftRate: 0
    property double scDriftEndAt: 0
    property bool scPhasePrimed: false
    property double phase: 0
    function scWrapPhase(v) {
        let x = v - Math.round(v)
        if (x <= -0.5) x += 1
        return x
    }
    function scShadowPhaseVal() {
        return typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).phase === "number" ? root.scShadowHeadOf(deckIndex).phase : 0
    }
    function scComputePhaseRate() {
        if (!scShadowPhase || !isActive) return 0
        const h = typeof root !== "undefined" && root && root.scShadowHeadOf ? root.scShadowHeadOf(deckIndex) : null
        if (!h || h.phaseRun === false) return 0
        const sb = Number(h.phaseBpm) || 0
        const mb = scMasterTempo && scMasterTempo.translator ? (Number(scMasterTempo.translator.unnormalized) || 0) : 0
        if (!(sb > 0) || !(mb > 0)) return 0
        const r = (mb - sb) / 60
        return Math.abs(r) <= 4 ? r : 0
    }
    function scStopPhaseAnims() {
        scPhaseAnim.stop()
        scPhaseWrapAnim.stop()
        scPhaseDriftAnim.stop()
        scDriftRate = 0
        scDriftEndAt = 0
    }
    function scStartDrift(cur, join, blendMs, rate) {
        const now = Date.now()
        scStopPhaseAnims()
        const absR = Math.abs(rate)
        const dir = rate > 0 ? 1 : -1
        const edge = dir > 0 ? 0.5 : -0.5
        if (blendMs > 0) {
            const dBlend = scWrapPhase(join - cur)
            if (Math.abs(join - cur) > 0.5 && Math.abs(dBlend) > 1e-6) {
                const bEdge = dBlend > 0 ? 0.5 : -0.5
                const d1 = Math.max(0, Math.min(blendMs, Math.round(blendMs * Math.abs(bEdge - cur) / Math.abs(dBlend))))
                scDriftBlend1.from = cur
                scDriftBlend1.to = bEdge
                scDriftBlend1.duration = d1
                scDriftBlendJump.value = -bEdge
                scDriftBlend2.from = -bEdge
                scDriftBlend2.to = join
                scDriftBlend2.duration = Math.max(0, blendMs - d1)
            } else {
                scDriftBlend1.from = cur
                scDriftBlend1.to = join
                scDriftBlend1.duration = blendMs
                scDriftBlendJump.value = join
                scDriftBlend2.from = join
                scDriftBlend2.to = join
                scDriftBlend2.duration = 0
            }
        } else {
            scDriftBlend1.from = join
            scDriftBlend1.to = join
            scDriftBlend1.duration = 0
            scDriftBlendJump.value = join
            scDriftBlend2.from = join
            scDriftBlend2.to = join
            scDriftBlend2.duration = 0
        }
        const leg1 = dir > 0 ? Math.max(0, 0.5 - join) : Math.max(0, join + 0.5)
        const leg1Ms = Math.max(0, Math.round(leg1 / absR * 1000))
        const periodMs = Math.max(250, Math.round(1000 / absR))
        const loops = Math.max(1, Math.min(8, Math.ceil(2500 / periodMs)))
        scDriftLeg1.from = join
        scDriftLeg1.to = edge
        scDriftLeg1.duration = leg1Ms
        scDriftWrapJump.value = -edge
        scDriftCycle.from = -edge
        scDriftCycle.to = edge
        scDriftCycle.duration = periodMs
        scDriftCycleJump.value = -edge
        scDriftLoop.loops = loops
        scDriftRate = rate
        scDriftEndAt = now + blendMs + leg1Ms + periodMs * loops
        scPhaseDriftAnim.start()
    }
    function scSyncPhase(mode) {
        if (!visible || !scShadowPhase || !isActive) {
            scStopPhaseAnims()
            if (visible && scShadowPhase) phase = scShadowPhaseVal()
            scPhasePrimed = false
            return
        }
        const snap = mode === "snap" || mode === true
        const dst = snap ? scShadowPhaseVal() : scPhaseTarget
        const rate = scComputePhaseRate()
        const absR = Math.abs(rate)
        if (isAligned && dst === 0 && absR < 0.005) {
            scStopPhaseAnims()
            phase = 0
            scPhasePrimed = true
            return
        }
        const ageMs = typeof root !== "undefined" && root && root.scShadowPhaseAgeOf ? (Number(root.scShadowPhaseAgeOf(deckIndex)) || 0) : 0
        if (snap || !scPhasePrimed) {
            scStopPhaseAnims()
            const p0 = absR >= 1e-4 ? scWrapPhase(dst + rate * (ageMs / 1000)) : dst
            phase = p0
            scPhasePrimed = true
            if (absR >= 1e-4) scStartDrift(p0, p0, 0, rate)
            return
        }
        const cur = phase
        if (mode === "rate") {
            if (absR < 1e-4) {
                if (scPhaseDriftAnim.running) scStopPhaseAnims()
                return
            }
            if (scPhaseDriftAnim.running && Math.abs(rate - scDriftRate) < 0.0005 && (scDriftEndAt - Date.now()) > 1000) return
            scStartDrift(cur, cur, 0, rate)
            return
        }
        if (absR >= 1e-4) {
            const dstNow = scWrapPhase(dst + rate * (ageMs / 1000))
            const err = scWrapPhase(dstNow - cur)
            const deadband = Math.min(0.02, 0.011 + absR * 0.04)
            if (scPhaseDriftAnim.running && Math.abs(rate - scDriftRate) < 0.0005 && (scDriftEndAt - Date.now()) > 1000 && Math.abs(err) <= deadband) return
            const blendMs = Math.abs(err) >= 0.025 ? 80 : 120
            const join = scWrapPhase(dstNow + rate * (blendMs / 1000))
            scStartDrift(cur, join, blendMs, rate)
            return
        }
        const d = scWrapPhase(dst - cur)
        if (Math.abs(d) < 1e-6) {
            scStopPhaseAnims()
            phase = dst
            return
        }
        const dur = 100
        scStopPhaseAnims()
        if (Math.abs(dst - cur) > 0.5) {
            const edge = d > 0 ? 0.5 : -0.5
            const d1 = Math.max(0, Math.min(dur, Math.round(dur * Math.abs(edge - cur) / Math.abs(d))))
            scWrap1.from = cur
            scWrap1.to = edge
            scWrap1.duration = d1
            scWrapJump.value = -edge
            scWrap2.from = -edge
            scWrap2.to = dst
            scWrap2.duration = Math.max(0, dur - d1)
            scPhaseWrapAnim.start()
        } else {
            scPhaseAnim.from = cur
            scPhaseAnim.to = dst
            scPhaseAnim.duration = dur
            scPhaseAnim.start()
        }
    }
    NumberAnimation {
        id: scPhaseAnim
        target: phaseMeter
        property: "phase"
        easing.type: Easing.Linear
    }
    SequentialAnimation {
        id: scPhaseWrapAnim
        NumberAnimation {
            id: scWrap1
            target: phaseMeter
            property: "phase"
            easing.type: Easing.Linear
        }
        PropertyAction {
            id: scWrapJump
            target: phaseMeter
            property: "phase"
        }
        NumberAnimation {
            id: scWrap2
            target: phaseMeter
            property: "phase"
            easing.type: Easing.Linear
        }
    }
    SequentialAnimation {
        id: scPhaseDriftAnim
        NumberAnimation {
            id: scDriftBlend1
            target: phaseMeter
            property: "phase"
            easing.type: Easing.Linear
        }
        PropertyAction {
            id: scDriftBlendJump
            target: phaseMeter
            property: "phase"
        }
        NumberAnimation {
            id: scDriftBlend2
            target: phaseMeter
            property: "phase"
            easing.type: Easing.Linear
        }
        NumberAnimation {
            id: scDriftLeg1
            target: phaseMeter
            property: "phase"
            easing.type: Easing.Linear
        }
        PropertyAction {
            id: scDriftWrapJump
            target: phaseMeter
            property: "phase"
        }
        SequentialAnimation {
            id: scDriftLoop
            loops: 1
            NumberAnimation {
                id: scDriftCycle
                target: phaseMeter
                property: "phase"
                easing.type: Easing.Linear
            }
            PropertyAction {
                id: scDriftCycleJump
                target: phaseMeter
                property: "phase"
            }
        }
    }
    onScPhaseTargetChanged: scSyncPhase("target")
    onScPhaseRateChanged: scSyncPhase("rate")
    onScShadowPhaseChanged: scSyncPhase("snap")
    onIsActiveChanged: scSyncPhase("snap")
    onIsAlignedChanged: if (isAligned && Math.abs(scComputePhaseRate()) < 0.005) scSyncPhase("snap")
    onVisibleChanged: scSyncPhase("snap")
    onDeckIndexChanged: scSyncPhase("snap")
    Component.onCompleted: {
        _initPracticeShared()
        scSyncPhase("snap")
    }
    Binding {
        target: phaseMeter
        when: visible && !scShadowPhase
        property: "phase"
        value: controller ? controller.phaseOffset : 0
        restoreMode: Binding.RestoreNone
    }
    Binding {
        target: phaseMeter
        when: visible && scShadowPhase
        property: "scPhaseTarget"
        value: typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).phase === "number" ? root.scShadowHeadOf(deckIndex).phase : controller.phaseOffset
        restoreMode: Binding.RestoreNone
    }

    readonly property bool isAligned: (typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).aligned === "boolean" ? root.scShadowHeadOf(deckIndex).aligned : (controller.isAligned))
    readonly property bool isActive: (typeof root !== "undefined" && root && root.scShadowHeadOf && typeof root.scShadowHeadOf(deckIndex).phaseActive === "boolean" ? root.scShadowHeadOf(deckIndex).phaseActive : (controller.active))

    readonly property double negativePhase: phase > 0 ? Math.abs(phase) : 0
    readonly property double positivePhase: phase < 0 ? Math.abs(phase) : 0

    Rectangle {
        id: phaseLineBackground

        width: parent.width
        height: parent.height / 3
        anchors.verticalCenter: parent.verticalCenter
        anchors.horizontalCenter: parent.horizontalCenter

        color: Style.surface03Color
    }

    Rectangle {
        id: phaseLineLeft

        width: phaseMeter.negativePhase * phaseMeter.width
        height: phaseLineBackground.height

        anchors.right: parent.horizontalCenter
        anchors.verticalCenter: parent.verticalCenter

        color: Style.icon02Color
    }

    Rectangle {
        id: phaseLineRight

        width: phaseMeter.positivePhase * phaseMeter.width
        height: phaseLineBackground.height

        anchors.left: parent.horizontalCenter
        anchors.verticalCenter: parent.verticalCenter

        color: Style.icon02Color
    }

    Rectangle {
        id: phaseIndicator
        objectName: "PhaseMeter_PhaseIndicator"
        width: 1
        height: phaseLineBackground.height
        anchors.verticalCenter: parent.verticalCenter
        x: -phaseMeter.phase * phaseMeter.width + parent.width / 2
        color: phaseLineBackground.color
    }

    Repeater {
        model: phaseMeter.numberOfMarkers + 1

        Rectangle {
            x: index * (phaseLineBackground.width / phaseMeter.numberOfMarkers) - width / 2
            width: 2
            height: phaseLineBackground.height
            anchors.verticalCenter: parent.verticalCenter

            color: Style.icon02Color
        }
    }

    Rectangle {
        id: centreLine

        width: 3
        height: parent.height - 8
        anchors.verticalCenter: parent.verticalCenter
        anchors.horizontalCenter: parent.horizontalCenter
        color: Style.icon02Color
    }

    states: [
        State {
            name: "Active And Aligned"
            when: isActive && isAligned
            PropertyChanges {
                target: phaseLineBackground
                color: Style.active03Color
            }
            PropertyChanges {
                target: phaseIndicator
                color: Style.active03Color
            }
            PropertyChanges {
                target: centreLine
                color: Style.active01Color
            }
            PropertyChanges {
                target: phaseIndicator
                width: 0
            }
        },
        State {
            name: "Inactive"
            when: !isActive
            PropertyChanges {
                target: phaseLineLeft
                width: 0
            }
            PropertyChanges {
                target: phaseLineRight
                width: 0
            }
            PropertyChanges {
                target: phaseIndicator
                width: 0
            }
        }
    ]
}
