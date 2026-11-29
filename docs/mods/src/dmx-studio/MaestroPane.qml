import QtQuick 2.12
import QtQuick.Controls 2.5
import QtQuick.Layouts 1.12

Rectangle {
    id: desk
    color: "#101410"
    property var status: ({})
    property bool available: false
    signal command(var body)
    readonly property var cfg: status.config || ({})
    readonly property var midi: status.midi || ({})
    readonly property var decks: status.decks || []
    // Read-only feedback from Maestro's MCP endpoint (empty when off or unreachable).
    readonly property var catalog: status.catalog || ({})
    // Brightness per fixture group (scaled on Maestro's Stage) and the global level sent over OSC.
    readonly property var dim: status.dim || ({})
    readonly property var dimGroups: dim.groups || []
    readonly property var follow: status.deckFollow || null
    readonly property var playingDeck: decks.filter(function(d) { return d.sourceId === status.source })[0] || null
    readonly property bool linked: !!catalog.reachable
    readonly property var shows: catalog.shows || []
    readonly property var playing: linked && catalog.playing ? catalog.playing : null
    // Only replace the combo box model when the names change, so typing is never reset by a status refresh.
    readonly property string showKey: shows.map(function(s) { return s.name }).join("\n")
    property var showNames: []
    onShowKeyChanged: showNames = showKey ? showKey.split("\n") : []
    readonly property color accent: "#d2f47c"
    readonly property color warn: "#ffc498"
    readonly property color soft: "#c0cabe"
    readonly property color ink: "#101410"
    readonly property color card: "#1b201b"
    readonly property color cardLit: "#262d21"
    property alias screen: views.currentIndex
    property string editingTag: ""
    property bool settingUp: false
    // Beats until the next phrase boundary, counting the current beat (0 without a clock).
    readonly property int beatsLeft: status.valid && cfg.phrase ? cfg.phrase - status.beat + 1 : 0

    function configure(changes) {
        var value = Object.assign({}, cfg, changes)
        command({action:"maestroConfigure", config:value})
    }
    // A saved show name or a Lightstage show id, resolved against Maestro's list.
    function showInfo(target) {
        if (!target) return null
        for (var i = 0; i < shows.length; i++)
            if (shows[i].name === target || shows[i].id === target) return shows[i]
        return null
    }
    function showLabel(target) {
        var info = showInfo(target)
        return info ? info.name : target
    }
    function clock(seconds) {
        var m = Math.floor(seconds / 60), s = seconds % 60
        return m + ":" + (s < 10 ? "0" : "") + s
    }
    // Calm blue, violet, amber, then red for the strongest cues. Every stop is
    // saturated, so no energy level turns into a muddy grey.
    readonly property var energyStops: [[0, 0.30, 0.56, 0.98], [0.40, 0.64, 0.42, 0.96], [0.70, 0.97, 0.67, 0.18], [1, 0.95, 0.30, 0.30]]
    function energyColor(energy) {
        var t = Math.max(0, Math.min(1, energy / 100))
        for (var i = 1; i < energyStops.length; i++) {
            var a = energyStops[i - 1], b = energyStops[i]
            if (t <= b[0]) {
                var f = (t - a[0]) / (b[0] - a[0])
                return Qt.rgba(a[1] + (b[1] - a[1]) * f, a[2] + (b[2] - a[2]) * f, a[3] + (b[3] - a[3]) * f, 1)
            }
        }
        return Qt.rgba(0.95, 0.30, 0.30, 1)
    }
    // Plain digits in spin boxes: ports and CC numbers, never "34,623".
    function plainNumber(value) { return String(value) }
    function parseNumber(text) { var n = parseInt(text, 10); return isNaN(n) ? 0 : n }
    function badges(target) {
        var info = showInfo(target)
        if (!info) return []
        var list = []
        if (info.laser) list.push({text:"LASER", bg:"#e5484d", fg:"white"})
        list.push(info.auto ? {text:"LOOPT ZELF · " + clock(info.seconds), bg:"#2b3822", fg:accent}
                            : {text:"HANDMATIG", bg:"#3a3324", fg:warn})
        var range = energyRange(info)
        if (range) {
            var c = energyColor(Math.max.apply(null, info.energy))
            list.push({text:"ENERGIE " + range, bg:Qt.rgba(c.r, c.g, c.b, 0.22), fg:Qt.lighter(c, 1.25)})
        }
        list.push({text:info.cues + (info.cues === 1 ? " CUE" : " CUES"), bg:"#262d21", fg:soft})
        return list
    }
    // Lowest and highest cue energy of a show (0-100, from Maestro's cue settings).
    function energyRange(info) {
        var e = info && info.energy ? info.energy : []
        if (!e.length) return ""
        var lo = Math.min.apply(null, e), hi = Math.max.apply(null, e)
        return lo === hi ? String(lo) : lo + "–" + hi
    }
    // Why a mapped show cannot be confirmed on Maestro, or "" when it can.
    function routeProblem(target) {
        if (!target || !linked || showInfo(target)) return ""
        return "Niet gevonden op Maestro"
    }
    function editRoute(remove) {
        var shows = Object.assign({}, cfg.shows || {})
        var key = tagInput.text.trim()
        var name = showInput.editText.trim()
        if (!remove && (!/^[a-z0-9][a-z0-9_-]{0,31}$/.test(key) || !name)) {
            formError.text = "Vul een geldige tag en een unieke opgeslagen shownaam in."
            return
        }
        if (!remove && key !== editingTag && Object.prototype.hasOwnProperty.call(shows, key)) {
            formError.text = "Deze tag heeft al een koppeling."
            return
        }
        if (editingTag) delete shows[editingTag]
        if (!remove) Object.defineProperty(shows, key, {enumerable:true, configurable:true, value:name})
        formError.text = ""
        configure({shows:shows})
        editingTag = ""; tagInput.text = ""; setShowInput("")
    }
    function dimSet(zone, percent) {
        command({action:"maestroDim", zone:zone, percent:Math.max(10, Math.min(100, Math.round(percent)))})
    }
    function globalSet(percent) {
        command({action:"maestroGlobal", percent:Math.max(10, Math.min(100, Math.round(percent)))})
    }
    function setShowInput(name) {
        showInput.currentIndex = showInput.find(name)
        showInput.editText = name
    }
    function openSettings() {
        host.text = cfg.host || ""
        port.value = cfg.port || 7672
        mcpPort.value = cfg.mcpPort === undefined ? 8888 : cfg.mcpPort
        lead.value = cfg.leadMs === undefined ? 300 : cfg.leadMs
        phrase.currentIndex = cfg.phrase === 16 ? 0 : 1
        var options = [""].concat(midi.devices || [])
        if (cfg.device && options.indexOf(cfg.device) < 0) options.push(cfg.device)
        device.model = options
        device.currentIndex = Math.max(0, options.indexOf(cfg.device || ""))
        crossMode.currentIndex = cfg.cross === "local-X" ? 1 : cfg.cross === "local-Y" ? 2 : 0
        crossCC.value = cfg.crossCC === undefined ? 5 : cfg.crossCC
        channel.value = cfg.channel || 16
        localCC.value = cfg.localCC || 0
        peerCC.value = cfg.peerCC === undefined ? 1 : cfg.peerCC
        settingUp = true
    }

    Component {
        id: badgeRow
        Row {
            property var items: []
            spacing: 6
            Repeater {
                model: parent.items
                delegate: Rectangle {
                    radius: 4; color: modelData.bg
                    height: 22; width: badgeText.implicitWidth + 14
                    Label { id: badgeText; anchors.centerIn: parent; text: modelData.text; color: modelData.fg; font.pixelSize: 12; font.bold: true }
                }
            }
        }
    }
    // A rounded status pill for the header: filled when on, outlined when off.
    Component {
        id: pill
        Rectangle {
            id: pillBox
            property string text: ""
            property color tone: desk.soft
            property bool filled: false
            radius: 13; implicitHeight: 26; implicitWidth: pillText.implicitWidth + 22
            color: filled ? tone : "transparent"
            border.width: filled ? 0 : 1; border.color: tone
            Label { id: pillText; anchors.centerIn: parent; text: pillBox.text; font.pixelSize: 13; font.bold: true; color: pillBox.filled ? desk.ink : pillBox.tone }
        }
    }

    // The palette darkens every stock control in the pane (Qt 5.10+), so buttons,
    // spin boxes, combo boxes and text fields match the dark theme on the deck.
    Control {
        anchors.fill: parent
        padding: 10
        palette.window: "#161b16"
        palette.windowText: "white"
        palette.base: "#1f261d"
        palette.alternateBase: "#232a21"
        palette.text: "white"
        palette.button: "#2c3528"
        palette.buttonText: "white"
        palette.brightText: "white"
        palette.highlight: desk.accent
        palette.highlightedText: desk.ink
        palette.light: "#3c4738"
        palette.midlight: "#333d30"
        palette.mid: "#55614f"
        palette.dark: "#141914"
        palette.shadow: "#000000"
        palette.toolTipBase: "#262d21"
        palette.toolTipText: "white"
        palette.link: desk.accent

        contentItem: ColumnLayout {
            spacing: 8
            RowLayout {
                Layout.fillWidth: true; spacing: 8
                Label { text: "MaestroDMX"; color: desk.accent; font.pixelSize: 24; font.bold: true }
                Item { Layout.fillWidth: true }
                Loader {
                    visible: desk.available
                    sourceComponent: pill
                    onLoaded: {
                        item.text = Qt.binding(function() { return !desk.cfg.host || !desk.cfg.mcpPort ? "Terugmelding uit" : desk.linked ? "Maestro verbonden" : "Maestro niet bereikbaar" })
                        item.tone = Qt.binding(function() { return desk.linked ? desk.accent : !desk.cfg.host || !desk.cfg.mcpPort ? desk.soft : desk.warn })
                        item.filled = Qt.binding(function() { return desk.linked })
                    }
                }
                Loader {
                    sourceComponent: pill
                    onLoaded: {
                        item.text = Qt.binding(function() { return !desk.available ? "Helper offline" : desk.status.armed ? "OSC actief" : "OSC uit" })
                        item.tone = Qt.binding(function() { return desk.status.armed ? desk.accent : desk.warn })
                        item.filled = Qt.binding(function() { return !!desk.status.armed })
                    }
                }
                Loader {
                    visible: !!desk.status.armed
                    sourceComponent: pill
                    onLoaded: item.text = Qt.binding(function() { return "voorloop " + (desk.cfg.leadMs || 0) + " ms" })
                }
                Button { text: desk.settingUp ? "Terug" : "Uitgang && MIDI"; enabled: desk.available; onClicked: { if (desk.settingUp) desk.settingUp=false; else desk.openSettings() } }
            }
            TabBar {
                id: views; visible: !desk.settingUp; Layout.fillWidth: true; spacing: 6
                background: Item {}
                onCurrentIndexChanged: if (currentIndex === 3 && desk.available) desk.command({action:"maestroDimRead"})
                Repeater {
                    model: ["Showregie", "Deckmix", "Tags & shows", "Helderheid"]
                    TabButton {
                        id: tab
                        text: modelData
                        background: Rectangle { implicitHeight: 40; radius: 6; color: tab.checked ? desk.accent : tab.down ? "#333d30" : "#1f261d" }
                        contentItem: Label {
                            text: tab.text; font.pixelSize: 15; font.bold: tab.checked
                            color: tab.checked ? desk.ink : "white"
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                        }
                    }
                }
            }
            StackLayout {
                Layout.fillWidth: true; Layout.fillHeight: true
                currentIndex: desk.settingUp ? 4 : views.currentIndex

                // ---------- Showregie ----------
                ColumnLayout {
                    spacing: 8
                    RowLayout {
                        Layout.fillWidth: true; Layout.fillHeight: true; spacing: 8
                        Rectangle {
                            color: desk.cardLit; radius: 8; Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true
                            ColumnLayout {
                                anchors.fill: parent; anchors.margins: 16; spacing: 4
                                Label {
                                    color: "#bbcab0"
                                    text: desk.playing ? (desk.playing.status === "paused" ? "OP MAESTRO · GEPAUZEERD" : desk.playing.status === "stopped" ? "OP MAESTRO · GESTOPT" : "SPEELT NU OP MAESTRO")
                                                       : "LAATST AANGEVRAAGDE SHOW"
                                }
                                Label {
                                    text: desk.playing ? (desk.playing.show || desk.playing.showId) : desk.showLabel(desk.status.sent) || "Maestro autonoom"
                                    color: "white"; font.pixelSize: 30; font.bold: true; Layout.fillWidth: true; elide: Text.ElideRight
                                }
                                Label {
                                    Layout.fillWidth: true; elide: Text.ElideRight; color: desk.soft
                                    text: desk.playing ? "Cue " + desk.playing.index + (desk.playing.count ? " / " + desk.playing.count : "") + (desk.playing.cue ? " · " + desk.playing.cue : "")
                                                       + (desk.playing.energy !== undefined ? " · energie " + desk.playing.energy : "")
                                                       : desk.linked ? "Geen show actief" : "Audioanalyse op Maestro"
                                }
                                Loader {
                                    sourceComponent: badgeRow
                                    onLoaded: item.items = Qt.binding(function() { return desk.badges(desk.playing ? desk.playing.showId : desk.status.sent) })
                                }
                                // Show strip: one bar per cue, as high and as warm as its energy; the playing cue is white.
                                Item {
                                    id: strip
                                    Layout.fillWidth: true; Layout.fillHeight: true; Layout.minimumHeight: 48; Layout.topMargin: 8
                                    readonly property var info: desk.showInfo(desk.playing ? desk.playing.showId : desk.status.sent)
                                    readonly property var energies: info && info.energy ? info.energy : []
                                    readonly property int current: (desk.playing && info && desk.playing.showId === info.id) ? desk.playing.index : 0
                                    readonly property real gap: energies.length > 40 ? 1 : 3
                                    readonly property real barArea: Math.max(8, height - 18)
                                    visible: energies.length > 0
                                    Row {
                                        width: parent.width; height: strip.barArea; spacing: strip.gap
                                        Repeater {
                                            model: strip.energies
                                            Rectangle {
                                                readonly property bool now: index + 1 === strip.current
                                                width: Math.max(1, (strip.width - strip.gap * (strip.energies.length - 1)) / strip.energies.length)
                                                height: Math.max(4, strip.barArea * modelData / 100)
                                                y: strip.barArea - height
                                                radius: 2
                                                color: now ? "white" : desk.energyColor(modelData)
                                                opacity: now || strip.current === 0 ? 1 : 0.7
                                            }
                                        }
                                    }
                                    Label {
                                        anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right
                                        elide: Text.ElideRight; color: desk.soft; font.pixelSize: 12
                                        text: "Showverloop · energie per cue" + (strip.current ? " · wit = nu" : "")
                                    }
                                }
                                Item { Layout.fillHeight: true; visible: !strip.visible }
                                Label {
                                    Layout.fillWidth: true; wrapMode: Text.Wrap
                                    visible: !!desk.status.sent || !!desk.status.deckFollow || !!desk.status.planError
                                    readonly property bool confirmed: !!desk.playing && desk.showInfo(desk.status.sent) !== null && desk.showInfo(desk.status.sent).id === desk.playing.showId
                                    color: (desk.follow ? desk.follow.confirmed : confirmed) ? desk.accent : desk.warn
                                    text: desk.status.planError || (desk.status.deckFollow ? (desk.status.deckFollow.message || (desk.status.deckFollow.requested ? "Deckpositie · cue " + desk.status.deckFollow.index + (desk.status.deckFollow.confirmed ? " · bevestigd" : " · aangevraagd") : "Wacht op deckpositie")) : confirmed ? "✓ Aanvraag bevestigd door Maestro"
                                        : desk.playing ? "Aangevraagd: " + desk.showLabel(desk.status.sent) + ". Maestro speelt iets anders."
                                        : "Geen terugmelding van Maestro.")
                                }
                            }
                        }
                        Rectangle {
                            color: desk.card; radius: 8; Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true
                            ColumnLayout {
                                id: nextCard
                                anchors.fill: parent; anchors.margins: 16; spacing: 4
                                Label { text: desk.follow ? "POSITIE OP HET DECK" : "VOLGENDE FRASEGRENS"; color: "#bbcab0" }
                                Label { text: desk.follow ? (desk.playingDeck ? desk.clock(Math.floor(desk.playingDeck.positionMs / 1000)) : "—") : desk.showLabel(desk.status.next) || "Geen wissel"; color: desk.accent; font.pixelSize: 28; font.bold: true; Layout.fillWidth: true; elide: Text.ElideRight }
                                Label { text: desk.status.source || "Wacht op een spelend deck"; color: "white"; Layout.fillWidth: true; elide: Text.ElideMiddle }
                                Loader {
                                    sourceComponent: badgeRow
                                    visible: !desk.follow
                                    onLoaded: item.items = Qt.binding(function() { return desk.badges(desk.status.next) })
                                }
                                Label {
                                    Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.warn
                                    visible: !desk.follow && !!desk.status.next && desk.routeProblem(desk.status.next) !== ""
                                    text: "Deze show staat niet op Maestro. Controleer de koppeling bij Tags & shows."
                                }
                                Item { Layout.fillHeight: true }
                                // Countdown to the boundary: big number of beats, then the phrase in bars of four.
                                RowLayout {
                                    spacing: 10; visible: !!desk.status.valid && !desk.follow
                                    Label { text: desk.beatsLeft; color: desk.beatsLeft <= 4 ? desk.warn : "white"; font.pixelSize: 44; font.bold: true }
                                    ColumnLayout {
                                        spacing: 0
                                        Label { text: desk.beatsLeft === 1 ? "beat tot de grens" : "beats tot de grens"; color: "white"; font.pixelSize: 15 }
                                        Label {
                                            color: desk.soft; font.pixelSize: 12
                                            text: "≈ " + (desk.status.bpm > 0 ? (desk.beatsLeft * 60 / desk.status.bpm).toFixed(1) : "–") + " s"
                                                  + (desk.status.next && desk.cfg.leadMs ? " · verstuurt " + desk.cfg.leadMs + " ms eerder" : "")
                                        }
                                    }
                                }
                                Row {
                                    id: beatRow
                                    visible: !desk.follow
                                    Layout.fillWidth: true; spacing: 8
                                    readonly property int bars: Math.max(1, Math.floor((desk.cfg.phrase || 32) / 4))
                                    readonly property real cell: Math.max(4, (nextCard.width - (bars - 1) * 8 - bars * 9) / (bars * 4))
                                    Repeater {
                                        model: beatRow.bars
                                        Row {
                                            id: barRow
                                            readonly property int bar: index
                                            spacing: 3
                                            Repeater {
                                                model: 4
                                                Rectangle {
                                                    readonly property int beat: barRow.bar * 4 + index + 1
                                                    width: beatRow.cell; height: 14; radius: 2
                                                    color: !desk.status.valid || beat > desk.status.beat ? "#2a3127"
                                                         : beat === desk.status.beat ? "white"
                                                         : barRow.bar === beatRow.bars - 1 ? desk.warn : desk.accent
                                                }
                                            }
                                        }
                                    }
                                }
                                Label {
                                    color: desk.soft; font.pixelSize: 13
                                    text: desk.follow ? (desk.status.armed ? "Volgt loops en hot cues · " + Number(desk.status.bpm || 0).toFixed(1) + " BPM" : "Schakel OSC in om de track te volgen") : desk.status.valid ? Number(desk.status.bpm).toFixed(1) + " BPM · beat " + desk.status.beat + " / " + desk.cfg.phrase : "Wacht op deckklok"
                                }
                            }
                        }
                    }
                    Label {
                        Layout.fillWidth: true; elide: Text.ElideRight; color: desk.soft
                        visible: !!desk.playing && !!desk.playing.show
                        text: desk.follow ? "Stop OSC om de lichtcues op Maestro zelf te kiezen." : "Cueknoppen op je MIDI-controller kiezen nu posities in " + (desk.playing ? desk.playing.show : "") + "."
                    }
                    RowLayout {
                        spacing: 10
                        Button {
                            text: desk.status.armed ? "Stop OSC" : "Schakel OSC in"
                            enabled: desk.available && (!!desk.cfg.host || !!desk.status.armed)
                            palette.button: desk.status.armed ? "#5b2b2b" : desk.accent
                            palette.buttonText: desk.status.armed ? "white" : desk.ink
                            font.bold: true
                            onClicked: desk.command({action:desk.status.armed ? "maestroStop" : "maestroStart"})
                        }
                        Label {
                            color: desk.soft; wrapMode: Text.Wrap; Layout.fillWidth: true
                            text: desk.status.error || (!desk.cfg.host ? "Stel het Maestro-adres in bij Uitgang & MIDI."
                                  : (desk.status.armed ? "" : "Stuurt niets tot je OSC inschakelt · ")
                                    + desk.cfg.host + " · UDP " + desk.cfg.port + (desk.cfg.mcpPort ? " · MCP " + desk.cfg.mcpPort : "") + " · voorloop " + (desk.cfg.leadMs || 0) + " ms")
                        }
                    }
                }

                // ---------- Deckmix ----------
                ColumnLayout {
                    Label { text: "Deck voor tracktags"; font.pixelSize: 20; color: desk.accent }
                    Label { visible: !desk.decks.length; text: "Nog geen verse decks van de lokale klok."; color: "white" }
                    GridView {
                        id: deckGrid; clip: true; Layout.fillWidth: true; Layout.fillHeight: true
                        readonly property int rows: Math.max(1, Math.ceil(desk.decks.length / 2))
                        cellWidth: Math.max(1, Math.floor(width / 2))
                        cellHeight: Math.max(176, Math.min(240, Math.floor(height / rows)))
                        model: desk.decks
                        delegate: Rectangle {
                            width: deckGrid.cellWidth-6; height: deckGrid.cellHeight-6; radius: 8
                            readonly property bool leads: modelData.sourceId === desk.status.source
                            color: leads ? desk.cardLit : "#202520"
                            border.width: leads ? 2 : 0; border.color: desk.accent
                            readonly property string mapped: modelData.lightTag ? ((desk.cfg.shows || {})[modelData.lightTag] || (/^[0-9a-f]{32}$/.test(modelData.lightTag) ? modelData.lightTag.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/, "$1-$2-$3-$4-$5") : "")) : ""
                            // Channel fader from the Xone MIDI input (0-127), or -1 when unknown.
                            readonly property int fader: { var v = modelData.source === "local" ? desk.midi.local : modelData.source === "peer" ? desk.midi.peer : -1; return v === undefined || v === null ? -1 : v }
                            Column {
                                anchors.fill: parent; anchors.margins: 10; spacing: 4
                                Label { color: "white"; font.bold: true; text: "Deck "+modelData.deck+" · "+modelData.source+(leads ? " · VOLGT TAGS" : "") }
                                Label { width: parent.width; elide: Text.ElideRight; color: "white"; font.pixelSize: 16; text: modelData.title || "Track onbekend" }
                                Label {
                                    color: "#ccdbc5"
                                    text: (modelData.cue ? "Voorbeluisteren" : modelData.playing ? "Speelt" : "Pauze")
                                          + (modelData.bpm > 0 ? " · " + Number(modelData.bpm).toFixed(1) + " BPM" : "")
                                          + " · " + (modelData.lightTag ? "[licht:"+modelData.lightTag+"]" : "Geen lichttag")
                                }
                                Label {
                                    width: parent.width; elide: Text.ElideRight
                                    color: !modelData.lightTag ? desk.soft : !mapped || desk.routeProblem(mapped) ? desk.warn : desk.accent
                                    text: !modelData.lightTag ? "Geen show voor deze track" : !mapped ? "Tag niet gekoppeld" : "→ " + desk.showLabel(mapped) + (desk.routeProblem(mapped) ? " · niet op Maestro" : "")
                                }
                                Loader {
                                    sourceComponent: badgeRow
                                    onLoaded: item.items = Qt.binding(function() { return desk.badges(mapped) })
                                }
                                Item { width: 1; height: 4 }
                                Row {
                                    spacing: 8
                                    Label { text: "Fader"; color: desk.soft; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter }
                                    Rectangle {
                                        visible: fader >= 0
                                        width: 160; height: 10; radius: 5; color: "#2a3127"
                                        anchors.verticalCenter: parent.verticalCenter
                                        Rectangle { width: parent.width * Math.max(0, fader) / 127; height: parent.height; radius: 5; color: desk.accent }
                                    }
                                    Label {
                                        color: fader >= 0 ? "white" : desk.soft; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter
                                        text: fader >= 0 ? Math.round(fader * 100 / 127) + "%" : "onbekend · geen MIDI-ingang"
                                    }
                                }
                            }
                        }
                    }
                    Label { color: "white"; text: desk.midi.ready ? "Bronkeuze via Xone-kanaalfaders" : "Bronkeuze via deckklok" }
                    Label { color: desk.soft; text: desk.midi.last || desk.midi.error || "Nog geen MIDI CC ontvangen"; Layout.fillWidth: true; elide: Text.ElideRight }
                }

                // ---------- Tags & shows ----------
                RowLayout {
                    spacing: 10
                    ListView {
                        id: routes
                        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true; clip: true; spacing: 4
                        model: Object.keys(desk.cfg.shows || {}).sort()
                        delegate: Rectangle {
                            width: routes.width; height: 66; radius: 6
                            color: modelData === desk.editingTag ? desk.cardLit : desk.card
                            border.width: modelData === desk.editingTag ? 2 : 0; border.color: desk.accent
                            readonly property string target: desk.cfg.shows[modelData]
                            Column {
                                anchors.fill: parent; anchors.margins: 8; spacing: 4
                                Label {
                                    width: parent.width; elide: Text.ElideRight; color: "white"
                                    text: "[licht:" + modelData + "]   →   " + desk.showLabel(target)
                                }
                                Row {
                                    spacing: 8
                                    Loader {
                                        sourceComponent: badgeRow
                                        onLoaded: item.items = Qt.binding(function() { return desk.badges(target) })
                                    }
                                    Label { visible: desk.routeProblem(target) !== ""; text: desk.routeProblem(target); color: desk.warn; font.bold: true }
                                }
                            }
                            MouseArea {
                                anchors.fill: parent
                                onClicked: { desk.editingTag=modelData; tagInput.text=modelData; desk.setShowInput(desk.cfg.shows[modelData]); formError.text="" }
                            }
                        }
                    }
                    ColumnLayout {
                        Layout.fillWidth: true; Layout.preferredWidth: 1
                        Label { color: desk.accent; font.pixelSize: 20; text: desk.editingTag ? "Koppeling bewerken" : "Nieuwe koppeling" }
                        TextField { id: tagInput; Layout.fillWidth: true; placeholderText: "Tracktag, bijvoorbeeld warmup"; maximumLength: 32 }
                        ComboBox {
                            id: showInput; Layout.fillWidth: true; editable: true
                            model: desk.showNames
                        }
                        Label {
                            Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.soft
                            text: desk.linked ? "Kies een show van Maestro of typ de exacte naam." : "Maestro niet bereikbaar: typ de exacte opgeslagen shownaam."
                        }
                        Loader {
                            sourceComponent: badgeRow
                            onLoaded: item.items = Qt.binding(function() { return desk.badges(showInput.editText.trim()) })
                        }
                        RowLayout {
                            Button {
                                text: "Opslaan"; enabled: desk.available && !desk.status.armed; onClicked: desk.editRoute(false)
                                palette.button: desk.accent; palette.buttonText: desk.ink; font.bold: true
                            }
                            Button { text: "Verwijder"; enabled: !!desk.editingTag && desk.available && !desk.status.armed; onClicked: desk.editRoute(true) }
                            Button { text: "Nieuw"; onClicked: { desk.editingTag=""; tagInput.text=""; desk.setShowInput("") } }
                        }
                        Label { id: formError; color: desk.warn; Layout.fillWidth: true; wrapMode: Text.Wrap }
                        Label { color: desk.soft; Layout.fillWidth: true; wrapMode: Text.Wrap; text: desk.status.armed ? "Stop OSC om koppelingen te wijzigen." : "Zet [licht:warmup] in het trackcommentaar." }
                        Item { Layout.fillHeight: true }
                    }
                }

                // ---------- Helderheid ----------
                ColumnLayout {
                    spacing: 8
                    Label {
                        Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.soft
                        text: "Te fel op de vloer? Tik − bij de groep. Het geldt meteen in alle shows en cues; 100 % is wat de Stage had. Maestro bewaart de stand, ook als de deck uit staat."
                    }
                    // Global level over OSC: every light, the laser too.
                    Rectangle {
                        Layout.fillWidth: true; implicitHeight: 64; radius: 8; color: desk.cardLit
                        RowLayout {
                            anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 10; spacing: 8
                            ColumnLayout {
                                spacing: 0; Layout.fillWidth: true; Layout.preferredWidth: 1
                                Label { Layout.fillWidth: true; text: "Alles"; color: "white"; font.pixelSize: 18; font.bold: true }
                                Label { Layout.fillWidth: true; elide: Text.ElideRight; text: "Globale helderheid via OSC, ook de laser"; color: desk.soft; font.pixelSize: 12 }
                            }
                            Button { text: "−"; font.pixelSize: 22; implicitWidth: 64; implicitHeight: 48; enabled: desk.available && !!desk.cfg.host; onClicked: desk.globalSet((desk.dim.global || 100) - 10) }
                            Label { text: (desk.dim.global || 100) + " %"; color: (desk.dim.global || 100) < 100 ? desk.warn : "white"; font.pixelSize: 26; font.bold: true; horizontalAlignment: Text.AlignHCenter; Layout.preferredWidth: 90 }
                            Button { text: "+"; font.pixelSize: 22; implicitWidth: 64; implicitHeight: 48; enabled: desk.available && !!desk.cfg.host; onClicked: desk.globalSet((desk.dim.global || 100) + 10) }
                            Button { text: "100 %"; implicitWidth: 96; implicitHeight: 48; enabled: desk.available && !!desk.cfg.host; onClicked: desk.globalSet(100) }
                        }
                    }
                    Repeater {
                        model: desk.dimGroups
                        Rectangle {
                            readonly property bool dimmable: modelData.fixtures > 0
                            Layout.fillWidth: true; implicitHeight: 64; radius: 8; color: desk.card
                            RowLayout {
                                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 10; spacing: 8
                                ColumnLayout {
                                    spacing: 2; Layout.fillWidth: true; Layout.preferredWidth: 1
                                    Label { Layout.fillWidth: true; elide: Text.ElideRight; text: "Zone " + modelData.zone + " · " + modelData.name; color: "white"; font.pixelSize: 18; font.bold: true }
                                    Label {
                                        Layout.fillWidth: true; elide: Text.ElideRight; color: desk.soft; font.pixelSize: 12
                                        text: dimmable ? modelData.fixtures + (modelData.fixtures === 1 ? " lamp" : " lampen") + (modelData.skipped ? " · " + modelData.skipped + " zonder helderheidskanaal" : "")
                                                       : "Geen helderheidskanaal: gebruik Alles"
                                    }
                                    Rectangle {
                                        visible: dimmable; Layout.preferredWidth: 220; Layout.maximumWidth: 220; Layout.fillWidth: true; implicitHeight: 6; radius: 3; color: "#2a3127"
                                        Rectangle { width: parent.width * Math.min(100, modelData.percent) / 100; height: parent.height; radius: 3; color: modelData.percent < 100 ? desk.warn : desk.accent }
                                    }
                                }
                                Button { visible: dimmable; text: "−"; font.pixelSize: 22; implicitWidth: 64; implicitHeight: 48; enabled: desk.available; onClicked: desk.dimSet(modelData.zone, modelData.percent - 10) }
                                Label { visible: dimmable; text: modelData.percent + " %"; color: modelData.percent < 100 ? desk.warn : "white"; font.pixelSize: 26; font.bold: true; horizontalAlignment: Text.AlignHCenter; Layout.preferredWidth: 90 }
                                Button { visible: dimmable; text: "+"; font.pixelSize: 22; implicitWidth: 64; implicitHeight: 48; enabled: desk.available; onClicked: desk.dimSet(modelData.zone, modelData.percent + 10) }
                                Button { visible: dimmable; text: "100 %"; implicitWidth: 96; implicitHeight: 48; enabled: desk.available; onClicked: desk.dimSet(modelData.zone, 100) }
                            }
                        }
                    }
                    Label {
                        visible: !desk.dimGroups.length; Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.soft
                        text: !desk.cfg.mcpPort ? "Zet de MCP-poort aan bij Uitgang & MIDI om helderheid per groep te regelen." : "Nog geen groepen gelezen."
                    }
                    Item { Layout.fillHeight: true }
                    RowLayout {
                        Button { text: "Lees van Maestro"; enabled: desk.available && !!desk.cfg.host && !!desk.cfg.mcpPort; onClicked: desk.command({action:"maestroDimRead"}) }
                        Label { Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.warn; text: desk.dim.error || "" }
                    }
                }

                // ---------- Uitgang & MIDI ----------
                ColumnLayout {
                    GridLayout {
                        columns: 4; Layout.fillWidth: true; columnSpacing: 10; rowSpacing: 6
                        Label { color: "white"; text: "Maestro IPv4" }
                        TextField { id: host; Layout.fillWidth: true; placeholderText: "10.0.0.50" }
                        Label { color: "white"; text: "UDP-poort" }
                        SpinBox { id: port; from: 1; to: 65535; editable: true; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "Frase" }
                        ComboBox { id: phrase; model: ["16 beats","32 beats"] }
                        Label { color: "white"; text: "MCP-poort (0 = uit)" }
                        SpinBox { id: mcpPort; from: 0; to: 65535; editable: true; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "MIDI-kanaal" }
                        SpinBox { id: channel; from: 1; to: 16; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "MIDI-ingang" }
                        ComboBox { id: device; Layout.fillWidth: true; displayText: currentText || "Uit · volg deckklok" }
                        Label { color: "white"; text: "CC lokaal" }
                        SpinBox { id: localCC; from: 0; to: 127; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "CC peer" }
                        SpinBox { id: peerCC; from: 0; to: 127; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "Crossfader" }
                        ComboBox { id: crossMode; model: ["Bypass","Lokaal X / peer Y","Lokaal Y / peer X"] }
                        Label { color: "white"; text: "Crossfader CC" }
                        SpinBox { id: crossCC; from: 0; to: 127; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                        Label { color: "white"; text: "Voorloop (ms)" }
                        SpinBox { id: lead; from: 0; to: 1000; stepSize: 50; editable: true; textFromValue: function(v) { return desk.plainNumber(v) }; valueFromText: function(t) { return desk.parseNumber(t) } }
                    }
                    Label {
                        Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.soft
                        text: "Via MCP leest de helper alleen de showlijst en wat Maestro speelt. Wijzigen gaat uitsluitend via OSC. "
                            + "De voorloop stuurt de show zoveel eerder dan de frasegrens, zodat het licht op de tel wisselt. "
                            + "Na een herstart staat OSC uit tot je het inschakelt."
                    }
                    Label { color: desk.soft; text: desk.midi.error || desk.midi.last || "Beweeg beide kanaalfaders na het instellen."; Layout.fillWidth: true; elide: Text.ElideRight }
                    Button {
                        text: "Instellingen opslaan"; enabled: desk.available && !desk.status.armed
                        palette.button: desk.accent; palette.buttonText: desk.ink; font.bold: true
                        onClicked: desk.configure({host:host.text.trim(),port:port.value,mcpPort:mcpPort.value,phrase:phrase.currentIndex===0?16:32,device:device.currentText,channel:channel.value,localCC:localCC.value,peerCC:peerCC.value,cross:["","local-X","local-Y"][crossMode.currentIndex],crossCC:crossCC.value,leadMs:lead.value})
                    }
                    Item { Layout.fillHeight: true }
                }
            }
        }
    }
}
