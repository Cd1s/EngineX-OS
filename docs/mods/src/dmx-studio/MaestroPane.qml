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
    property alias screen: views.currentIndex
    property string editingTag: ""
    property bool settingUp: false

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
    function badges(target) {
        var info = showInfo(target)
        if (!info) return []
        var list = []
        if (info.laser) list.push({text:"LASER", bg:"#e5484d", fg:"white"})
        list.push(info.auto ? {text:"LOOPT ZELF · " + clock(info.seconds), bg:"#2b3822", fg:accent}
                            : {text:"HANDMATIG", bg:"#3a3324", fg:warn})
        var range = energyRange(info)
        if (range) list.push({text:"ENERGIE " + range, bg:"#262d21", fg:soft})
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

    ColumnLayout {
        anchors.fill: parent; anchors.margins: 10; spacing: 8
        RowLayout {
            Layout.fillWidth: true
            Label { text: "MaestroDMX"; color: desk.accent; font.pixelSize: 24; font.bold: true }
            Item { Layout.fillWidth: true }
            Label {
                color: desk.linked ? desk.accent : desk.soft
                text: !desk.available ? "" : !desk.cfg.host || !desk.cfg.mcpPort ? "○ Terugmelding uit" : desk.linked ? "● Maestro verbonden" : "○ Maestro niet bereikbaar"
            }
            Label { text: !desk.available ? "Helper offline" : desk.status.armed ? "● OSC actief" : "○ OSC uit"; color: "white" }
            Button { text: desk.settingUp ? "Terug" : "Uitgang && MIDI"; enabled: desk.available; onClicked: { if (desk.settingUp) desk.settingUp=false; else desk.openSettings() } }
        }
        TabBar {
            id: views; visible: !desk.settingUp; Layout.fillWidth: true
            TabButton { text: "Showregie" }
            TabButton { text: "Deckmix" }
            TabButton { text: "Tags && shows" }
        }
        StackLayout {
            Layout.fillWidth: true; Layout.fillHeight: true
            currentIndex: desk.settingUp ? 3 : views.currentIndex

            // ---------- Showregie ----------
            ColumnLayout {
                spacing: 8
                RowLayout {
                    Layout.fillWidth: true; Layout.fillHeight: true; spacing: 8
                    Rectangle {
                        color: "#262d21"; radius: 8; Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true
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
                            Item { Layout.fillHeight: true }
                            Label {
                                Layout.fillWidth: true; wrapMode: Text.Wrap
                                visible: !!desk.status.sent
                                readonly property bool confirmed: !!desk.playing && desk.showInfo(desk.status.sent) !== null && desk.showInfo(desk.status.sent).id === desk.playing.showId
                                color: confirmed ? desk.accent : desk.warn
                                text: confirmed ? "✓ Aanvraag bevestigd door Maestro"
                                    : desk.playing ? "Aangevraagd: " + desk.showLabel(desk.status.sent) + ". Maestro speelt iets anders."
                                    : "Geen terugmelding van Maestro."
                            }
                        }
                    }
                    Rectangle {
                        color: "#1b201b"; radius: 8; Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true
                        ColumnLayout {
                            anchors.fill: parent; anchors.margins: 16; spacing: 4
                            Label { text: "VOLGENDE FRASEGRENS"; color: "#bbcab0" }
                            Label { text: desk.showLabel(desk.status.next) || "Geen wissel"; color: desk.accent; font.pixelSize: 28; font.bold: true; Layout.fillWidth: true; elide: Text.ElideRight }
                            Label { text: desk.status.source || "Wacht op een spelend deck"; color: "white"; Layout.fillWidth: true; elide: Text.ElideMiddle }
                            Loader {
                                sourceComponent: badgeRow
                                onLoaded: item.items = Qt.binding(function() { return desk.badges(desk.status.next) })
                            }
                            Item { Layout.fillHeight: true }
                            Label {
                                Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.warn
                                visible: !!desk.status.next && desk.routeProblem(desk.status.next) !== ""
                                text: "Deze show staat niet op Maestro. Controleer de koppeling bij Tags & shows."
                            }
                        }
                    }
                }
                Label { color: "white"; text: desk.status.valid ? Number(desk.status.bpm).toFixed(1)+" BPM   ·   Beat "+desk.status.beat+" / "+desk.cfg.phrase : "Wacht op deckklok" }
                ProgressBar { Layout.fillWidth: true; from: 0; to: desk.cfg.phrase || 32; value: desk.status.valid ? desk.status.beat : 0 }
                Label {
                    Layout.fillWidth: true; elide: Text.ElideRight; color: desk.soft
                    visible: !!desk.playing && !!desk.playing.show
                    text: "Cueknoppen op je MIDI-controller kiezen nu posities in " + (desk.playing ? desk.playing.show : "") + "."
                }
                RowLayout {
                    Button { text: desk.status.armed ? "Stop OSC" : "Schakel OSC in"; enabled: desk.available && (!!desk.cfg.host || desk.status.armed); onClicked: desk.command({action:desk.status.armed ? "maestroStop" : "maestroStart"}) }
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
                    cellWidth: Math.max(1,Math.floor(width/2)); cellHeight: 150
                    model: desk.decks
                    delegate: Rectangle {
                        width: deckGrid.cellWidth-6; height: deckGrid.cellHeight-6; radius: 6
                        color: modelData.sourceId === desk.status.source ? "#2b3822" : "#202520"
                        readonly property string mapped: modelData.lightTag ? ((desk.cfg.shows || {})[modelData.lightTag] || (/^[0-9a-f]{32}$/.test(modelData.lightTag) ? modelData.lightTag.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/, "$1-$2-$3-$4-$5") : "")) : ""
                        Column {
                            anchors.fill: parent; anchors.margins: 9; spacing: 4
                            Label { color: "white"; font.bold: true; text: "Deck "+modelData.deck+" · "+modelData.source+(modelData.sourceId===desk.status.source ? " · VOLGT TAGS" : "") }
                            Label { width: parent.width; elide: Text.ElideRight; color: "white"; text: modelData.title || "Track onbekend" }
                            Label { color: "#ccdbc5"; text: (modelData.cue ? "Voorbeluisteren" : modelData.playing ? "Speelt" : "Pauze")+" · "+(modelData.lightTag ? "[licht:"+modelData.lightTag+"]" : "Geen lichttag") }
                            Label {
                                width: parent.width; elide: Text.ElideRight
                                color: !modelData.lightTag ? desk.soft : !mapped || desk.routeProblem(mapped) ? desk.warn : desk.accent
                                text: !modelData.lightTag ? "Geen show voor deze track" : !mapped ? "Tag niet gekoppeld" : "→ " + desk.showLabel(mapped) + (desk.routeProblem(mapped) ? " · niet op Maestro" : "")
                            }
                            Loader {
                                sourceComponent: badgeRow
                                onLoaded: item.items = Qt.binding(function() { return desk.badges(mapped) })
                            }
                            Label { color: desk.accent; text: { var val=modelData.source==="local"?desk.midi.local:modelData.source==="peer"?desk.midi.peer:-1; return val>=0 ? "Kanaalfader "+Math.round(val*100/127)+"%" : "Kanaalfader onbekend" } }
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
                        color: modelData === desk.editingTag ? "#2b3822" : "#1b201b"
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
                        Button { text: "Opslaan"; enabled: desk.available && !desk.status.armed; onClicked: desk.editRoute(false) }
                        Button { text: "Verwijder"; enabled: !!desk.editingTag && desk.available && !desk.status.armed; onClicked: desk.editRoute(true) }
                        Button { text: "Nieuw"; onClicked: { desk.editingTag=""; tagInput.text=""; desk.setShowInput("") } }
                    }
                    Label { id: formError; color: desk.warn; Layout.fillWidth: true; wrapMode: Text.Wrap }
                    Label { color: desk.soft; Layout.fillWidth: true; wrapMode: Text.Wrap; text: desk.status.armed ? "Stop OSC om koppelingen te wijzigen." : "Zet [licht:warmup] in het trackcommentaar." }
                    Item { Layout.fillHeight: true }
                }
            }

            // ---------- Uitgang & MIDI ----------
            ColumnLayout {
                GridLayout {
                    columns: 4; Layout.fillWidth: true
                    Label { color: "white"; text: "Maestro IPv4" }
                    TextField { id: host; Layout.fillWidth: true; placeholderText: "10.0.0.50" }
                    Label { color: "white"; text: "UDP-poort" }
                    SpinBox { id: port; from: 1; to: 65535; editable: true }
                    Label { color: "white"; text: "Frase" }
                    ComboBox { id: phrase; model: ["16 beats","32 beats"] }
                    Label { color: "white"; text: "MCP-poort (0 = uit)" }
                    SpinBox { id: mcpPort; from: 0; to: 65535; editable: true }
                    Label { color: "white"; text: "MIDI-kanaal" }
                    SpinBox { id: channel; from: 1; to: 16 }
                    Label { color: "white"; text: "MIDI-ingang" }
                    ComboBox { id: device; Layout.fillWidth: true; displayText: currentText || "Uit · volg deckklok" }
                    Label { color: "white"; text: "CC lokaal" }
                    SpinBox { id: localCC; from: 0; to: 127 }
                    Label { color: "white"; text: "CC peer" }
                    SpinBox { id: peerCC; from: 0; to: 127 }
                    Label { color: "white"; text: "Crossfader" }
                    ComboBox { id: crossMode; model: ["Bypass","Lokaal X / peer Y","Lokaal Y / peer X"] }
                    Label { color: "white"; text: "Crossfader CC" }
                    SpinBox { id: crossCC; from: 0; to: 127 }
                    Label { color: "white"; text: "Voorloop (ms)" }
                    SpinBox { id: lead; from: 0; to: 1000; stepSize: 50; editable: true }
                }
                Label {
                    Layout.fillWidth: true; wrapMode: Text.Wrap; color: desk.soft
                    text: "Via MCP leest de helper alleen de showlijst en wat Maestro speelt. Wijzigen gaat uitsluitend via OSC. "
                        + "De voorloop stuurt de show zoveel eerder dan de frasegrens, zodat het licht op de tel wisselt. "
                        + "Na een herstart staat OSC uit tot je het inschakelt."
                }
                Label { color: desk.soft; text: desk.midi.error || desk.midi.last || "Beweeg beide kanaalfaders na het instellen."; Layout.fillWidth: true; elide: Text.ElideRight }
                Button { text: "Instellingen opslaan"; enabled: desk.available && !desk.status.armed
                    onClicked: desk.configure({host:host.text.trim(),port:port.value,mcpPort:mcpPort.value,phrase:phrase.currentIndex===0?16:32,device:device.currentText,channel:channel.value,localCC:localCC.value,peerCC:peerCC.value,cross:["","local-X","local-Y"][crossMode.currentIndex],crossCC:crossCC.value,leadMs:lead.value})
                }
                Item { Layout.fillHeight: true }
            }
        }
    }
}
