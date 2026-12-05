// Check only (doc-shots.sh DOC_SHOT_OVERLAP=1): opens Layout and every Profile and Settings sub-tab of the
// Control Center in the real Engine and logs each list row whose options run into the row's label, into
// each other or past the screen edge, or whose text does not fit its button. Replaces QmlWarnings.qml in
// the sandbox only; never shipped.
import QtQuick 2.12
import QtQuick.Window 2.2
import Planck 1.0
Item {
    id: probe
    visible: false
    property int tick: 0
    property var steps: [[1, -1]]
    property int step: -1
    property int stepTick: 0
    property int openTick: 0
    property int rows: 0
    property int bad: 0
    property var counted: ({})
    function walk(o, f) {
        if (!o) return
        f(o)
        if (o.children) for (let i = 0; i < o.children.length; i++) walk(o.children[i], f)
    }
    function first(o, name) {
        let hit = null
        walk(o, function(c) { if (!hit && c.objectName === name && c.visible) hit = c })
        return hit
    }
    function box(o, win) {
        const p = o.mapToItem(win, 0, 0)
        return { x: p.x, y: p.y, w: o.width, h: o.height }
    }
    function fail(where, row, what, info) {
        // Engine's log cuts long messages: one short line per fact.
        probe.bad++
        console.log("OVERLAP-PROBE FAIL " + where + " | " + row)
        console.log("OVERLAP-PROBE   " + what)
        for (const k in info) console.log("OVERLAP-PROBE   " + k + "=" + info[k])
    }
    function check(win, where) {
        walk(win, function(e) {
            if (e.objectName !== "Preferences_Entry" || !e.visible || !e.values || e.values.length === undefined) return
            const key = where + "|" + e.text
            if (probe.counted[key]) return
            probe.counted[key] = true
            probe.rows++
            const row = box(e, win)
            let label = null
            walk(e, function(c) { if (!label && c.text === e.text && typeof c.contentWidth === "number" && c !== e) label = c })
            const labelRight = label ? box(label, win).x + Math.min(label.contentWidth, label.width) : row.x
            const parts = []
            walk(e, function(c) {
                if (!c.visible) return
                if (c.objectName === "ListEntryButton") {
                    const b = box(c, win)
                    const need = c.contentItem ? c.contentItem.implicitWidth + c.leftPadding + c.rightPadding : 0
                    if (need > c.width + 1) fail(where, e.text, "text wider than its button", { text: c.text, need: Math.ceil(need), width: c.width })
                    parts.push({ x: b.x, r: b.x + b.w, name: c.text })
                } else if (c.objectName === "decButton" || c.objectName === "incButton") {
                    const b = box(c, win)
                    parts.push({ x: b.x, r: b.x + b.w, name: c.objectName })
                } else if (c.objectName === "valueItem") {
                    const b = box(c, win)
                    const shown = Math.min(c.contentWidth, 4000)
                    const x = b.x + (c.horizontalAlignment === Text.AlignLeft ? 0 : c.horizontalAlignment === Text.AlignRight ? b.w - shown : (b.w - shown) / 2)
                    parts.push({ x: x, r: x + shown, name: "value '" + c.text + "'" })
                }
            })
            if (!parts.length) return
            console.log("OVERLAP-PROBE ROW " + e.text + " | " + (parts.some(function(p) { return p.name === "incButton" }) ? "spin box" : parts.length + " options"))
            parts.sort(function(a, b) { return a.x - b.x })
            if (parts[0].x < labelRight + 2)
                fail(where, e.text, "options cover the label", { labelRight: Math.round(labelRight), optionsLeft: Math.round(parts[0].x), first: parts[0].name })
            const screenRight = win.width
            const last = parts[parts.length - 1]
            if (last.r > Math.min(screenRight, row.x + row.w) + 1 || parts[0].x < row.x - 1)
                fail(where, e.text, "options outside the row", { rowLeft: Math.round(row.x), rowRight: Math.round(row.x + row.w), optionsLeft: Math.round(parts[0].x), optionsRight: Math.round(last.r) })
            for (let i = 1; i < parts.length; i++)
                if (parts[i - 1].r > parts[i].x + 1)
                    fail(where, e.text, "options cover each other", { a: parts[i - 1].name, b: parts[i].name, aRight: Math.round(parts[i - 1].r), bLeft: Math.round(parts[i].x) })
        })
    }
    function open(win, tab, sub) {
        PlanckGUI.views.controlCenter.openTab([ControlCenterTabNameControlCenter, ControlCenterTabNameLayout,
                                               ControlCenterTabNameUserProfile, ControlCenterTabNameSettings][tab])
        const sb = subTabs(win)
        if (sub >= 0 && sb.bar) sb.bar.currentIndex = sub
    }
    // The visible sub-tab bar and the tab view that owns its model (the bar's own count stays 0).
    function subTabs(win) {
        const bar = first(win, "ControlCenter_SubTabBar")
        let view = bar ? bar.parent : null
        while (view && view.tabs === undefined) view = view.parent
        const tabs = view ? view.tabs : null // a ListModel on Settings, a string list on Profile
        return { bar: bar, count: !tabs ? 0 : (tabs.count !== undefined ? tabs.count : tabs.length),
                 name: function(i) { return !tabs ? "" : (typeof tabs.get === "function" ? (tabs.get(i) ? tabs.get(i).display : "") : String(tabs[i])) } }
    }
    function pageName(win, tab, sub) {
        const t = sub >= 0 ? (subTabs(win).name(sub) || String(sub)) : ""
        return ["Control Center", "Layout", "Profile", "Settings"][tab] + (t ? " > " + t : "")
    }
    Timer {
        interval: 400; repeat: true; running: true
        onTriggered: {
            probe.tick++
            const win = probe.Window.window ? probe.Window.window.contentItem : null
            if (!win) return
            if (PlanckGUI.views.outOfBoxUpdateScreenShowing) PlanckGUI.views.outOfBoxUpdateScreenShowing = false
            if (PlanckGUI.views.onBoardingController) PlanckGUI.views.onBoardingController.close()
            PlanckGUI.views.prompts.drop("StemsDownload")
            Planck.getProperty("/GUI/CloseDialogs").translator.state = true
            probe.walk(win, function(o) {
                if ((o.objectName === "DismissButton" || o.objectName === "NextButton") && typeof o.clicked === "function") o.clicked()
            })
            if (probe.tick < 8) return
            // Engine ignores openTab while its start-up screens close, so ask again on every tick.
            const s = probe.step >= 0 ? probe.steps[probe.step] : (probe.step === -100 ? [1, -1] : null)
            if (s) probe.open(win, s[0], s[1])
            const opened = PlanckGUI.views.controlCenter.dragPosition >= 0.99
            if (s && !opened) {
                if (probe.tick > probe.stepTick + 40) {
                    console.log("OVERLAP-PROBE FAIL the Control Center did not open")
                    probe.bad++
                    probe.step = probe.steps.length
                } else {
                    probe.openTick = probe.tick
                    return
                }
            }
            if (s && probe.tick < probe.openTick + 4) return
            if (probe.step === -100) {
                // Back on Layout for the screenshot.
                running = false
                win.grabToImage(function(result) { result.saveToFile("/tmp/shot.png"); Qt.quit() })
                return
            }
            if (probe.step >= 0 && probe.step < probe.steps.length) {
                const where = probe.pageName(win, s[0], s[1])
                const before = probe.rows
                probe.check(win, where)
                console.log("OVERLAP-PROBE PAGE " + where + " rows=" + (probe.rows - before))
                // The Profile and Settings sub-tab counts are known once their tab is open.
                if (s[1] <= 0) {
                    const n = s[0] === 1 ? 0 : subTabs(win).count
                    for (let i = 1; i < n; i++) probe.steps.push([s[0], i])
                    if (s[0] === 1) probe.steps.push([2, 0])
                    if (s[0] === 2) probe.steps.push([3, 0])
                }
            }
            probe.step++
            probe.stepTick = probe.tick
            probe.openTick = probe.tick
            if (probe.step >= probe.steps.length) {
                console.log("OVERLAP-PROBE DONE rows=" + probe.rows + " bad=" + probe.bad)
                probe.step = -100
            }
        }
    }
}
