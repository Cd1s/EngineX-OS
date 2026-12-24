import QtQuick
import QtQuick.Controls 2.5
import QtQuick.Window 2.15
import EngineOS.UI.Style 1.0
import Planck 1.0

Item {
    id: root
    width: 256 * 2 + 24
    height: 104

    property var state: ({})
    property bool helperOnline: false
    property string tileDetail: "Tap to open"
    property bool busy: false
    property string readerHtml: ""
    property string readerUrl: ""
    property string addressText: ""
    property string lastTabKey: ""
    property bool windowMaximized: false
    property real windowX: 0
    property real windowY: 0
    property real windowW: 1080
    property real windowH: 722
    property string loadingTarget: ""
    property int lastFrameSeq: 0
    property bool frameLoading: false
    property bool seqPollActive: false
    property int framePollGen: 0
    property string frameUrlA: ""
    property string frameUrlB: ""
    property bool frameUsingB: false
    property real lastMoveSentAt: 0
    property bool hasPendingMove: false
    property real pendingMoveX: 0
    property real pendingMoveY: 0
    property var inputQueue: []
    property bool inputBusy: false
    property bool pendingMove: false
    property bool pointerMoved: false
    property bool keyboardVisible: false
    property string keyboardLayout: "lower"
    property string errorMessage: ""
    property string homePage: "https://www.google.com/"
    property bool downloadsOpen: false
    property bool engineMenuOpen: false
    property bool pendingChromium: false
    property var downloadItems: []
    property string downloadCurrent: ""
    property string downloadParent: ""
    property bool downloadAtRoot: true
    property bool settingsOpen: false
    property var historyItems: []
    property bool clearHistorySel: true
    property bool clearCookiesSel: false
    property bool clearCacheSel: true
    property bool clearSessionSel: false
    property bool passwordSaveVisible: false
    property string saveOrigin: ""
    property string saveUsername: ""
    property string savePasswordText: ""
    property var passwords: []
    property bool findVisible: false
    property string findText: ""
    property string findCount: ""
    property real pullStartY: 0
    property bool pulling: false
    property bool selectionMenuOpen: false
    property string selectionText: ""
    property string selectionLink: ""
    property bool selectionEditable: false
    property real pressScreenX: 0
    property real pressScreenY: 0
    property real pressNormX: 0
    property real pressNormY: 0
    property bool longPressed: false

    function request(method, path, body, cb) {
        var xhr = new XMLHttpRequest()
        xhr.open(method, "http://127.0.0.1:17849" + path)
        if (body !== null && body !== undefined) xhr.setRequestHeader("Content-Type", "application/json")
        xhr.onreadystatechange = function() {
            if (xhr.readyState !== XMLHttpRequest.DONE) return
            var data = null
            try { data = JSON.parse(xhr.responseText) } catch (e) { data = null }
            if (xhr.status !== 200) {
                root.helperOnline = (xhr.status !== 0)
                if (cb) cb(null, (data && data.error) ? data.error : ("HTTP " + xhr.status))
                return
            }
            root.helperOnline = true
            if (cb) cb(data, null)
        }
        xhr.send((body !== null && body !== undefined) ? JSON.stringify(body) : "")
    }

    function applyStatus(v) {
        if (!v) return
        root.state = v
        root.helperOnline = true
        if (v.install && v.install.installing) {
            root.tileDetail = "Installing NetGlide " + Math.round((v.install.downloaded / Math.max(1, v.install.totalBytes)) * 100) + "%"
        } else if (v.running) {
            var eng = "NetGlide"
            root.tileDetail = (v.minimized ? "Minimized" : "Running") + " · " + eng
        } else if (v.minimized) {
            root.tileDetail = "▣ Minimized · tap to restore"
        } else if (v.error && v.error.length > 0) {
            root.tileDetail = "Error · tap to open"
        } else {
            root.tileDetail = v.runtimeInstalled ? "Tap to open" : "Tap to install NetGlide"
        }
        if (v.pendingDownloads && v.pendingDownloads.length > 0 && !v.downloadDir) {
            root.errorMessage = "Download waiting: open DL and choose a folder on a USB/SD drive"
        } else if (root.errorMessage.indexOf("Download waiting:") === 0) {
            root.errorMessage = ""
        }
        if (v.pendingSave) {
            root.passwordSaveVisible = true
            root.saveOrigin = v.pendingSave.origin || ""
            root.saveUsername = v.pendingSave.username || ""
            root.savePasswordText = ""
        } else if (root.passwordSaveVisible) {
            root.passwordSaveVisible = false
            root.saveOrigin = ""
            root.saveUsername = ""
            root.savePasswordText = ""
        }
        if (v.passwords) root.passwords = v.passwords
        if (v.selection) {
            root.selectionText = v.selection.text || ""
            root.selectionLink = v.selection.link || ""
            root.selectionEditable = !!v.selection.editable
            root.selectionMenuOpen = true
        } else if (root.selectionMenuOpen) {
            root.closeSelectionMenu()
        }
        if (root.pendingChromium) {
            var installing = !!(v.install && v.install.installing)
            if (v.runtimeInstalled && !installing) {
                root.pendingChromium = false
                root.startEngine("chromium")
            } else if (!installing && v.install && v.install.error) {
                root.pendingChromium = false
            }
        }
        syncActiveTab(v)
    }

    function syncActiveTab(v) {
        if (!v || !v.tabs || v.tabs.length === 0) return
        var active = null
        for (var i = 0; i < v.tabs.length; i++) {
            if (v.tabs[i].id === v.activeTab) active = v.tabs[i]
        }
        if (!active) active = v.tabs[0]
        if (active && addressBar && !addressBar.activeFocus) {
            var u = active.url || ""
            if (u.length > 0 && root.addressText !== u) {
                root.addressText = u
                if (addressBar.text !== u) addressBar.text = u
            }
        }
    }

    function pollStatus() {
        request("GET", "/status", null, function(v, err) {
            if (v) applyStatus(v)
            else {
                root.helperOnline = false
                root.tileDetail = "Helper offline"
            }
        })
    }

    function sendAction(action, extra, cb) {
        var body = { action: action }
        if (extra) {
            for (var k in extra) body[k] = extra[k]
        }
        request("POST", "/action", body, function(v, err) {
            if (v) applyStatus(v)
            if (err) root.errorMessage = err
            else root.errorMessage = ""
            if (cb) cb(v, err)
        })
    }

    function openBrowser() {
        if (!root.helperOnline) {
            pollStatus()
            return
        }
        var running = !!(root.state && root.state.running)
        if (root.state && root.state.minimized) {
            busy = true
            sendAction("show", null, function(v, err) {
                busy = false
                if (err) { root.errorMessage = err; return }
                browserPopup.open()
                refreshActive()
            })
            return
        }
        if (running) {
            busy = true
            sendAction("show", null, function(v, err) {
                busy = false
                if (err) { root.errorMessage = err; return }
                browserPopup.open()
                refreshActive()
            })
            return
        }
        root.chooseEngine("chromium")
    }

    function chooseEngine(name) {
        root.engineMenuOpen = false
        if (root.state && root.state.runtimeInstalled === false) {
            root.pendingChromium = true
            root.sendAction("install_runtime", null, function(v, err) {
                if (err) root.pendingChromium = false
            })
            return
        }
        root.startEngine("chromium")
    }

    function startEngine(name) {
        root.busy = true
        root.engineMenuOpen = false
        root.sendAction("start", { engine: "chromium" }, function(v, err) {
            root.busy = false
            if (err) {
                root.errorMessage = err
                browserPopup.open()
                return
            }
            root.pendingChromium = false
            browserPopup.open()
            root.refreshActive()
        })
    }

    function refreshActive() {
        var st = root.state
        if (!st) return
        var tabs = st.tabs || []
        var active = null
        for (var i = 0; i < tabs.length; i++) {
            if (tabs[i].id === st.activeTab) active = tabs[i]
        }
        if (!active && tabs.length > 0) active = tabs[0]
        if (!active) {
            readerHtml = ""
            addressText = ""
            lastTabKey = ""
            resetFrames()
            return
        }
        var key = active.id + "|" + active.url
        if (addressBar && !addressBar.activeFocus) {
            addressText = active.url || ""
            if (addressBar.text !== addressText) addressBar.text = addressText
        }
        if (st.engine === "reader") {
            if (key !== lastTabKey || readerHtml === "" || readerUrl !== active.url) {
                lastTabKey = key
                readerUrl = active.url || ""
                request("GET", "/reader?tab=" + encodeURIComponent(active.id), null, function(page, err) {
                    if (page) {
                        readerHtml = page.html || ""
                        if (page.url) {
                            readerUrl = page.url
                            if (addressBar && !addressBar.activeFocus) {
                                addressText = page.url
                                if (addressBar.text !== page.url) addressBar.text = page.url
                            }
                        }
                        if (page.title) {
                            var st2 = root.state
                            if (st2 && st2.tabs) {
                                for (var j = 0; j < st2.tabs.length; j++) {
                                    if (st2.tabs[j].id === active.id) st2.tabs[j].title = page.title
                                }
                            }
                        }
                    }
                })
            }
        } else if (st.engine === "chromium") {
            if (lastTabKey !== key) {
                lastTabKey = key
                resetFrames()
            }
            requestFrame()
        }
    }

    function navigate(text) {
        var value = String(text || "").trim()
        if (value.length === 0) return
        if (root.selectionMenuOpen) root.closeSelectionMenu()
        readerHtml = ""
        sendAction("navigate", { url: value }, function() {
            refreshActive()
            if (!root.state || root.state.engine === "reader") readerRefresh.restart()
        })
    }

    function sendInput(obj) {
        var st = root.state
        if (!st || st.engine !== "chromium") return
        if (obj.kind === "move") {
            root.pendingMoveX = obj.x
            root.pendingMoveY = obj.y
            root.pendingMove = true
            root.pumpInput()
            return
        }
        root.inputQueue.push(obj)
        root.pumpInput()
    }

    function pumpInput() {
        if (root.inputBusy) return
        var st = root.state
        if (!st || st.engine !== "chromium") {
            root.inputQueue = []
            root.pendingMove = false
            return
        }
        var obj = null
        if (root.inputQueue.length > 0) {
            obj = root.inputQueue.shift()
        } else if (root.pendingMove) {
            root.pendingMove = false
            obj = { kind: "move", x: root.pendingMoveX, y: root.pendingMoveY }
        } else {
            return
        }
        obj.tab = st.activeTab || ""
        root.inputBusy = true
        request("POST", "/input", obj, function(v, err) {
            root.inputBusy = false
            if (v && v.keyboard) root.keyboardVisible = true
            root.pumpInput()
        })
    }

    function sendTap(x, y) {
        sendInput({ kind: "tap", x: x, y: y, focus: true })
    }

    function queueTouchMove(x, y) {
        root.sendInput({ kind: "move", x: x, y: y })
    }

    function flushTouchMove() {}

    function addressBackspace() {
        if (addressBar.activeFocus) {
            addressText = addressText.slice(0, Math.max(0, addressText.length - 1))
        } else {
            sendInput({ kind: "key", key: "Backspace" })
        }
    }

    function addressEnter() {
        if (addressBar.activeFocus) {
            addressBar.focus = false
            navigate(addressText)
        } else {
            sendInput({ kind: "key", key: "Enter" })
        }
    }

    function keyText(ch) {
        if (addressBar.activeFocus) {
            addressText += ch
        } else {
            sendInput({ kind: "text", text: ch })
        }
    }

    function keySpecial(k) {
        if (addressBar.activeFocus) {
            if (k === "Backspace") addressBackspace()
            else if (k === "Enter") addressEnter()
            else if (k === "Escape") addressBar.focus = false
            return
        }
        sendInput({ kind: "key", key: k })
    }

    function toggleBookmark() {
        var st = root.state
        if (!st) return
        var tabs = st.tabs || []
        var active = null
        for (var i = 0; i < tabs.length; i++) {
            if (tabs[i].id === st.activeTab) active = tabs[i]
        }
        if (!active || !active.url) return
        var found = false
        var bms = st.bookmarks || []
        for (var j = 0; j < bms.length; j++) {
            if (bms[j].url === active.url) { found = true; break }
        }
        if (found) sendAction("remove_bookmark", { url: active.url })
        else sendAction("add_bookmark", { url: active.url, title: active.title || active.url })
    }

    function isBookmarked() {
        var st = root.state
        if (!st) return false
        var tabs = st.tabs || []
        var active = null
        for (var i = 0; i < tabs.length; i++) {
            if (tabs[i].id === st.activeTab) active = tabs[i]
        }
        if (!active) return false
        var bms = st.bookmarks || []
        for (var j = 0; j < bms.length; j++) {
            if (bms[j].url === active.url) return true
        }
        return false
    }

    function currentError() { return root.errorMessage.length > 0 ? root.errorMessage : ((root.state && root.state.error) ? root.state.error : "") }

    function loadPaths(path) {
        request("GET", "/paths" + (path ? "?path=" + encodeURIComponent(path) : ""), null, function(v, err) {
            if (!v) {
                root.errorMessage = err || "Downloads unavailable"
                return
            }
            if (v.roots) {
                root.downloadAtRoot = true
                root.downloadCurrent = ""
                root.downloadParent = ""
                root.downloadItems = (v.roots || []).map(function(r) { return { name: r.name, path: r.path } })
            } else {
                root.downloadAtRoot = !!v.atRoot
                root.downloadCurrent = v.path || ""
                root.downloadParent = v.parent || ""
                root.downloadItems = v.dirs || []
            }
        })
    }

    function openDownloads() {
        root.downloadsOpen = true
        root.keyboardVisible = false
        root.loadPaths("")
    }

    function chooseDownloadFolder() {
        if (!root.downloadCurrent) return
        root.sendAction("set_download_dir", { path: root.downloadCurrent }, function(v, err) {
            if (!err) root.downloadsOpen = false
        })
    }

    function loadHistory() {
        request("GET", "/history", null, function(v, err) {
            if (v) root.historyItems = v.items || []
            else root.historyItems = []
        })
    }

    function openSettings() {
        root.settingsOpen = true
        root.downloadsOpen = false
        root.keyboardVisible = false
        root.loadHistory()
        root.pollStatus()
    }

    function openHistoryItem(url) {
        root.settingsOpen = false
        root.navigate(url)
    }

    function removeHistoryItem(url) {
        root.sendAction("remove_history", { url: url }, function() { root.loadHistory() })
    }

    function clearHistoryOnly() {
        root.sendAction("clear_history", null, function() { root.loadHistory() })
    }

    function goHome() {
        root.settingsOpen = false
        root.navigate(root.homePage)
    }

    function toggleMaximize() {
        if (root.windowMaximized) {
            var sw = browserPopup.screenW
            var sh = browserPopup.screenH
            var chromeH = 126
            var w = Math.min(Math.max(960, root.windowW), sw - 20)
            var h = Math.round((w - 2) * 565 / 1024) + chromeH + 2
            if (h > sh - 20) {
                h = sh - 20
                w = Math.round((h - chromeH - 2) * 1024 / 565) + 2
            }
            root.windowW = w
            root.windowH = h
            root.windowX = Math.max(0, Math.round((sw - w) / 2))
            root.windowY = Math.max(0, Math.round((sh - h) / 2))
            root.windowMaximized = false
        } else {
            root.windowMaximized = true
        }
    }

    function savePassword() {
        var st = root.state
        if (!st || !st.pendingSave) return
        root.sendAction("save_password", {
            origin: st.pendingSave.origin,
            username: st.pendingSave.username,
            password: root.savePasswordText
        }, function() {
            root.passwordSaveVisible = false
            root.saveOrigin = ""
            root.saveUsername = ""
            root.savePasswordText = ""
        })
    }

    function dismissSave() {
        root.passwordSaveVisible = false
        root.saveOrigin = ""
        root.saveUsername = ""
        root.savePasswordText = ""
        root.sendAction("dismiss_save")
    }

    function loadPasswords() {
        root.sendAction("dummy_passwords_list", null, function() {})
    }

    function deletePassword(id) {
        root.sendAction("delete_password", { id: id }, function() { root.pollStatus() })
    }

    function clearAllPasswords() {
        root.sendAction("clear_passwords", null, function() { root.pollStatus() })
    }

    function toggleFind() {
        root.findVisible = !root.findVisible
        if (root.findVisible) {
            addressBar.focus = false
        } else {
            root.findText = ""
            root.findCount = ""
            root.findInPage("")
        }
    }

    function findInPage(text) {
        root.sendAction("find_in_page", { find: text })
    }

    function closeSelectionMenu() {
        root.selectionMenuOpen = false
        root.selectionText = ""
        root.selectionLink = ""
        root.selectionEditable = false
    }

    function beginTextSelection() {
        root.longPressed = true
        root.pulling = false
        root.sendInput({ kind: "cancel" })
        root.sendAction("select_at", { x: root.pressNormX, y: root.pressNormY }, function(v, err) {
            if (v && v.selection) {
                root.selectionMenuOpen = true
                root.keyboardVisible = false
            }
        })
    }

    function copySelectionText() {
        root.sendAction("selection_copy", null, function(v, err) {
            if (!err) root.closeSelectionMenu()
        })
    }

    function copySelectionLink() {
        root.sendAction("selection_copy_link", null, function(v, err) {
            if (!err) root.closeSelectionMenu()
        })
    }

    function selectAllText() {
        root.sendAction("selection_select_all", null, function(v, err) {
            if (v && v.selection) root.selectionMenuOpen = true
        })
    }

    function dismissSelection() {
        root.closeSelectionMenu()
        root.sendAction("selection_dismiss")
    }

    function pasteClipboard() {
        var clip = (root.state && root.state.clipboard) ? root.state.clipboard : ""
        if (addressBar.activeFocus) {
            root.addressText = root.addressText + clip
            if (addressBar.text !== root.addressText) addressBar.text = root.addressText
            return
        }
        if (clip.length === 0) {
            root.errorMessage = "Clipboard is empty"
            return
        }
        root.sendAction("selection_paste", null, function(v, err) {
            if (!err) root.closeSelectionMenu()
        })
    }

    function openBookmark(url) {
        root.settingsOpen = false
        root.navigate(url)
    }

    function removeBookmark(url) {
        root.sendAction("remove_bookmark", { url: url }, function() { root.pollStatus() })
    }

    function clearAllBookmarks() {
        root.sendAction("clear_bookmarks", null, function() { root.pollStatus() })
    }

    function setSearchEngine(name) {
        root.sendAction("set_search_engine", { searchEngine: name }, function() { root.pollStatus() })
    }

    function toggleClearOnExit() {
        var on = !(root.state && root.state.settings && root.state.settings.clearOnExit)
        root.sendAction("set_clear_on_exit", { clearOnExit: on }, function() { root.pollStatus() })
    }

    function setZoom(z) {
        var v = Math.max(50, Math.min(200, z))
        root.sendAction("set_zoom", { zoom: v })
    }

    function setSiteMode(mode) {
        root.sendAction("set_site_mode", { siteMode: mode })
    }

    function setAudioMode(mode) {
        root.sendAction("set_audio_mode", { audioMode: mode }, function() { root.pollStatus() })
    }

    function setQuality(q) {
        root.sendAction("set_quality", { quality: q }, function() { root.pollStatus() })
    }

    function runClearData() {
        root.sendAction("clear_browsing_data", {
            history: root.clearHistorySel,
            cookies: root.clearCookiesSel,
            cache: root.clearCacheSel,
            session: root.clearSessionSel
        }, function(v, err) {
            if (err) root.errorMessage = err
            root.loadHistory()
        })
    }

    Component.onCompleted: pollStatus()
    onVisibleChanged: if (visible) pollStatus()

    Timer {
        id: tileTimer
        interval: 5000
        repeat: true
        running: root.visible && !browserPopup.opened
        onTriggered: root.pollStatus()
    }

    Timer {
        id: popupTimer
        interval: 900
        repeat: true
        running: browserPopup.opened
        onTriggered: {
            root.pollStatus()
            if (root.state && root.state.engine === "reader") root.refreshActive()
        }
    }

    Timer {
        id: readerRefresh
        interval: 700
        repeat: false
        onTriggered: root.refreshActive()
    }

    Timer {
        id: longPressTimer
        interval: 550
        repeat: false
        onTriggered: root.beginTextSelection()
    }

    function resetFrames() {
        root.framePollGen++
        root.seqPollActive = false
        root.lastFrameSeq = 0
        root.frameLoading = false
        root.loadingTarget = ""
        root.frameUrlA = ""
        root.frameUrlB = ""
        frameA.visible = false
        frameB.visible = false
    }

    function requestFrame() {
        root.pollFrameSeq()
    }

    function pollFrameSeq() {
        var st = root.state
        if (!st || st.engine !== "chromium" || !st.activeTab || !browserPopup.opened || st.minimized) return
        if (root.seqPollActive || root.frameLoading || !root.visible) return
        var tab = encodeURIComponent(st.activeTab)
        var gen = root.framePollGen
        root.seqPollActive = true
        request("GET", "/frameseq?tab=" + tab + "&since=" + root.lastFrameSeq + "&wait=350", null, function(v, err) {
            if (gen !== root.framePollGen) return
            root.seqPollActive = false
            var st2 = root.state
            if (!st2 || st2.engine !== "chromium" || !browserPopup.opened || st2.minimized) return
            if (tab !== encodeURIComponent(st2.activeTab || "")) return
            if (!err && v && v.seq && v.seq !== root.lastFrameSeq && !root.frameLoading) {
                root.lastFrameSeq = v.seq
                root.frameLoading = true
                var useA = root.frameUsingB
                root.frameUsingB = !root.frameUsingB
                root.loadingTarget = useA ? "A" : "B"
                var url = "http://127.0.0.1:17849/frame?tab=" + tab + "&seq=" + v.seq + "&t=" + Date.now()
                if (useA) root.frameUrlA = url
                else root.frameUrlB = url
            } else if (!err) {
                root.pollFrameSeq()
            }
        })
    }

    function frameReady(which) {
        if (root.loadingTarget !== which) return
        root.loadingTarget = ""
        root.frameLoading = false
        if (which === "A") {
            frameA.visible = true
            frameB.visible = false
        } else {
            frameB.visible = true
            frameA.visible = false
        }
    }

    function frameFailed(which) {
        if (root.loadingTarget === which) {
            root.loadingTarget = ""
            root.frameLoading = false
        }
    }

    Timer {
        id: frameTimer
        interval: 25
        repeat: true
        running: browserPopup.opened && root.state && root.state.engine === "chromium" && !root.state.minimized
        onTriggered: root.pollFrameSeq()
    }

    Timer {
        id: moveFlushTimer
        interval: 20
        repeat: false
        onTriggered: root.flushTouchMove()
    }

    Row {
        id: samplerAndBrowserRow
        width: parent.width
        height: parent.height
        spacing: 24

        Rectangle {
            id: scSamplerVolTile
            objectName: "ControlCenter_SamplerVolume"
            width: 256
            height: 104
            radius: 16
            color: Style.surface03Color
            property var prop: Planck.getProperty("/Engine/Sampler/VolumeLevel")
            readonly property real vol: prop && prop.translator ? prop.translator.value : 0
            readonly property bool canDec: vol > 0.001
            readonly property bool canInc: vol < 0.999
            function scStepVolume(delta) {
                if (!(prop && prop.translator)) return
                prop.translator.value = Math.max(0, Math.min(1, Math.round((vol + delta) * 20) / 20))
            }
            Text {
                x: 14
                y: 8
                width: scSamplerVolTile.width - 28
                elide: Text.ElideRight
                text: (Math.scI18n ? Math.scI18n.t("Sampler Volume") : "Sampler Volume")
                font: Style.fontH4
                color: Style.font01Color
            }
            Row {
                x: 12
                y: 36
                spacing: -1
                Rectangle {
                    objectName: "ControlCenter_SamplerVolume_Dec"
                    width: 44
                    height: 56
                    color: samplerDecTap.pressed && scSamplerVolTile.canDec ? "#6a6a6a" : "#4a4a4a"
                    border { width: 1; color: "#a8a8a8" }
                    Text {
                        anchors.centerIn: parent
                        text: "-"
                        font: Style.fontH3
                        color: scSamplerVolTile.canDec ? "#ffffff" : "#707070"
                    }
                    MouseArea {
                        id: samplerDecTap
                        anchors.fill: parent
                        enabled: scSamplerVolTile.canDec
                        onClicked: scSamplerVolTile.scStepVolume(-0.05)
                    }
                }
                Rectangle {
                    objectName: "ControlCenter_SamplerVolume_Value"
                    width: scSamplerVolTile.width - 24 - 88 + 2
                    height: 56
                    z: 1
                    color: "#353a42"
                    border { width: 1; color: "#a8a8a8" }
                    Text {
                        objectName: "ControlCenter_SamplerVolume_Text"
                        anchors.centerIn: parent
                        text: Math.round(scSamplerVolTile.vol * 100) + "%"
                        font: Style.fontH3
                        color: "#ffffff"
                    }
                }
                Rectangle {
                    objectName: "ControlCenter_SamplerVolume_Inc"
                    width: 44
                    height: 56
                    color: samplerIncTap.pressed && scSamplerVolTile.canInc ? "#6a6a6a" : "#4a4a4a"
                    border { width: 1; color: "#a8a8a8" }
                    Text {
                        anchors.centerIn: parent
                        text: "+"
                        font: Style.fontH3
                        color: scSamplerVolTile.canInc ? "#ffffff" : "#707070"
                    }
                    MouseArea {
                        id: samplerIncTap
                        anchors.fill: parent
                        enabled: scSamplerVolTile.canInc
                        onClicked: scSamplerVolTile.scStepVolume(0.05)
                    }
                }
            }
        }

        Rectangle {
            id: browserTile
            objectName: "ControlCenter_Browser"
            width: 256
            height: 104
            radius: 16
            color: browserTap.pressed ? "#0f5f78" : (root.state && root.state.running ? "#153243" : "#222933")
            border {
                width: 2
                color: root.state && root.state.running ? "#00c3e3" : "#4b5563"
            }

            Column {
                anchors.centerIn: parent
                spacing: 6
                width: parent.width - 20
                visible: !root.engineMenuOpen

                Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    elide: Text.ElideRight
                    text: "Browser"
                    font: Style.fontH3
                    color: "#ffffff"
                }

                Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    elide: Text.ElideRight
                    text: root.tileDetail
                    font.pixelSize: 15
                    font.bold: true
                    color: root.state && root.state.running ? "#7ef0ff" : ((root.state && root.state.error) ? "#ffb3bd" : "#9ca3af")
                }
            }

            MouseArea {
                id: browserTap
                anchors.fill: parent
                visible: !root.engineMenuOpen
                onClicked: root.openBrowser()
            }

            Rectangle {
                objectName: "ControlCenter_BrowserEngineMenu"
                anchors.fill: parent
                visible: false
                radius: 14
                color: "#0b1118"
                border.color: "#00c3e3"
                border.width: 2
                Column {
                    anchors.fill: parent
                    anchors.margins: 6
                    spacing: 4
                    Rectangle {
                        width: parent.width
                        height: 34
                        radius: 6
                        color: engineReaderTap.pressed ? "#334155" : "#1e293b"
                        Text { anchors.centerIn: parent; text: "Reader"; color: "#ffffff"; font.pixelSize: 14; font.bold: true }
                        MouseArea { id: engineReaderTap; anchors.fill: parent; onClicked: root.chooseEngine("reader") }
                    }
                    Rectangle {
                        width: parent.width
                        height: 34
                        radius: 6
                        color: engineChromiumTap.pressed ? "#007a94" : "#00a6c7"
                        Text {
                            anchors.centerIn: parent
                            width: parent.width - 12
                            horizontalAlignment: Text.AlignHCenter
                            elide: Text.ElideRight
                            text: (root.state && root.state.runtimeInstalled) ? "NetGlide" : "NetGlide (install)"
                            color: "#0b1118"
                            font.pixelSize: 14
                            font.bold: true
                        }
                        MouseArea { id: engineChromiumTap; anchors.fill: parent; onClicked: root.chooseEngine("chromium") }
                    }
                }
            }
        }
    }

    Popup {
        id: browserPopup
        objectName: "EngineX_BrowserPopup"
        readonly property real screenW: root.Window.width > 0 ? root.Window.width : 1280
        readonly property real screenH: root.Window.height > 0 ? root.Window.height : 800
        width: screenW
        height: screenH
        x: 0
        y: 0
        padding: 0
        modal: true
        closePolicy: Popup.NoAutoClose
        background: Rectangle { color: "#08111c" }

        onOpened: {
            if (!root.windowMaximized) {
                var sw = browserPopup.screenW
                var sh = browserPopup.screenH
                if (root.windowW > sw - 20) root.windowW = sw - 20
                if (root.windowH > sh - 20) root.windowH = sh - 20
                root.windowX = Math.max(0, Math.round((sw - root.windowW) / 2))
                root.windowY = Math.max(0, Math.round((sh - root.windowH) / 2))
            }
            keyboardVisible = false
            downloadsOpen = false
            settingsOpen = false
            pollStatus()
            refreshActive()
        }
        onClosed: {
            keyboardVisible = false
            downloadsOpen = false
            settingsOpen = false
            longPressTimer.stop()
            longPressed = false
            if (root.selectionMenuOpen) root.dismissSelection()
            if (root.state && root.state.running) sendAction("minimize")
        }

        contentItem: Item {
            anchors.fill: parent

            Rectangle {
                id: browserWindow
                x: root.windowMaximized ? 0 : root.windowX
                y: root.windowMaximized ? 0 : root.windowY
                width: root.windowMaximized ? parent.width : root.windowW
                height: root.windowMaximized ? parent.height : root.windowH
                color: "#08111c"
                border.color: root.windowMaximized ? "#08111c" : "#00a5c2"
                border.width: root.windowMaximized ? 0 : 2
                clip: true

            Rectangle {
                id: titleBar
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: parent.top
                height: 32
                color: "#0b1624"
                border.color: "#22364a"
                border.width: 1

                MouseArea {
                    id: titleDragArea
                    anchors.fill: parent
                    property real startPX: 0
                    property real startPY: 0
                    property real startWX: 0
                    property real startWY: 0
                    onPressed: function(m) {
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        startPX = p.x; startPY = p.y
                        startWX = root.windowX; startWY = root.windowY
                    }
                    onPositionChanged: function(m) {
                        if (!pressed || root.windowMaximized) return
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        var maxX = Math.max(0, browserWindow.parent.width - browserWindow.width)
                        var maxY = Math.max(0, browserWindow.parent.height - browserWindow.height)
                        root.windowX = Math.max(0, Math.min(maxX, startWX + p.x - startPX))
                        root.windowY = Math.max(0, Math.min(maxY, startWY + p.y - startPY))
                    }
                }

                Text {
                    anchors.left: parent.left
                    anchors.leftMargin: 10
                    anchors.right: titleButtons.left
                    anchors.rightMargin: 8
                    anchors.verticalCenter: parent.verticalCenter
                    elide: Text.ElideRight
                    text: "NetGlide" + (root.addressText ? " — " + root.addressText : "")
                    color: "#dfe9f5"
                    font.pixelSize: 12
                    font.bold: true
                }

                Row {
                    id: titleButtons
                    anchors.right: parent.right
                    anchors.rightMargin: 4
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 4
                    Rectangle {
                        width: 32; height: 24; radius: 4
                        color: minArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "—"; font.pixelSize: 16; color: "#ffffff" }
                        MouseArea { id: minArea; anchors.fill: parent; onClicked: browserPopup.close() }
                    }
                    Rectangle {
                        width: 32; height: 24; radius: 4
                        color: maxArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: root.windowMaximized ? "▣" : "□"; font.pixelSize: 15; color: "#ffffff" }
                        MouseArea { id: maxArea; anchors.fill: parent; onClicked: root.toggleMaximize() }
                    }
                    Rectangle {
                        width: 34; height: 24; radius: 4
                        color: killArea.pressed ? "#6b1a26" : "#3a1a22"
                        Text { anchors.centerIn: parent; text: "✕"; font.pixelSize: 14; color: "#ffb3bd" }
                        MouseArea { id: killArea; anchors.fill: parent; onClicked: root.sendAction("kill", null, function() { root.readerHtml = ""; root.resetFrames(); root.refreshActive() }) }
                    }
                }
            }

            Rectangle {
                id: header
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: titleBar.bottom
                height: 54
                color: "#101c2b"

                MouseArea {
                    id: headerDragArea
                    anchors.fill: parent
                    property real startPX: 0
                    property real startPY: 0
                    property real startWX: 0
                    property real startWY: 0
                    onPressed: function(m) {
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        startPX = p.x; startPY = p.y
                        startWX = root.windowX; startWY = root.windowY
                    }
                    onPositionChanged: function(m) {
                        if (!pressed || root.windowMaximized) return
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        var maxX = Math.max(0, browserWindow.parent.width - browserWindow.width)
                        var maxY = Math.max(0, browserWindow.parent.height - browserWindow.height)
                        root.windowX = Math.max(0, Math.min(maxX, startWX + p.x - startPX))
                        root.windowY = Math.max(0, Math.min(maxY, startWY + p.y - startPY))
                    }
                }

                Row {
                    anchors.fill: parent
                    anchors.leftMargin: 8
                    anchors.rightMargin: 8
                    spacing: 6

                    Rectangle {
                        width: 38; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: homeArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "⌂"; font.pixelSize: 22; color: "#ffffff" }
                        MouseArea { id: homeArea; anchors.fill: parent; onClicked: root.goHome() }
                    }

                    Rectangle {
                        width: 38; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: backArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "‹"; font.pixelSize: 28; color: "#ffffff" }
                        MouseArea { id: backArea; anchors.fill: parent; onClicked: root.sendAction("back", null, function() { readerHtml = ""; root.refreshActive() }) }
                    }
                    Rectangle {
                        width: 38; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: fwdArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "›"; font.pixelSize: 28; color: "#ffffff" }
                        MouseArea { id: fwdArea; anchors.fill: parent; onClicked: root.sendAction("forward", null, function() { readerHtml = ""; root.refreshActive() }) }
                    }
                    Rectangle {
                        width: 38; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: reloadArea.pressed ? "#22506a" : "#1b2d42"
                        Canvas {
                            id: reloadIcon
                            width: 24; height: 24
                            anchors.centerIn: parent
                            onPaint: {
                                var ctx = getContext("2d")
                                ctx.clearRect(0, 0, 24, 24)
                                ctx.strokeStyle = "#ffffff"
                                ctx.fillStyle = "#ffffff"
                                ctx.lineWidth = 2.6
                                ctx.lineCap = "round"
                                ctx.beginPath()
                                ctx.arc(12, 12, 7, Math.PI * 0.35, Math.PI * 1.7, false)
                                ctx.stroke()
                                var ax = 12 + 7 * Math.cos(Math.PI * 0.35)
                                var ay = 12 + 7 * Math.sin(Math.PI * 0.35)
                                ctx.beginPath()
                                ctx.moveTo(ax - 5, ay - 1)
                                ctx.lineTo(ax + 1, ay - 2)
                                ctx.lineTo(ax - 1, ay + 4)
                                ctx.closePath()
                                ctx.fill()
                            }
                        }
                        MouseArea { id: reloadArea; anchors.fill: parent; onClicked: root.sendAction("reload", null, function() { readerHtml = ""; root.refreshActive() }) }
                    }

                    Rectangle {
                        width: Math.max(220, parent.width - 950)
                        height: 38
                        anchors.verticalCenter: parent.verticalCenter
                        radius: 8
                        color: "#0a1420"
                        border.color: addressBar.activeFocus ? "#00c3e3" : "#24364b"
                        border.width: 1

                        Text {
                            id: addrLock
                            anchors.left: parent.left
                            anchors.leftMargin: 8
                            anchors.verticalCenter: parent.verticalCenter
                            text: root.addressText.indexOf("https://") === 0 ? "🔒" : (root.addressText.indexOf("http://") === 0 ? "⚠" : "🔍")
                            color: root.addressText.indexOf("https://") === 0 ? "#7ef0ff" : (root.addressText.indexOf("http://") === 0 ? "#ffd166" : "#8fa6bf")
                            font.pixelSize: 13
                        }

                        TextInput {
                            id: addressBar
                            objectName: "EngineX_BrowserAddress"
                            anchors.fill: parent
                            anchors.leftMargin: 30
                            anchors.rightMargin: 10
                            verticalAlignment: TextInput.AlignVCenter
                            color: "#ffffff"
                            font.pixelSize: 17
                            selectByMouse: true
                            clip: true
                            text: root.addressText
                            onTextChanged: if (text !== root.addressText) root.addressText = text
                            onActiveFocusChanged: if (activeFocus) root.keyboardVisible = true
                            onAccepted: root.navigate(text)
                        }
                    }

                    Rectangle {
                        width: 48; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: goArea.pressed ? "#008ba3" : "#00a5c2"
                        Text { anchors.centerIn: parent; text: "Go"; color: "#ffffff"; font.bold: true; font.pixelSize: 15 }
                        MouseArea { id: goArea; anchors.fill: parent; onClicked: root.navigate(root.addressText) }
                    }

                    Rectangle {
                        width: 44; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: bmArea.pressed ? "#22506a" : (root.isBookmarked() ? "#0d5a78" : "#1b2d42")
                        Text { anchors.centerIn: parent; text: root.isBookmarked() ? "★" : "☆"; font.pixelSize: 22; color: "#ffd166" }
                        MouseArea { id: bmArea; anchors.fill: parent; onClicked: root.toggleBookmark() }
                    }

                    Rectangle {
                        width: 38; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: setArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "⋮"; font.pixelSize: 22; color: "#ffffff" }
                        MouseArea { id: setArea; anchors.fill: parent; onClicked: root.openSettings() }
                    }

                    Rectangle {
                        width: 46; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: dlArea.pressed ? "#22506a" : ((root.state && root.state.pendingDownloads && root.state.pendingDownloads.length > 0) ? "#5a2a2a" : "#1b2d42")
                        Text { anchors.centerIn: parent; text: "DL"; font.pixelSize: 13; font.bold: true; color: "#ffffff" }
                        MouseArea { id: dlArea; anchors.fill: parent; onClicked: root.openDownloads() }
                    }

                    Rectangle {
                        width: 52; height: 38; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: kbArea.pressed ? "#22506a" : (root.keyboardVisible ? "#0d5a78" : "#1b2d42")
                        Text { anchors.centerIn: parent; text: "⌨"; font.pixelSize: 20; color: "#ffffff" }
                        MouseArea { id: kbArea; anchors.fill: parent; onClicked: root.keyboardVisible = !root.keyboardVisible }
                    }
                }
            }

            Rectangle {
                id: findBar
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: header.bottom
                height: root.findVisible ? 36 : 0
                visible: root.findVisible
                color: "#101c2b"
                Row {
                    anchors.fill: parent
                    anchors.leftMargin: 8
                    anchors.rightMargin: 8
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 6
                    Text { text: "Find"; color: "#a9bdd4"; font.pixelSize: 13 }
                    Rectangle {
                        width: parent.width - 180; height: 28; radius: 4
                        color: "#0a1420"
                        TextInput {
                            id: findInput
                            anchors.fill: parent
                            anchors.leftMargin: 8
                            anchors.rightMargin: 6
                            verticalAlignment: TextInput.AlignVCenter
                            color: "#ffffff"
                            font.pixelSize: 13
                            text: root.findText
                            onTextChanged: { root.findText = text; root.findInPage(text) }
                            onAccepted: addressBar.focus = false
                        }
                    }
                    Text {
                        id: findCountText
                        text: root.findCount
                        color: "#8fa6bf"
                        font.pixelSize: 12
                        width: 60
                    }
                    Rectangle {
                        width: 30; height: 28; radius: 4
                        color: findCloseArea.pressed ? "#22506a" : "#1b2d42"
                        Text { anchors.centerIn: parent; text: "✕"; color: "#ffffff"; font.pixelSize: 14 }
                        MouseArea { id: findCloseArea; anchors.fill: parent; onClicked: root.toggleFind() }
                    }
                }
            }

            Rectangle {
                id: tabBar
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: findBar.bottom
                height: 40
                color: "#0b1624"

                Row {
                    anchors.fill: parent
                    anchors.leftMargin: 8
                    anchors.rightMargin: 8
                    spacing: 6

                    Repeater {
                        model: (root.state && root.state.tabs) ? root.state.tabs : []
                        delegate: Rectangle {
                            readonly property bool active: modelData.id === (root.state ? root.state.activeTab : "")
                            width: 190
                            height: 32
                            anchors.verticalCenter: parent.verticalCenter
                            radius: 6
                            color: active ? "#1a3d58" : "#122133"
                            border.color: active ? "#00a5c2" : "#22364a"
                            border.width: 1
                            Text {
                                anchors.left: parent.left
                                anchors.leftMargin: 8
                                anchors.right: parent.right
                                anchors.rightMargin: 24
                                anchors.verticalCenter: parent.verticalCenter
                                elide: Text.ElideRight
                                text: (modelData.title && modelData.title.length > 0) ? modelData.title : (modelData.url || "New tab")
                                color: active ? "#ffffff" : "#a9bdd4"
                                font.pixelSize: 13
                            }
                            MouseArea {
                                anchors.fill: parent
                                onClicked: {
                                    root.lastTabKey = ""
                                    root.readerHtml = ""
                                    root.sendAction("activate_tab", { tab: modelData.id }, function() { root.refreshActive() })
                                }
                            }
                            Rectangle {
                                x: parent.width - 24; y: 4; width: 20; height: 24; radius: 4
                                color: closeArea.pressed ? "#5a2430" : "transparent"
                                Text { anchors.centerIn: parent; text: "×"; color: "#c8d7e8"; font.pixelSize: 16 }
                                MouseArea {
                                    id: closeArea
                                    anchors.fill: parent
                                    onClicked: {
                                        root.lastTabKey = ""
                                        root.readerHtml = ""
                                        root.sendAction("close_tab", { tab: modelData.id }, function(v) {
                                            root.refreshActive()
                                            if (v && (!v.tabs || v.tabs.length === 0)) root.sendAction("new_tab", { url: root.homePage }, function() { root.refreshActive() })
                                        })
                                    }
                                }
                            }
                        }
                    }

                    Rectangle {
                        visible: !(root.state && root.state.tabs && root.state.settings && (root.state.tabs.length >= Math.min(2, root.state.settings.maxTabs || 2)))
                        width: 34; height: 32; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: newTabArea.pressed ? "#22506a" : "#122133"
                        Text { anchors.centerIn: parent; text: "+"; color: "#ffffff"; font.pixelSize: 22 }
                        MouseArea {
                            id: newTabArea
                            anchors.fill: parent
                            onClicked: {
                                root.lastTabKey = ""
                                root.readerHtml = ""
                                root.sendAction("new_tab", { url: root.homePage }, function() { root.refreshActive() })
                            }
                        }
                    }

                    Item { width: 8; height: 1 }

                    Rectangle {
                        visible: root.state && root.state.runtimeInstalled === false
                        width: 190; height: 32; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: installArea.pressed ? "#22506a" : "#2b3f2a"
                        Text {
                            anchors.centerIn: parent
                            elide: Text.ElideRight
                            width: parent.width - 10
                            horizontalAlignment: Text.AlignHCenter
                            text: (root.state && root.state.install && root.state.install.installing) ? ("Installing NetGlide " + root.state.install.done + "/" + root.state.install.total) : "Install NetGlide engine"
                            color: "#c9f5cb"
                            font.pixelSize: 12
                        }
                        MouseArea {
                            id: installArea
                            anchors.fill: parent
                            enabled: !(root.state && root.state.install && root.state.install.installing)
                            onClicked: root.sendAction("install_runtime")
                        }
                    }

                    Rectangle {
                        visible: false
                        width: 126; height: 32; anchors.verticalCenter: parent.verticalCenter; radius: 6
                        color: switchEngArea.pressed ? "#22506a" : "#122133"
                        border.color: "#22364a"
                        Text {
                            anchors.centerIn: parent
                            width: parent.width - 8
                            horizontalAlignment: Text.AlignHCenter
                            elide: Text.ElideRight
                            text: (root.state && root.state.engine === "chromium") ? "Use Reader" : "Use NetGlide"
                            color: "#ffffff"
                            font.pixelSize: 11
                        }
                        MouseArea {
                            id: switchEngArea
                            anchors.fill: parent
                            onClicked: {
                                if (root.state && root.state.engine === "chromium") root.startEngine("reader")
                                else root.chooseEngine("chromium")
                            }
                        }
                    }

                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        text: "Ch"
                        color: "#8fa6bf"
                        font.pixelSize: 12
                    }
                    Repeater {
                        model: [1, 2, 3, 4]
                        delegate: Rectangle {
                            readonly property bool selected: !!(root.state && root.state.settings && root.state.settings.channel === modelData)
                            width: 30; height: 30; anchors.verticalCenter: parent.verticalCenter; radius: 5
                            color: selected ? "#0d5a78" : "#122133"
                            border.color: selected ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: String(modelData); color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea {
                                anchors.fill: parent
                                onClicked: root.sendAction("set_channel", { channel: modelData })
                            }
                        }
                    }
                    Item { width: 4; height: 1 }
                    Rectangle {
                        width: 34; height: 30; anchors.verticalCenter: parent.verticalCenter; radius: 5
                        color: muteArea.pressed ? "#22506a" : (root.state && root.state.settings && root.state.settings.muted ? "#5a2a2a" : "#122133")
                        Text { anchors.centerIn: parent; text: root.state && root.state.settings && root.state.settings.muted ? "🔇" : "🔊"; font.pixelSize: 14 }
                        MouseArea { id: muteArea; anchors.fill: parent; onClicked: root.sendAction("set_muted", { muted: !(root.state && root.state.settings && root.state.settings.muted) }) }
                    }
                }
            }

            Rectangle {
                id: notice
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: tabBar.bottom
                height: visible ? Math.min(130, 30 + Math.floor(Math.max(0, currentError().length - 100) / 90) * 16) : 0
                visible: root.helperOnline && currentError().length > 0
                color: "#4a151d"
                Text {
                    anchors.fill: parent
                    anchors.leftMargin: 10
                    anchors.rightMargin: 10
                    verticalAlignment: Text.AlignVCenter
                    wrapMode: Text.Wrap
                    text: root.currentError()
                    color: "#ffb3bd"
                    font.pixelSize: 12
                }
            }

            Rectangle {
                id: savePwdBanner
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: notice.bottom
                height: root.passwordSaveVisible ? 56 : 0
                visible: root.passwordSaveVisible
                color: "#3a2a15"
                border.color: "#7a5a2a"
                border.width: 1
                Column {
                    anchors.fill: parent
                    anchors.margins: 8
                    spacing: 4
                    Text {
                        width: parent.width - 160
                        wrapMode: Text.Wrap
                        text: "Save password for " + root.saveOrigin + (root.saveUsername ? " (" + root.saveUsername + ")" : "")
                        color: "#ffffff"
                        font.pixelSize: 13
                    }
                    Row {
                        spacing: 6
                        TextInput {
                            width: 180
                            echoMode: root.savePasswordText ? TextInput.Password : TextInput.Normal
                            text: root.savePasswordText
                            onTextChanged: if (text !== root.savePasswordText) root.savePasswordText = text
                            font.pixelSize: 13
                            color: "#ffffff"
                        }
                        Rectangle {
                            width: 80; height: 34; radius: 6
                            color: savePwdOkArea.pressed ? "#0d5a78" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Save"; color: "#ffffff"; font.pixelSize: 13; font.bold: true }
                            MouseArea { id: savePwdOkArea; anchors.fill: parent; onClicked: root.savePassword() }
                        }
                        Rectangle {
                            width: 70; height: 34; radius: 6
                            color: savePwdNoArea.pressed ? "#5a2430" : "#3a1a22"
                            Text { anchors.centerIn: parent; text: "Not now"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: savePwdNoArea; anchors.fill: parent; onClicked: root.dismissSave() }
                        }
                    }
                }
            }

            Item {
                id: pageArea
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: notice.bottom
                anchors.bottom: parent.bottom
                clip: true

                Rectangle {
                    anchors.fill: parent
                    color: "#0b1220"
                }

                Text {
                    id: offlineNotice
                    anchors.centerIn: parent
                    width: parent.width - 80
                    horizontalAlignment: Text.AlignHCenter
                    wrapMode: Text.Wrap
                    visible: !root.helperOnline
                    text: "Web Browser helper is offline. Enable the mod in the Web Console and open this tile again."
                    color: "#ffb3bd"
                    font.pixelSize: 20
                }

                Rectangle {
                    id: stoppedPane
                    anchors.centerIn: parent
                    width: Math.min(640, parent.width - 80)
                    height: 190
                    radius: 12
                    color: "#101c2b"
                    border.color: "#24364b"
                    visible: root.helperOnline && root.state && !root.state.running
                    Column {
                        anchors.centerIn: parent
                        spacing: 14
                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: "Browser is stopped"; color: "#ffffff"; font.pixelSize: 22; font.bold: true }
                        Text { anchors.horizontalCenter: parent.horizontalCenter; text: "Tabs and bookmarks are kept in the session."; color: "#a9bdd4"; font.pixelSize: 14 }
                        Rectangle {
                            width: 170; height: 44; radius: 8; color: startArea.pressed ? "#008ba3" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Start browser"; color: "#ffffff"; font.pixelSize: 16; font.bold: true }
                            MouseArea { id: startArea; anchors.fill: parent; onClicked: root.openBrowser() }
                        }
                    }
                }

                Flickable {
                    id: readerFlick
                    anchors.fill: parent
                    anchors.margins: 12
                    visible: root.helperOnline && root.state && root.state.running && root.state.engine === "reader"
                    contentWidth: width
                    contentHeight: readerText.paintedHeight + 20
                    clip: true
                    boundsBehavior: Flickable.StopAtBounds

                    Text {
                        id: readerText
                        width: readerFlick.width
                        text: root.readerHtml.length > 0 ? root.readerHtml : "<p>Loading…</p>"
                        textFormat: Text.RichText
                        wrapMode: Text.Wrap
                        color: "#dfe9f5"
                        font.pixelSize: Math.max(11, Math.round(17 * ((root.state && root.state.settings && root.state.settings.zoom) ? root.state.settings.zoom : 100) / 100))
                        lineHeight: 1.25
                        onLinkActivated: function(link) { root.navigate(link) }
                    }
                }

                Item {
                    id: chromiumLayer
                    anchors.fill: parent
                    visible: root.helperOnline && root.state && root.state.running && root.state.engine === "chromium"

                    Image {
                        id: frameA
                        anchors.fill: parent
                        visible: false
                        fillMode: Image.Stretch
                        smooth: false
                        asynchronous: true
                        cache: false
                        source: root.frameUrlA
                        onStatusChanged: {
                            if (status === Image.Ready) root.frameReady("A")
                            else if (status === Image.Error) { root.frameFailed("A"); root.frameUrlA = "" }
                        }
                    }

                    Image {
                        id: frameB
                        anchors.fill: parent
                        visible: false
                        fillMode: Image.Stretch
                        smooth: false
                        asynchronous: true
                        cache: false
                        source: root.frameUrlB
                        onStatusChanged: {
                            if (status === Image.Ready) root.frameReady("B")
                            else if (status === Image.Error) { root.frameFailed("B"); root.frameUrlB = "" }
                        }
                    }

                    MouseArea {
                        id: pageMouse
                        anchors.fill: parent
                        preventStealing: true
                        property bool down: false
                        onPressed: function(m) {
                            down = true
                            root.longPressed = false
                            root.pulling = false
                            root.pointerMoved = false
                            root.pullStartY = m.y
                            root.pressScreenX = m.x
                            root.pressScreenY = m.y
                            root.pressNormX = m.x / Math.max(1, pageMouse.width)
                            root.pressNormY = m.y / Math.max(1, pageMouse.height)
                            longPressTimer.restart()
                            root.sendInput({ kind: "down", x: root.pressNormX, y: root.pressNormY })
                        }
                        onPositionChanged: function(m) {
                            if (!down) return
                            if (root.longPressed) return
                            var ddx = m.x - root.pressScreenX
                            var ddy = m.y - root.pressScreenY
                            if (ddx * ddx + ddy * ddy > 225) {
                                root.pointerMoved = true
                                longPressTimer.stop()
                            }
                            var nx = m.x / Math.max(1, pageMouse.width)
                            var ny = m.y / Math.max(1, pageMouse.height)
                            root.queueTouchMove(nx, ny)
                            var dy = m.y - root.pullStartY
                            if (dy > 90 && dy > 0) root.pulling = true
                            if (dy < 20) root.pulling = false
                        }
                        onReleased: function(m) {
                            down = false
                            longPressTimer.stop()
                            moveFlushTimer.stop()
                            root.hasPendingMove = false
                            root.pendingMove = false
                            if (root.longPressed) {
                                root.longPressed = false
                                return
                            }
                            var nx = m.x / Math.max(1, pageMouse.width)
                            var ny = m.y / Math.max(1, pageMouse.height)
                            root.sendInput({ kind: "up", x: nx, y: ny, focus: !root.pointerMoved })
                            if (root.pulling) {
                                root.pulling = false
                                root.sendAction("pull_refresh", null, function() { root.readerHtml = ""; root.refreshActive() })
                            }
                        }
                        onCanceled: {
                            down = false
                            longPressTimer.stop()
                            moveFlushTimer.stop()
                            root.hasPendingMove = false
                            root.pendingMove = false
                            root.longPressed = false
                        }
                        onWheel: function(wheel) {
                            if (wheel.angleDelta.y !== 0) root.sendInput({ kind: "scroll", dy: wheel.angleDelta.y * -0.6 })
                            wheel.accepted = true
                        }
                    }
                }
            }

            MouseArea {
                id: selectionBackdrop
                anchors.fill: parent
                visible: root.selectionMenuOpen
                z: 44
                onClicked: root.dismissSelection()
            }

            Rectangle {
                id: selectionMenu
                visible: root.selectionMenuOpen
                z: 45
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: root.keyboardVisible ? keyboardPanel.top : parent.bottom
                anchors.bottomMargin: 14
                width: Math.min(760, parent.width - 40)
                height: 104
                radius: 10
                color: "#101c2b"
                border.color: "#00a5c2"
                border.width: 1
                Column {
                    anchors.fill: parent
                    anchors.margins: 10
                    spacing: 8
                    Text {
                        width: parent.width
                        elide: Text.ElideRight
                        text: root.selectionText.length > 0 ? ("\"" + root.selectionText.substring(0, 160) + "\"") : (root.selectionLink.length > 0 ? root.selectionLink : (root.selectionEditable ? "Form field — paste or select all" : "Selected"))
                        color: "#ffffff"
                        font.pixelSize: 13
                    }
                    Row {
                        spacing: 8
                        Rectangle {
                            visible: root.selectionText.length > 0
                            width: 96; height: 38; radius: 6
                            color: copyTxtArea.pressed ? "#008ba3" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Copy"; color: "#ffffff"; font.pixelSize: 13; font.bold: true }
                            MouseArea { id: copyTxtArea; anchors.fill: parent; onClicked: root.copySelectionText() }
                        }
                        Rectangle {
                            visible: root.selectionLink.length > 0
                            width: 110; height: 38; radius: 6
                            color: copyLinkArea.pressed ? "#008ba3" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Copy link"; color: "#ffffff"; font.pixelSize: 13; font.bold: true }
                            MouseArea { id: copyLinkArea; anchors.fill: parent; onClicked: root.copySelectionLink() }
                        }
                        Rectangle {
                            width: 120; height: 38; radius: 6
                            color: selAllArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Select all"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: selAllArea; anchors.fill: parent; onClicked: root.selectAllText() }
                        }
                        Rectangle {
                            visible: !!(root.state && root.state.clipboard && root.state.clipboard.length > 0)
                            width: 96; height: 38; radius: 6
                            color: pasteArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Paste"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: pasteArea; anchors.fill: parent; onClicked: root.pasteClipboard() }
                        }
                        Rectangle {
                            width: 96; height: 38; radius: 6
                            color: selCancelArea.pressed ? "#5a2430" : "#3a1a22"
                            Text { anchors.centerIn: parent; text: "Cancel"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: selCancelArea; anchors.fill: parent; onClicked: root.dismissSelection() }
                        }
                    }
                }
            }

            Rectangle {
                id: settingsPanel
                visible: root.settingsOpen
                z: 31
                anchors.top: header.bottom
                anchors.right: parent.right
                anchors.topMargin: 8
                anchors.rightMargin: 8
                width: Math.min(680, parent.width - 16)
                height: Math.min(600, parent.height - 100)
                radius: 10
                color: "#101c2b"
                border.color: "#24364b"
                border.width: 1

                Flickable {
                    anchors.fill: parent
                    anchors.margins: 12
                    contentWidth: width
                    contentHeight: settingsCol.height
                    clip: true
                    boundsBehavior: Flickable.StopAtBounds

                    Column {
                        id: settingsCol
                        width: parent.width
                        spacing: 8

                        Row {
                            width: parent.width
                            spacing: 8
                            Text {
                                width: parent.width - 80
                                text: "Browser settings"
                                color: "#ffffff"
                                font.pixelSize: 17
                                font.bold: true
                            }
                            Rectangle {
                                width: 70; height: 30; radius: 6
                                color: setCloseArea.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: "Close"; color: "#ffffff"; font.pixelSize: 13 }
                                MouseArea { id: setCloseArea; anchors.fill: parent; onClicked: root.settingsOpen = false }
                            }
                        }

                    Row {
                        spacing: 8
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Zoom"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Rectangle {
                            width: 34; height: 30; radius: 6
                            color: zoomOutArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "−"; color: "#ffffff"; font.pixelSize: 18 }
                            MouseArea { id: zoomOutArea; anchors.fill: parent; onClicked: root.setZoom(((root.state && root.state.settings && root.state.settings.zoom) ? root.state.settings.zoom : 100) - 10) }
                        }
                        Text { anchors.verticalCenter: parent.verticalCenter; width: 56; horizontalAlignment: Text.AlignHCenter; text: ((root.state && root.state.settings && root.state.settings.zoom) ? root.state.settings.zoom : 100) + "%"; color: "#ffffff"; font.pixelSize: 13 }
                        Rectangle {
                            width: 34; height: 30; radius: 6
                            color: zoomInArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "+"; color: "#ffffff"; font.pixelSize: 18 }
                            MouseArea { id: zoomInArea; anchors.fill: parent; onClicked: root.setZoom(((root.state && root.state.settings && root.state.settings.zoom) ? root.state.settings.zoom : 100) + 10) }
                        }
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Site:"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Rectangle {
                            width: 92; height: 30; radius: 6
                            color: (root.state && root.state.settings && root.state.settings.siteMode !== "desktop") ? "#0d5a78" : "#1b2d42"
                            border.color: (root.state && root.state.settings && root.state.settings.siteMode !== "desktop") ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: "Portable"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.setSiteMode("mobile") }
                        }
                        Rectangle {
                            width: 86; height: 30; radius: 6
                            color: (root.state && root.state.settings && root.state.settings.siteMode === "desktop") ? "#0d5a78" : "#1b2d42"
                            border.color: (root.state && root.state.settings && root.state.settings.siteMode === "desktop") ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: "PC"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.setSiteMode("desktop") }
                        }
                    }
                    Row {
                        spacing: 8
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Search"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Repeater {
                            model: [{ id: "google", label: "Google" }, { id: "duckduckgo", label: "DuckDuckGo" }, { id: "bing", label: "Bing" }]
                            delegate: Rectangle {
                                readonly property bool active: !!(root.state && root.state.settings && root.state.settings.searchEngine === modelData.id)
                                width: 104; height: 30; radius: 6
                                color: active ? "#0d5a78" : "#1b2d42"
                                border.color: active ? "#00c3e3" : "#22364a"
                                Text { anchors.centerIn: parent; text: modelData.label; color: "#ffffff"; font.pixelSize: 12 }
                                MouseArea { anchors.fill: parent; onClicked: root.setSearchEngine(modelData.id) }
                            }
                        }
                    }
                    Text {
                        width: parent.width
                        elide: Text.ElideRight
                        text: "Home page: " + root.homePage
                        color: "#8fa6bf"
                        font.pixelSize: 11
                    }
                    Row {
                        spacing: 6
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Audio"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Repeater {
                            model: [{ id: "muted", label: "Mute" }, { id: "headphones", label: "Headphones" }, { id: "slip", label: "Slip" }, { id: "mixer", label: "Mixer" }]
                            delegate: Rectangle {
                                readonly property bool active: root.state && root.state.settings && root.state.settings.audioMode === modelData.id
                                width: 96; height: 28; radius: 6
                                color: active ? "#0d5a78" : "#1b2d42"
                                border.color: active ? "#00c3e3" : "#22364a"
                                Text { anchors.centerIn: parent; text: modelData.label; color: "#ffffff"; font.pixelSize: 11 }
                                MouseArea { anchors.fill: parent; onClicked: root.setAudioMode(modelData.id) }
                            }
                        }
                    }
                    Row {
                        spacing: 6
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Quality"; color: "#a9bdd4"; font.pixelSize: 11 }
                        Repeater {
                            model: [144, 240, 360]
                            delegate: Rectangle {
                                readonly property bool active: root.state && root.state.settings && root.state.settings.quality === modelData
                                width: 64; height: 26; radius: 5
                                color: active ? "#0d5a78" : "#1b2d42"
                                border.color: active ? "#00c3e3" : "#22364a"
                                Text { anchors.centerIn: parent; text: String(modelData) + "p"; color: "#ffffff"; font.pixelSize: 11 }
                                MouseArea { anchors.fill: parent; onClicked: root.setQuality(modelData) }
                            }
                        }
                    }
                    Text {
                        width: parent.width
                        text: "About"
                        color: "#a9bdd4"
                        font.pixelSize: 13
                        font.bold: true
                    }
                    Text {
                        width: parent.width
                        wrapMode: Text.Wrap
                        text: "Web Browser 1.0.0\nAuthor: DJPD66 - Piotr D.\nLicense: GPL-3.0-or-later.\nThe NetGlide engine is based on Chromium (Chromium headless shell) and is distributed under its BSD-style licenses."
                        color: "#8fa6bf"
                        font.pixelSize: 11
                    }

                    Text {
                        width: parent.width
                        text: "Clear browsing data"
                        color: "#a9bdd4"
                        font.pixelSize: 13
                        font.bold: true
                    }
                    Row {
                        spacing: 10
                        Rectangle {
                            width: 120; height: 32; radius: 6
                            color: root.clearHistorySel ? "#0d5a78" : "#1b2d42"
                            border.color: root.clearHistorySel ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: (root.clearHistorySel ? "✓ " : "") + "History"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.clearHistorySel = !root.clearHistorySel }
                        }
                        Rectangle {
                            width: 160; height: 32; radius: 6
                            color: root.clearCookiesSel ? "#0d5a78" : "#1b2d42"
                            border.color: root.clearCookiesSel ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: (root.clearCookiesSel ? "✓ " : "") + "Cookies & site data"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.clearCookiesSel = !root.clearCookiesSel }
                        }
                        Rectangle {
                            width: 120; height: 32; radius: 6
                            color: root.clearCacheSel ? "#0d5a78" : "#1b2d42"
                            border.color: root.clearCacheSel ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: (root.clearCacheSel ? "✓ " : "") + "Cache"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.clearCacheSel = !root.clearCacheSel }
                        }
                        Rectangle {
                            width: 140; height: 32; radius: 6
                            color: root.clearSessionSel ? "#0d5a78" : "#1b2d42"
                            border.color: root.clearSessionSel ? "#00c3e3" : "#22364a"
                            Text { anchors.centerIn: parent; text: (root.clearSessionSel ? "✓ " : "") + "Tabs / session"; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.clearSessionSel = !root.clearSessionSel }
                        }
                    }
                    Text {
                        width: parent.width
                        wrapMode: Text.Wrap
                        text: "Cookies & site data clears the NetGlide profile (logins, cookies, site storage, cache). Cache alone clears cached files. Tabs/session closes open tabs and removes the saved session."
                        color: "#8fa6bf"
                        font.pixelSize: 11
                    }
                    Row {
                        spacing: 8
                        Rectangle {
                            width: 150; height: 36; radius: 6
                            color: clearNowArea.pressed ? "#6b1a26" : "#8a2a35"
                            Text { anchors.centerIn: parent; text: "Clear selected"; color: "#ffffff"; font.pixelSize: 14; font.bold: true }
                            MouseArea { id: clearNowArea; anchors.fill: parent; onClicked: root.runClearData() }
                        }
                        Rectangle {
                            width: 130; height: 36; radius: 6
                            color: clearHistArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Clear history only"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: clearHistArea; anchors.fill: parent; onClicked: root.clearHistoryOnly() }
                        }
                        Text {
                            anchors.verticalCenter: parent.verticalCenter
                            text: "Downloads: " + ((root.state && root.state.downloadDir) ? root.state.downloadDir : "not set")
                            color: "#a9bdd4"
                            font.pixelSize: 11
                            elide: Text.ElideRight
                            width: 250
                        }
                    }

                    Row {
                        spacing: 8
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Save passwords"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Rectangle {
                            width: 44; height: 28; radius: 14
                            color: (root.state && root.state.settings && root.state.settings.savePasswords) ? "#0d5a78" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: (root.state && root.state.settings && root.state.settings.savePasswords) ? "✓" : ""; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.sendAction("set_save_passwords", { savePasswords: !(root.state && root.state.settings && root.state.settings.savePasswords) }, function() { root.pollStatus() }) }
                        }
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Saved: " + root.passwords.length; color: "#8fa6bf"; font.pixelSize: 11 }
                    }
                    Row {
                        spacing: 8
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "Clear data on exit"; color: "#a9bdd4"; font.pixelSize: 13 }
                        Rectangle {
                            width: 44; height: 28; radius: 14
                            color: (root.state && root.state.settings && root.state.settings.clearOnExit) ? "#0d5a78" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: (root.state && root.state.settings && root.state.settings.clearOnExit) ? "✓" : ""; color: "#ffffff"; font.pixelSize: 12 }
                            MouseArea { anchors.fill: parent; onClicked: root.toggleClearOnExit() }
                        }
                        Text { anchors.verticalCenter: parent.verticalCenter; text: "history, cookies, cache, tabs on Kill (passwords/bookmarks kept)"; color: "#8fa6bf"; font.pixelSize: 11 }
                    }
                    Column {
                        id: pwdList
                        width: parent.width
                        spacing: 2
                        visible: root.passwords.length > 0
                        Repeater {
                            model: root.passwords
                            delegate: Rectangle {
                                width: pwdList.width
                                height: 32; radius: 4
                                color: pwdRowArea.pressed ? "#22506a" : "#152536"
                                border.color: "#22364a"
                                Text {
                                    anchors.left: parent.left
                                    anchors.leftMargin: 8
                                    anchors.verticalCenter: parent.verticalCenter
                                    elide: Text.ElideRight
                                    width: parent.width - 70
                                    text: modelData.origin + (modelData.username ? " · " + modelData.username : "")
                                    color: "#ffffff"
                                    font.pixelSize: 12
                                }
                                Rectangle {
                                    width: 26; height: 26; radius: 4
                                    anchors.right: parent.right
                                    anchors.rightMargin: 4
                                    anchors.verticalCenter: parent.verticalCenter
                                    color: pwdDelArea.pressed ? "#5a2430" : "#2a1a22"
                                    Text { anchors.centerIn: parent; text: "×"; color: "#ffb3bd"; font.pixelSize: 14 }
                                    MouseArea { id: pwdDelArea; anchors.fill: parent; onClicked: root.deletePassword(modelData.id) }
                                }
                                MouseArea { id: pwdRowArea; anchors.fill: parent; onClicked: {} }
                            }
                        }
                    }
                        Row {
                            visible: root.passwords.length > 0
                            spacing: 8
                            Rectangle {
                                width: 110; height: 32; radius: 6
                                color: clearPwdArea.pressed ? "#6b1a26" : "#8a2a35"
                                Text { anchors.centerIn: parent; text: "Clear all passwords"; color: "#ffffff"; font.pixelSize: 12; font.bold: true }
                                MouseArea { id: clearPwdArea; anchors.fill: parent; onClicked: root.clearAllPasswords() }
                            }
                        }

                        Text {
                            width: parent.width
                            text: "Bookmarks (" + (((root.state && root.state.bookmarks) ? root.state.bookmarks.length : 0)) + ")"
                            color: "#a9bdd4"
                            font.pixelSize: 13
                            font.bold: true
                        }
                        Column {
                            id: bmList
                            width: parent.width
                            spacing: 2
                            visible: !!(root.state && root.state.bookmarks && root.state.bookmarks.length > 0)
                            Repeater {
                                model: (root.state && root.state.bookmarks) ? root.state.bookmarks : []
                                delegate: Rectangle {
                                    width: bmList.width
                                    height: 34; radius: 4
                                    color: bmRowArea.pressed ? "#22506a" : "#152536"
                                    border.color: "#22364a"
                                    Text {
                                        anchors.left: parent.left
                                        anchors.leftMargin: 8
                                        anchors.right: parent.right
                                        anchors.rightMargin: 34
                                        anchors.verticalCenter: parent.verticalCenter
                                        elide: Text.ElideRight
                                        text: (modelData.title || modelData.url) + "  ·  " + modelData.url
                                        color: "#ffffff"
                                        font.pixelSize: 12
                                    }
                                    Rectangle {
                                        width: 26; height: 26; radius: 4
                                        anchors.right: parent.right
                                        anchors.rightMargin: 4
                                        anchors.verticalCenter: parent.verticalCenter
                                        color: bmDelArea.pressed ? "#5a2430" : "#2a1a22"
                                        Text { anchors.centerIn: parent; text: "×"; color: "#ffb3bd"; font.pixelSize: 14 }
                                        MouseArea { id: bmDelArea; anchors.fill: parent; onClicked: root.removeBookmark(modelData.url) }
                                    }
                                    MouseArea { id: bmRowArea; anchors.fill: parent; onClicked: root.openBookmark(modelData.url) }
                                }
                            }
                        }
                        Row {
                            visible: !!(root.state && root.state.bookmarks && root.state.bookmarks.length > 0)
                            spacing: 8
                            Rectangle {
                                width: 110; height: 32; radius: 6
                                color: clearBmArea.pressed ? "#6b1a26" : "#8a2a35"
                                Text { anchors.centerIn: parent; text: "Clear all bookmarks"; color: "#ffffff"; font.pixelSize: 12; font.bold: true }
                                MouseArea { id: clearBmArea; anchors.fill: parent; onClicked: root.clearAllBookmarks() }
                            }
                        }

                        Text {
                        width: parent.width
                        text: "History (" + root.historyItems.length + ")"
                        color: "#a9bdd4"
                        font.pixelSize: 13
                        font.bold: true
                    }
                    Column {
                        id: histList
                        width: parent.width
                        spacing: 4
                            Text {
                                visible: root.historyItems.length === 0
                                text: "No history yet"
                                color: "#8fa6bf"
                                font.pixelSize: 13
                            }
                            Repeater {
                                model: root.historyItems
                                delegate: Rectangle {
                                    width: histList.width
                                    height: 46
                                    radius: 6
                                    color: histRowArea.pressed ? "#22506a" : "#152536"
                                    border.color: "#22364a"
                                    border.width: 1
                                    Text {
                                        anchors.left: parent.left
                                        anchors.leftMargin: 10
                                        anchors.right: parent.right
                                        anchors.rightMargin: 46
                                        anchors.top: parent.top
                                        anchors.topMargin: 5
                                        elide: Text.ElideRight
                                        text: modelData.title || modelData.url
                                        color: "#ffffff"
                                        font.pixelSize: 13
                                    }
                                    Text {
                                        anchors.left: parent.left
                                        anchors.leftMargin: 10
                                        anchors.right: parent.right
                                        anchors.rightMargin: 46
                                        anchors.bottom: parent.bottom
                                        anchors.bottomMargin: 5
                                        elide: Text.ElideRight
                                        text: modelData.url
                                        color: "#8fa6bf"
                                        font.pixelSize: 11
                                    }
                                    MouseArea {
                                        id: histRowArea
                                        anchors.fill: parent
                                        onClicked: root.openHistoryItem(modelData.url)
                                    }
                                    Rectangle {
                                        anchors.right: parent.right
                                        anchors.rightMargin: 6
                                        anchors.verticalCenter: parent.verticalCenter
                                        width: 30; height: 30; radius: 6
                                        color: histDelArea.pressed ? "#5a2430" : "#2a1a22"
                                        Text { anchors.centerIn: parent; text: "×"; color: "#ffb3bd"; font.pixelSize: 18 }
                                        MouseArea { id: histDelArea; anchors.fill: parent; onClicked: root.removeHistoryItem(modelData.url) }
                                    }
                                }
                            }
                        }
                    }
                }
            }

            Rectangle {
                id: downloadsPanel
                visible: root.downloadsOpen
                z: 30
                anchors.top: header.bottom
                anchors.right: parent.right
                anchors.topMargin: 8
                anchors.rightMargin: 8
                width: Math.min(620, parent.width - 16)
                height: Math.min(540, parent.height - 100)
                radius: 10
                color: "#101c2b"
                border.color: "#24364b"
                border.width: 1

                Column {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 8

                    Row {
                        width: parent.width
                        spacing: 8
                        Text {
                            width: parent.width - 90
                            text: "Downloads — choose a folder on a USB/SD drive"
                            color: "#ffffff"
                            font.pixelSize: 16
                            font.bold: true
                            elide: Text.ElideRight
                        }
                        Rectangle {
                            width: 70; height: 30; radius: 6
                            color: dlCloseArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Close"; color: "#ffffff"; font.pixelSize: 13 }
                            MouseArea { id: dlCloseArea; anchors.fill: parent; onClicked: root.downloadsOpen = false }
                        }
                    }

                    Text {
                        width: parent.width
                        elide: Text.ElideRight
                        text: "Current: " + ((root.state && root.state.downloadDir) ? root.state.downloadDir : "not selected")
                        color: "#a9bdd4"
                        font.pixelSize: 13
                    }
                    Text {
                        width: parent.width
                        elide: Text.ElideRight
                        visible: !!(root.state && root.state.pendingDownloads && root.state.pendingDownloads.length > 0)
                        text: "Waiting: " + ((root.state && root.state.pendingDownloads) ? root.state.pendingDownloads.length : 0) + " file(s)"
                        color: "#ffd166"
                        font.pixelSize: 13
                    }
                    Text {
                        width: parent.width
                        elide: Text.ElideRight
                        text: root.downloadCurrent.length > 0 ? root.downloadCurrent : "Select a drive:"
                        color: "#ffffff"
                        font.pixelSize: 14
                    }

                    Row {
                        spacing: 8
                        visible: root.downloadCurrent.length > 0
                        Rectangle {
                            width: 70; height: 34; radius: 6
                            color: dlUpArea.pressed ? "#22506a" : "#1b2d42"
                            visible: root.downloadParent.length > 0
                            Text { anchors.centerIn: parent; text: "Up"; color: "#ffffff"; font.pixelSize: 14 }
                            MouseArea { id: dlUpArea; anchors.fill: parent; onClicked: root.loadPaths(root.downloadParent) }
                        }
                        Rectangle {
                            width: 160; height: 34; radius: 6
                            color: dlPickArea.pressed ? "#008ba3" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Select this folder"; color: "#ffffff"; font.pixelSize: 14; font.bold: true }
                            MouseArea { id: dlPickArea; anchors.fill: parent; onClicked: root.chooseDownloadFolder() }
                        }
                    }

                    Flickable {
                        width: parent.width
                        height: parent.height - 190
                        contentWidth: width
                        contentHeight: dlList.height
                        clip: true
                        boundsBehavior: Flickable.StopAtBounds

                        Column {
                            id: dlList
                            width: parent.width
                            spacing: 4
                            Repeater {
                                model: root.downloadItems
                                delegate: Rectangle {
                                    width: dlList.width
                                    height: 40
                                    radius: 6
                                    color: dlRowArea.pressed ? "#22506a" : "#152536"
                                    border.color: "#22364a"
                                    border.width: 1
                                    Text {
                                        anchors.left: parent.left
                                        anchors.leftMargin: 10
                                        anchors.right: parent.right
                                        anchors.rightMargin: 10
                                        anchors.verticalCenter: parent.verticalCenter
                                        elide: Text.ElideRight
                                        text: modelData.name
                                        color: "#ffffff"
                                        font.pixelSize: 14
                                    }
                                    MouseArea {
                                        id: dlRowArea
                                        anchors.fill: parent
                                        onClicked: root.loadPaths(modelData.path)
                                    }
                                }
                            }
                        }
                    }
                }
            }

            Rectangle {
                id: keyboardPanel
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.bottom: parent.bottom
                height: root.keyboardVisible ? 318 : 0
                visible: root.keyboardVisible
                color: "#0e1926"
                border.color: "#22364a"
                border.width: 1

                Column {
                    anchors.fill: parent
                    anchors.margins: 8
                    spacing: 5

                    Row {
                        spacing: 4
                        anchors.horizontalCenter: parent.horizontalCenter
                        Repeater {
                            model: root.keyboardLayout === "upper" ? ["Q","W","E","R","T","Y","U","I","O","P"] : ["q","w","e","r","t","y","u","i","o","p"]
                            delegate: Rectangle {
                                width: 116; height: 48; radius: 6
                                color: keyArea1.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: modelData; color: "#ffffff"; font.pixelSize: 20 }
                                MouseArea { id: keyArea1; anchors.fill: parent; onClicked: root.keyText(modelData) }
                            }
                        }
                    }
                    Row {
                        spacing: 4
                        anchors.horizontalCenter: parent.horizontalCenter
                        Repeater {
                            model: root.keyboardLayout === "upper" ? ["A","S","D","F","G","H","J","K","L"] : ["a","s","d","f","g","h","j","k","l"]
                            delegate: Rectangle {
                                width: 116; height: 48; radius: 6
                                color: keyArea2.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: modelData; color: "#ffffff"; font.pixelSize: 20 }
                                MouseArea { id: keyArea2; anchors.fill: parent; onClicked: root.keyText(modelData) }
                            }
                        }
                    }
                    Row {
                        spacing: 4
                        anchors.horizontalCenter: parent.horizontalCenter
                        Rectangle {
                            width: 124; height: 48; radius: 6
                            color: shiftArea.pressed ? "#22506a" : (root.keyboardLayout === "upper" ? "#0d5a78" : "#1b2d42")
                            Text { anchors.centerIn: parent; text: "⇧"; color: "#ffffff"; font.pixelSize: 20 }
                            MouseArea { id: shiftArea; anchors.fill: parent; onClicked: root.keyboardLayout = root.keyboardLayout === "upper" ? "lower" : "upper" }
                        }
                        Repeater {
                            model: root.keyboardLayout === "upper" ? ["Z","X","C","V","B","N","M"] : ["z","x","c","v","b","n","m"]
                            delegate: Rectangle {
                                width: 104; height: 48; radius: 6
                                color: keyArea3.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: modelData; color: "#ffffff"; font.pixelSize: 20 }
                                MouseArea { id: keyArea3; anchors.fill: parent; onClicked: root.keyText(modelData) }
                            }
                        }
                        Rectangle {
                            width: 130; height: 48; radius: 6
                            color: bsArea.pressed ? "#5a2430" : "#3a1a22"
                            Text { anchors.centerIn: parent; text: "⌫"; color: "#ffffff"; font.pixelSize: 22 }
                            MouseArea { id: bsArea; anchors.fill: parent; onClicked: root.keySpecial("Backspace") }
                        }
                    }
                    Row {
                        spacing: 4
                        anchors.horizontalCenter: parent.horizontalCenter
                        Repeater {
                            model: ["ą","ć","ę","ł","ń","ó","ś","ź","ż","1","2","3","4","5","6","7","8","9","0"]
                            delegate: Rectangle {
                                width: 58; height: 44; radius: 6
                                color: keyArea4.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: modelData; color: "#ffffff"; font.pixelSize: 18 }
                                MouseArea { id: keyArea4; anchors.fill: parent; onClicked: root.keyText(modelData) }
                            }
                        }
                    }
                    Row {
                        spacing: 4
                        anchors.horizontalCenter: parent.horizontalCenter
                        Repeater {
                            model: ["-", "_", ".", "/", ":", "?", "&", "=", "%", "@"]
                            delegate: Rectangle {
                                width: 116; height: 44; radius: 6
                                color: keyArea5.pressed ? "#22506a" : "#1b2d42"
                                Text { anchors.centerIn: parent; text: modelData; color: "#ffffff"; font.pixelSize: 18 }
                                MouseArea { id: keyArea5; anchors.fill: parent; onClicked: root.keyText(modelData) }
                            }
                        }
                    }
                    Row {
                        spacing: 5
                        anchors.horizontalCenter: parent.horizontalCenter
                        Rectangle {
                            width: 92; height: 44; radius: 6
                            color: tabKeyArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Tab"; color: "#ffffff"; font.pixelSize: 16 }
                            MouseArea { id: tabKeyArea; anchors.fill: parent; onClicked: root.keySpecial("Tab") }
                        }
                        Rectangle {
                            width: 320; height: 44; radius: 6
                            color: spaceArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "space"; color: "#ffffff"; font.pixelSize: 16 }
                            MouseArea { id: spaceArea; anchors.fill: parent; onClicked: root.keyText(" ") }
                        }
                        Rectangle {
                            width: 100; height: 44; radius: 6
                            color: pasteKeyArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Paste"; color: "#ffffff"; font.pixelSize: 15 }
                            MouseArea { id: pasteKeyArea; anchors.fill: parent; onClicked: root.pasteClipboard() }
                        }
                        Rectangle {
                            width: 104; height: 44; radius: 6
                            color: enterArea.pressed ? "#008ba3" : "#00a5c2"
                            Text { anchors.centerIn: parent; text: "Enter"; color: "#ffffff"; font.pixelSize: 16; font.bold: true }
                            MouseArea { id: enterArea; anchors.fill: parent; onClicked: root.keySpecial("Enter") }
                        }
                        Rectangle {
                            width: 84; height: 44; radius: 6
                            color: hideArea.pressed ? "#22506a" : "#1b2d42"
                            Text { anchors.centerIn: parent; text: "Hide"; color: "#ffffff"; font.pixelSize: 15 }
                            MouseArea { id: hideArea; anchors.fill: parent; onClicked: root.keyboardVisible = false }
                        }
                    }
                }
            }

            Rectangle {
                id: resizeGrip
                visible: !root.windowMaximized
                anchors.right: parent.right
                anchors.bottom: parent.bottom
                width: 26; height: 26
                color: "#0d5a78"
                opacity: 0.9
                z: 60
                Text { anchors.centerIn: parent; text: "◢"; color: "#7ef0ff"; font.pixelSize: 18 }
                MouseArea {
                    id: resizeGripArea
                    anchors.fill: parent
                    property real startPX: 0
                    property real startPY: 0
                    property real startW: 0
                    property real startH: 0
                    onPressed: function(m) {
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        startPX = p.x; startPY = p.y
                        startW = root.windowW; startH = root.windowH
                    }
                    onPositionChanged: function(m) {
                        if (!pressed || root.windowMaximized) return
                        var p = mapToItem(browserWindow.parent, m.x, m.y)
                        var maxW = browserWindow.parent.width - root.windowX
                        var maxH = browserWindow.parent.height - root.windowY
                        var chromeH = 126
                        var nw = Math.max(960, Math.min(maxW, startW + p.x - startPX))
                        var nh = Math.round((nw - 2) * 565 / 1024) + chromeH + 2
                        if (nh > maxH) {
                            nh = maxH
                            nw = Math.min(maxW, Math.round((nh - chromeH - 2) * 1024 / 565) + 2)
                        }
                        root.windowW = nw
                        root.windowH = nh
                    }
                }
            }
            }
        }
    }
}
