import QtQuick 2.12
import Planck

// EngineX Remote Pro — Persistent QML Bridge inside Engine's Overlay layer.
// - Reads live 4-deck telemetry, Stems states, and Mixer controls from Planck properties.
// - Executes real-time deck, stem, mixer, track load, and AutoMix crossfade commands
//   dispatched by the local enginex-remoted helper (http://127.0.0.1:17910).
// - Uses EngineX's battle-tested real-time hook (/v1/enginex/automix/fade) for click-free fades,
//   and always yields immediately if the DJ physically touches a deck or mixer control.
Item {
    id: bridge
    objectName: "EngineXRemotePro_Bridge"
    visible: false

    property string daemonUrl: "http://127.0.0.1:17910"
    property string webuiUrl: "http://127.0.0.1:8080"
    property bool fastPoll: false
    property real lastCmdAt: 0
    property var pollXhr: null
    property real pollStartedAt: 0
    property var propCache: ({})
    property var pendingResults: []
    property var activeLoad: null
    property var panelObj: null
    property var lockObj: null
    property var _lastSentSnap: null

    // Active AutoMix transition state (managed with EngineX's native fade hook)
    property var amMix: null   // { phase, outDeck, intoDeck, fadeMs, syncBpm, glideReturn, startedAt, endAt, outWasPitch, intoWasPitch, handsOut, handsInto }
    property var owedFree: ({})

    function tr(path) {
        if (propCache[path] !== undefined) return propCache[path]
        let t = null
        try {
            const p = Planck.getProperty(path)
            if (p && p.translator) t = p.translator
        } catch (e) {}
        propCache[path] = t
        return t
    }

    function press(path) {
        const t = tr(path)
        if (!t) return false
        try {
            t.state = true
            t.state = false
            return true
        } catch (e) {
            return false
        }
    }

    function openPanel() {
        if (panelObj) { panelObj.show(); return true }
        if (!parent) return false
        const c = Qt.createComponent(Qt.resolvedUrl("Panel.qml"))
        if (c.status !== Component.Ready) {
            console.warn("enginex-remote-pro panel error: " + c.errorString())
            return false
        }
        panelObj = c.createObject(parent, { bridge: bridge })
        if (!panelObj) return false
        panelObj.show()
        return true
    }

    function ensureLockOverlay() {
        if (lockObj) return lockObj
        if (!parent) return null
        const c = Qt.createComponent(Qt.resolvedUrl("ScreenLockOverlay.qml"))
        if (c.status !== Component.Ready) {
            console.warn("enginex-remote-pro lock overlay error: " + c.errorString())
            return null
        }
        lockObj = c.createObject(parent)
        if (lockObj) {
            lockObj.unlockedLocally.connect(function() {
                const x = new XMLHttpRequest()
                x.open("POST", daemonUrl + "/internal/panel/screen-lock")
                x.setRequestHeader("Content-Type", "application/json")
                x.send(JSON.stringify({ locked: false }))
            })
        }
        return lockObj
    }

    function fmtRemain(ms) {
        if (!ms || ms < 0) return ""
        const sec = Math.floor(ms / 1000)
        const m = Math.floor(sec / 60)
        const s = sec % 60
        return "-" + m + ":" + (s < 10 ? "0" : "") + s
    }

    function lockNow() {
        const snap = readSnapshot()
        applyScreenLock({ locked: true, message: lockObj ? lockObj.customMessage : "", pin: lockObj ? lockObj.pinCode : "2468", dimMode: lockObj ? lockObj.dimMode : false }, snap, null)
    }

    function applyScreenLock(sl, snap, extra) {
        if (!sl) return
        if (!sl.locked && !lockObj) return
        const ov = ensureLockOverlay()
        if (!ov) return
        if (sl.message) ov.customMessage = String(sl.message)
        if (sl.pin) ov.pinCode = String(sl.pin)
        ov.dimMode = !!sl.dimMode
        if (extra && extra.ip) ov.deckIp = String(extra.ip)
        if (extra) {
            ov.autoMixOn = !!extra.autoMixOn
            ov.nextTrackLabel = extra.nextTrack ? String(extra.nextTrack) : ""
        }
        if (snap && Array.isArray(snap.decks)) {
            let active = null
            for (let i = 0; i < snap.decks.length; i++) {
                if (snap.decks[i].playing) { active = snap.decks[i]; break }
            }
            if (!active) {
                for (let i = 0; i < snap.decks.length; i++) {
                    if (snap.decks[i].loaded) { active = snap.decks[i]; break }
                }
            }
            if (active) {
                ov.nowPlayingDeck = active.deck || 0
                ov.nowPlayingActive = !!active.playing
                ov.nowPlayingTitle = active.title || ""
                ov.nowPlayingArtist = active.artist || ""
                ov.nowPlayingBpm = active.bpm || 0
                ov.nowPlayingProgress = active.lenMs > 0 ? Math.max(0, Math.min(1, active.posMs / active.lenMs)) : 0
                ov.nowPlayingRem = active.lenMs > 0 ? fmtRemain(Math.max(0, active.lenMs - active.posMs)) : ""
            } else {
                ov.nowPlayingDeck = 0
                ov.nowPlayingActive = false
                ov.nowPlayingTitle = ""
                ov.nowPlayingArtist = ""
                ov.nowPlayingBpm = 0
                ov.nowPlayingProgress = 0
                ov.nowPlayingRem = ""
            }
        }
        if (ov.locked !== !!sl.locked) {
            ov.locked = !!sl.locked
        }
    }

    Component.onDestruction: {
        if (panelObj) panelObj.destroy()
        if (lockObj) lockObj.destroy()
    }

    function readDeck(d) {
        const g = name => tr("/Engine/Deck" + d + "/" + name)
        const hzObj = g("Track/SampleRate")
        const lenObj = g("Track/TrackLength")
        const posObj = g("Track/TrackPosition")
        const loadedObj = g("Track/SongLoaded")
        const loadingObj = g("Track/SongLoading")
        const playObj = g("PlayState")
        const hz = hzObj ? Number(hzObj.value || 0) : 0
        const lenSamples = lenObj ? Number(lenObj.unnormalized || 0) : 0
        const posSamples = posObj ? Number(posObj.unnormalized || 0) : 0
        const known = hz > 0 && lenSamples > 0
        const loaded = !!(loadedObj && loadedObj.state) && known
        const loading = !!(loadingObj && loadingObj.state)
        const playing = !!(playObj && playObj.state) && loaded

        const ownObj = g("OriginalBPM")
        const curObj = g("CurrentBPM")
        const spdObj = g("Speed")
        const syncObj = g("SyncMode")
        const beatObj = g("BeatNumber")
        const titleObj = g("Track/Title")
        const artistObj = g("Track/Artist")
        const uriObj = g("Track/TrackUri")
        const netObj = g("Track/TrackNetworkPath")
        const klObj = g("Track/KeyLock")
        const slipObj = g("Track/SlipMode")
        const loopObj = g("Track/LoopEnableState")
        const keyObj = g("Track/Key")

        const stemState = name => {
            const o = g("Stems/" + name + "State")
            return o ? !!o.state : true
        }

        const chVal = name => {
            const o = tr("/Engine/Mixer/Channel" + d + "/" + name)
            return o && typeof o.value === "number" ? Number(o.value) : 0.5
        }
        const chPost = tr("/Engine/Mixer/Channel" + d + "/Crossfader/PostCrossfadeLevel")
        const chLine = tr("/Engine/Mixer/Channel" + d + "/Line")

        const origBpm = ownObj ? Number(ownObj.unnormalized || 0) : 0
        const curBpm = curObj ? Number(curObj.unnormalized || origBpm) : origBpm

        return {
            deck: d,
            loaded: loaded,
            loading: loading,
            playing: playing,
            title: loaded && titleObj ? String(titleObj.string || "") : "",
            artist: loaded && artistObj ? String(artistObj.string || "") : "",
            key: loaded && keyObj ? String(keyObj.string || "") : "",
            uri: loaded && uriObj ? String(uriObj.string || "") : "",
            networkPath: loaded && netObj ? String(netObj.string || "") : "",
            posMs: known ? Math.round(posSamples / hz * 1000) : 0,
            lenMs: known ? Math.round(lenSamples / hz * 1000) : 0,
            bpm: Math.round(curBpm * 100) / 100,
            originalBpm: Math.round(origBpm * 100) / 100,
            pitch: spdObj && typeof spdObj.value === "number" ? Math.round(Number(spdObj.value) * 10000) / 10000 : 0.5,
            syncMode: syncObj ? String(syncObj.string || "Off") : "Off",
            keyLock: !!(klObj && klObj.state),
            slip: !!(slipObj && slipObj.state),
            loopActive: !!(loopObj && loopObj.state),
            beatNumber: beatObj ? Math.round(Number(beatObj.unnormalized || 0)) : 0,
            stems: {
                vocal: stemState("Vocal"),
                drums: stemState("Drums"),
                bass: stemState("Bass"),
                melody: stemState("Melody")
            },
            mixer: {
                volume: chVal("Volume/Level"),
                trim: chVal("Trim/Knob"),
                eqLow: chVal("Equalizer/EqLow"),
                eqMid: chVal("Equalizer/EqMid"),
                eqHigh: chVal("Equalizer/EqHigh"),
                sweepFx: chVal("SweepFx/Value"),
                postLevel: chPost && typeof chPost.value === "number" ? Number(chPost.value) : 0,
                lineIn: !!(chLine && chLine.state)
            }
        }
    }

    function readSnapshot() {
        const decks = []
        for (let d = 1; d <= 4; d++) decks.push(readDeck(d))
        const xf = tr("/Engine/Mixer/CrossfaderPosition")
        const ap = tr("/Client/Preferences/Profile/Application/AutoPlay")
        return {
            ts: Date.now(),
            decks: decks,
            crossfader: xf && typeof xf.value === "number" ? Number(xf.value) : 0.5,
            continueOn: !!(ap && ap.state),
            mixActive: !!amMix,
            mixPhase: amMix ? amMix.phase : "idle"
        }
    }

    // Physical control signature for "DJ Always Wins" safety during AutoMix crossfade
    function readHandSig(d) {
        const vals = []
        const names = ["ExternalScratchWheelTouch", "Speed"]
        for (let i = 0; i < names.length; i++) {
            const o = tr("/Engine/Deck" + d + "/" + names[i])
            vals.push(o ? (typeof o.softValue === "number" ? o.softValue : (o.state ? 1 : 0)) : 0)
        }
        const ch = ["Volume/Level", "Equalizer/EqLow", "Equalizer/EqMid", "Equalizer/EqHigh", "SweepFx/Value"]
        for (let i = 0; i < ch.length; i++) {
            const o = tr("/Engine/Mixer/Channel" + d + "/" + ch[i])
            vals.push(o && typeof o.value === "number" ? Number(o.value) : 0)
        }
        const xf = tr("/Engine/Mixer/CrossfaderPosition")
        vals.push(xf && typeof xf.value === "number" ? Number(xf.value) : 0)
        return vals
    }

    function handMoved(a, b) {
        if (!a || !b || a.length !== b.length) return false
        for (let i = 0; i < a.length; i++) {
            if (Math.abs(a[i] - b[i]) > 0.035) return true
        }
        return false
    }

    function callFade(query, cb) {
        const x = new XMLHttpRequest()
        x.open("POST", webuiUrl + "/v1/enginex/automix/fade?" + query)
        x.onreadystatechange = function() {
            if (x.readyState !== 4) return
            let ok = false
            try { ok = x.status === 200 && !!JSON.parse(x.responseText).taken } catch (e) {}
            if (cb) cb(ok)
        }
        x.send()
    }

    function releaseDecks(decks) {
        const qs = []
        for (let i = 0; i < decks.length; i++) {
            if (decks[i] >= 1 && decks[i] <= 4) qs.push("d" + decks[i] + "=free")
        }
        if (qs.length) callFade(qs.join("&"), null)
    }

    function checkActiveLoad(now) {
        if (!activeLoad) return
        const d = activeLoad.deck
        const st = readDeck(d)
        const held = st.networkPath || st.uri || ""
        if (st.loading || held === "" || held !== activeLoad.before) activeLoad.fresh = true
        if (activeLoad.fresh && !st.loading && st.loaded && held !== "") {
            pendingResults.push({ id: activeLoad.id, ok: true, status: "loaded", deck: d, title: st.title, artist: st.artist })
            activeLoad = null
        } else if (now > activeLoad.until && !st.loading) {
            pendingResults.push({ id: activeLoad.id, ok: false, status: "timeout", deck: d, error: "load timeout" })
            activeLoad = null
        }
    }

    function tickAutoMix(now) {
        if (!amMix) return
        const m = amMix
        const hOut = readHandSig(m.outDeck)
        const hIn = readHandSig(m.intoDeck)
        if (handMoved(m.handsOut, hOut) || handMoved(m.handsInto, hIn)) {
            // DJ touched a physical control — release immediately and yield!
            releaseDecks([m.outDeck, m.intoDeck])
            pendingResults.push({ id: m.id, ok: true, status: "yielded", reason: "dj_touched" })
            amMix = null
            return
        }
        if (m.phase === "fading" && now >= m.endAt) {
            // Fade complete: stop outgoing deck, release both hook gains to full!
            const pOut = tr("/Engine/Deck" + m.outDeck + "/Play")
            if (pOut) pOut.state = false
            // If sync was enabled on incoming deck, turn sync off cleanly so next song can glide
            const sIn = tr("/Engine/Deck" + m.intoDeck + "/SyncMode")
            if (m.syncBpm && sIn && String(sIn.string || "Off") !== "Off") {
                press("/Engine/Deck" + m.intoDeck + "/Sync")
            }
            releaseDecks([m.outDeck, m.intoDeck])
            pendingResults.push({ id: m.id, ok: true, status: "mixed", outDeck: m.outDeck, intoDeck: m.intoDeck })
            amMix = null
        }
    }

    function execCmd(cmd) {
        if (!cmd || !cmd.id) return
        lastCmdAt = Date.now()
        const d = parseInt(cmd.deck || 0)
        const action = String(cmd.action || "")
        let ok = false
        let err = ""

        try {
            if (action === "play" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Play")
                if (t) { t.state = true; ok = true }
            } else if (action === "pause" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Play")
                if (t) { t.state = false; ok = true }
            } else if (action === "togglePlay" && d >= 1 && d <= 4) {
                const ps = tr("/Engine/Deck" + d + "/PlayState")
                const t = tr("/Engine/Deck" + d + "/Play")
                if (t) { t.state = !(ps && ps.state); ok = true }
            } else if (action === "cue" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Cue")
            } else if (action === "sync" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Sync")
            } else if (action === "keyLock" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Track/KeyLock")
                if (t) { t.state = (cmd.value !== undefined) ? !!cmd.value : !t.state; ok = true }
            } else if (action === "slip" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Track/SlipMode")
                if (t) { t.state = (cmd.value !== undefined) ? !!cmd.value : !t.state; ok = true }
            } else if (action === "seek" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Track/SetSongPosition")
                const ratio = Math.max(0.0, Math.min(0.9999, Number(cmd.value || 0)))
                if (t) { t.value = ratio; ok = true }
            } else if (action === "beatJump" && d >= 1 && d <= 4) {
                const beats = Number(cmd.value || 0)
                const st = readDeck(d)
                if (st.loaded && st.lenMs > 0 && st.bpm > 20) {
                    const deltaMs = beats * (60000.0 / st.bpm)
                    const nextRatio = Math.max(0.0, Math.min(0.999, (st.posMs + deltaMs) / st.lenMs))
                    const t = tr("/Engine/Deck" + d + "/Track/SetSongPosition")
                    if (t) { t.value = nextRatio; ok = true }
                }
            } else if (action === "loopToggle" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Track/AutoLoop") || press("/Engine/Deck" + d + "/Track/LoopToggle")
                if (!ok) {
                    const t = tr("/Engine/Deck" + d + "/Track/LoopEnableState")
                    if (t) { t.state = !t.state; ok = true }
                }
            } else if (action === "loopHalve" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Track/LoopHalve") || press("/Engine/Deck" + d + "/Track/AutoLoopHalve")
            } else if (action === "loopDouble" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Track/LoopDouble") || press("/Engine/Deck" + d + "/Track/AutoLoopDouble")
            } else if (action === "pitchSet" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Speed")
                if (t) { t.value = Math.max(0.0, Math.min(1.0, Number(cmd.value))); ok = true }
            } else if (action === "pitchReset" && d >= 1 && d <= 4) {
                const t = tr("/Engine/Deck" + d + "/Speed")
                if (t) { t.value = 0.5; ok = true }
            } else if (action === "nextTrack" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Track/NextTrack")
            } else if (action === "prevTrack" && d >= 1 && d <= 4) {
                ok = press("/Engine/Deck" + d + "/Track/PrevTrack")
            } else if (action === "stemToggle" && d >= 1 && d <= 4) {
                const map = { vocal: "VocalState", drums: "DrumsState", bass: "BassState", melody: "MelodyState" }
                const key = map[String(cmd.param || "").toLowerCase()]
                if (key) {
                    const t = tr("/Engine/Deck" + d + "/Stems/" + key)
                    if (t) { t.state = (cmd.value !== undefined) ? !!cmd.value : !t.state; ok = true }
                }
            } else if (action === "stemSolo" && d >= 1 && d <= 4) {
                const parts = ["vocal", "drums", "bass", "melody"]
                const map = { vocal: "VocalState", drums: "DrumsState", bass: "BassState", melody: "MelodyState" }
                const target = String(cmd.param || "all").toLowerCase()
                for (let i = 0; i < parts.length; i++) {
                    const t = tr("/Engine/Deck" + d + "/Stems/" + map[parts[i]])
                    if (t) t.state = (target === "all" || parts[i] === target)
                }
                ok = true
            } else if (action === "mixerSet") {
                const val = Math.max(0.0, Math.min(1.0, Number(cmd.value)))
                const param = String(cmd.param || "")
                if (param === "crossfader") {
                    const t = tr("/Engine/Mixer/CrossfaderPosition")
                    if (t) { t.value = val; ok = true }
                } else if (d >= 1 && d <= 4) {
                    const pmap = {
                        volume: "Volume/Level",
                        trim: "Trim/Knob",
                        eqLow: "Equalizer/EqLow",
                        eqMid: "Equalizer/EqMid",
                        eqHigh: "Equalizer/EqHigh",
                        sweepFx: "SweepFx/Value"
                    }
                    const sub = pmap[param]
                    if (sub) {
                        const t = tr("/Engine/Mixer/Channel" + d + "/" + sub)
                        if (t) { t.value = val; ok = true }
                    }
                }
            } else if (action === "eqReset" && d >= 1 && d <= 4) {
                const eqs = ["Equalizer/EqLow", "Equalizer/EqMid", "Equalizer/EqHigh", "SweepFx/Value"]
                for (let i = 0; i < eqs.length; i++) {
                    const t = tr("/Engine/Mixer/Channel" + d + "/" + eqs[i])
                    if (t) t.value = 0.5
                }
                ok = true
            } else if (action === "loadFile" && d >= 1 && d <= 4) {
                const filePath = String(cmd.file || "")
                const loadTr = tr("/Client/Librarian/AddToDatabaseAndLoadToDeck" + d)
                if (!loadTr || !filePath) {
                    err = "deck load property unavailable"
                } else {
                    const st = readDeck(d)
                    if (st.playing && !cmd.force) {
                        err = "deck is currently playing"
                    } else {
                        const before = st.networkPath || st.uri || ""
                        const encoded = "file://" + encodeURI(filePath).replace(/#/g, "%23").replace(/[?]/g, "%3F")
                        if (cmd.silent) {
                            callFade("d" + d + "=silent:1:15000", null)
                        }
                        loadTr.url = encoded
                        activeLoad = { id: cmd.id, deck: d, file: filePath, before: before, fresh: false, until: Date.now() + 18000 }
                        return // async confirmation via checkActiveLoad
                    }
                }
            } else if (action === "automixCrossfade") {
                const outDeck = parseInt(cmd.outDeck || 1)
                const intoDeck = parseInt(cmd.intoDeck || 2)
                const fadeMs = Math.max(1500, Math.min(25000, parseInt(cmd.fadeMs || 7000)))
                const syncBpm = !!cmd.syncBpm
                const seekMs = Number(cmd.inMs || 0)

                const stIn = readDeck(intoDeck)
                if (!stIn.loaded) {
                    err = "incoming deck not loaded"
                } else {
                    if (seekMs > 0 && stIn.lenMs > 0) {
                        const sk = tr("/Engine/Deck" + intoDeck + "/Track/SetSongPosition")
                        if (sk) sk.value = Math.max(0, Math.min(0.95, seekMs / stIn.lenMs))
                    }
                    if (syncBpm) {
                        press("/Engine/Deck" + intoDeck + "/Sync")
                    }
                    const q = "d" + outDeck + "=out:" + fadeMs + ":3500&d" + intoDeck + "=in:" + fadeMs + ":0"
                    callFade(q, function(taken) {
                        const pIn = tr("/Engine/Deck" + intoDeck + "/Play")
                        if (pIn) pIn.state = true
                        if (taken) {
                            amMix = {
                                id: cmd.id,
                                phase: "fading",
                                outDeck: outDeck,
                                intoDeck: intoDeck,
                                fadeMs: fadeMs,
                                syncBpm: syncBpm,
                                startedAt: Date.now(),
                                endAt: Date.now() + fadeMs + 250,
                                handsOut: readHandSig(outDeck),
                                handsInto: readHandSig(intoDeck)
                            }
                        } else {
                            // Fallback if hook didn't take: still start incoming deck cleanly
                            pendingResults.push({ id: cmd.id, ok: true, status: "started_no_hook" })
                        }
                    })
                    return
                }
            } else if (action === "automixCancel") {
                if (amMix) {
                    releaseDecks([amMix.outDeck, amMix.intoDeck])
                    amMix = null
                } else {
                    releaseDecks([1, 2, 3, 4])
                }
                ok = true
            } else if (action === "screenLock") {
                applyScreenLock(cmd.value, readSnapshot(), null)
                ok = true
            } else {
                err = "unknown action: " + action
            }
        } catch (e) {
            err = String(e)
        }
        pendingResults.push({ id: cmd.id, ok: ok, error: err })
    }

    function pollDaemon() {
        const now = Date.now()
        checkActiveLoad(now)
        tickAutoMix(now)

        let x = pollXhr
        if (!x) {
            x = new XMLHttpRequest()
            x.onreadystatechange = function() {
                if (x.readyState !== 4 || x.status !== 200) return
                try {
                    const reply = JSON.parse(x.responseText)
                    if (reply && Array.isArray(reply.commands)) {
                        for (let i = 0; i < reply.commands.length; i++) {
                            bridge.execCmd(reply.commands[i])
                        }
                    }
                    if (reply && reply.screenLock) {
                        bridge.applyScreenLock(reply.screenLock, bridge._lastSentSnap, reply)
                    }
                    bridge.fastPoll = !!(reply && reply.hasClients) || !!bridge.amMix || !!bridge.activeLoad || (Date.now() - bridge.lastCmdAt < 4000)
                } catch (e) {}
            }
            pollXhr = x
        }
        if (x.readyState !== 0 && x.readyState !== 4) {
            if (now - pollStartedAt < 3000) return
            x.abort()
        }
        pollStartedAt = now
        const resultsToSend = pendingResults
        pendingResults = []
        const snapNow = readSnapshot()
        bridge._lastSentSnap = snapNow
        const payload = {
            snapshot: snapNow,
            results: resultsToSend
        }
        x.open("POST", daemonUrl + "/internal/bridge")
        x.setRequestHeader("Content-Type", "application/json")
        x.send(JSON.stringify(payload))
    }

    Timer {
        interval: bridge.fastPoll ? 80 : 250
        repeat: true
        running: true
        onTriggered: bridge.pollDaemon()
    }
}
