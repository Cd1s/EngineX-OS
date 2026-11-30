import QtQuick 2.12
import QtQuick.Controls 2.12
import QtQuick.Layouts 1.12
import EngineOS.UI.Style 1.0
import "qrc:/Skins/Embedded/Views/ControlCenter/Tabs/Preferences/Base" as PrefsBase
import "qrc:/Skins/Embedded/Views/ControlCenter/Tabs/Preferences/Entries/Base" as Entry

// DMX Tools: DMX Studio's own output (USB DMX, Art-Net, sACN) without Maestro. Outputs and the
// fixture patch are one JSON document each, so these settings apply together with Apply.
PrefsBase.FlickableTabContent {
    id: tab
    objectName: "maestroToolsTab"
    property var panel
    readonly property var state: panel ? panel.state : ({})
    readonly property var config: state.config || ({})
    readonly property bool running: !!state.running
    readonly property bool configured: !!config.outputs && config.outputs.length > 0
    property bool loaded: false
    property string profile: "LED Par"
    property int universe: 1
    readonly property var profiles: ["LED Par", "LED Bar", "Moving Head Beam", "Moving Head Wash",
        "Moving Head Spot", "Moving Head 3-in-1", "Smoke"]
    readonly property var effects: ["Circle", "8-Figure", "Pan-Tilt Sweep", "Static"]

    // Working copy of the tools settings; filled once from the helper.
    property var draft: ({})
    function numbers(from, to, step) {
        var list = []
        for (var i = from; i <= to; i += (step || 1)) list.push(String(i))
        return list
    }
    function put(key, value) {
        var d = Object.assign({}, draft)
        d[key] = value
        draft = d
    }
    onConfigChanged: if (!loaded && config.outputs) {
        draft = Object.assign({}, config)
        outputs.text = JSON.stringify(config.outputs, null, 2)
        patch.text = JSON.stringify(config.patch || [], null, 2)
        loaded = true
    }
    function apply() {
        try {
            var c = Object.assign({}, draft)
            c.outputs = JSON.parse(outputs.text || "[]")
            c.patch = JSON.parse(patch.text || "[]")
            panel.request({action: "configure", config: c})
        } catch (error) {
            panel.toolsError = "Check the JSON in Outputs and Fixture patch."
        }
    }
    function addFixture() {
        try {
            var fixtures = JSON.parse(patch.text || "[]")
            fixtures.push({profile: profile, address: address.value, universe: universe, x: 0.5, y: 0.5, gobo: 0, beam: 0, mode: 0})
            patch.text = JSON.stringify(fixtures, null, 2)
        } catch (error) {
            panel.toolsError = String(error)
        }
    }
    Timer {
        interval: 150
        running: flashEntry.held
        repeat: true
        onTriggered: tab.panel.request({action: "flash", held: true})
    }

    component JsonArea: Rectangle {
        property alias text: area.text
        property alias placeholderText: area.placeholderText
        Layout.fillWidth: true
        Layout.preferredWidth: 540
        color: Style.surface02Color
        TextArea {
            id: area
            anchors.fill: parent
            anchors.margins: 12
            wrapMode: TextEdit.Wrap
            selectByMouse: true
            color: Style.font01Color
            placeholderTextColor: Style.font02Color
            font.family: "monospace"
            font.pixelSize: 16
            background: Rectangle { color: area.activeFocus ? Style.surface04Color : Style.surface03Color }
        }
    }

    content: [
        NativeSection {
            first: true
            label: "Direct DMX output"
            Entry.PrefsValueEntry {
                objectName: "toolsState"
                text: "Output"
                value: tab.panel.toolsError || (tab.panel.helperOnline && !tab.configured
                    ? "Add an output below and apply" : tab.panel.message)
                textItem.color: tab.panel.toolsError ? Style.systemOrange01Color : tab.running ? Style.active01Color : Style.font02Color
            }
            Entry.PrefsButtonEntry {
                objectName: "toolsStart"
                text: tab.running ? "DMX is running" : "Start DMX"
                buttonText: tab.running ? "Blackout" : "Start"
                enabled: tab.running || tab.panel.helperOnline && tab.configured
                onClicked: {
                    if (tab.running) {
                        tab.put("smokeArmed", false)
                        tab.panel.request({action: "stop"})
                    } else {
                        tab.panel.request({action: "start"})
                    }
                }
            }
            Entry.PrefsButtonEntry {
                objectName: "toolsApply"
                text: "Apply the settings on this tab"
                buttonText: "Apply"
                enabled: tab.loaded
                onClicked: tab.apply()
            }
        },
        NativeSection {
            label: "Outputs"
            JsonArea {
                id: outputs
                Layout.preferredHeight: 150
                placeholderText: '[{"protocol":"artnet","universe":1,"host":"192.168.1.50"}]'
            }
            NativeHint {
                text: "Name the host or device: internal universe 1 is Art-Net 0. USB: ftdi with device /dev/ttyUSB0, or udmx with bus and address. sACN uses host and universe."
            }
        },
        NativeSection {
            label: "Fixture patch"
            Entry.ListEntry {
                text: "Universe"
                style: 1
                values: tab.numbers(1, 64)
                currentValue: String(tab.universe)
                onSelected: function(index) { tab.universe = index + 1 }
            }
            Entry.ListEntry {
                id: address
                property int value: 1
                text: "Address"
                style: 1
                values: tab.numbers(1, 512)
                currentValue: String(value)
                onSelected: function(index) { value = index + 1 }
            }
            Repeater {
                model: tab.profiles
                delegate: NativeChoice {
                    text: modelData
                    selected: tab.profile === modelData
                    onChosen: tab.profile = modelData
                }
            }
            Entry.PrefsButtonEntry {
                text: "Add " + tab.profile + " at " + tab.universe + "." + address.value
                buttonText: "Add"
                onClicked: tab.addFixture()
            }
            JsonArea {
                id: patch
                Layout.preferredHeight: 180
                placeholderText: "[]"
            }
            NativeHint {
                text: "Generic profiles: check the channel order in the fixture manual. x and y run from 0 to 1 across the stage; gobo, beam, mode and strobe from 0 to 255. Stop DMX before changing outputs or the patch."
            }
        },
        NativeSection {
            label: "Beat and effect"
            Entry.SwitchEntry {
                text: "Follow the MASTER deck"
                checkedExternally: tab.panel.followDeck
                onClicked: {
                    tab.panel.followDeck = !tab.panel.followDeck
                    tab.panel.request({action: "follow", enabled: tab.panel.followDeck})
                }
            }
            NativeHint { text: tab.panel.followDeck ? tab.panel.clockText : "The BPM below sets the tempo." }
            Entry.ListEntry {
                text: "BPM"
                style: 1
                enabled: !tab.panel.followDeck
                values: tab.numbers(20, 300)
                currentValue: String(tab.draft.bpm || 120)
                onSelected: function(index) { tab.put("bpm", index + 20) }
            }
            Entry.ListEntry {
                text: "Effect"
                values: tab.effects
                currentValue: tab.draft.effect || "Circle"
                onSelected: function(index) { tab.put("effect", tab.effects[index]) }
            }
            Entry.ListEntry {
                text: "Scene change every (beats)"
                style: 1
                values: tab.numbers(0, 256)
                currentValue: String(tab.draft.phraseBeats || 0)
                onSelected: function(index) { tab.put("phraseBeats", index) }
            }
            Entry.SwitchEntry {
                text: "MIDI clock out (24 PPQN)"
                checkedExternally: !!tab.draft.midiClock
                onClicked: tab.put("midiClock", !tab.draft.midiClock)
            }
        },
        NativeSection {
            label: "Colour"
            Repeater {
                model: [["intensity", "Master intensity", 0], ["red", "Red", 255], ["green", "Green", 255], ["blue", "Blue", 255]]
                delegate: Entry.PrefsSliderEntry {
                    readonly property string key: modelData[0]
                    text: modelData[1]
                    from: 0
                    to: 255
                    stepSize: 1
                    sliderValue: tab.draft[key] === undefined ? modelData[2] : tab.draft[key]
                    sliderValueText: String(Math.round(value))
                    onSliderMoved: tab.put(key, Math.round(value))
                }
            }
        },
        NativeSection {
            label: "Smoke"
            Entry.PrefsSliderEntry {
                text: "Level"
                from: 0
                to: 255
                stepSize: 1
                sliderValue: tab.draft.smokeLevel || 0
                sliderValueText: String(Math.round(value))
                onSliderMoved: tab.put("smokeLevel", Math.round(value))
            }
            Entry.ListEntry {
                text: "Every (seconds)"
                style: 1
                values: tab.numbers(1, 600)
                currentValue: String(Math.min(600, tab.draft.smokeInterval || 30))
                onSelected: function(index) { tab.put("smokeInterval", index + 1) }
            }
            Entry.ListEntry {
                text: "For (seconds)"
                style: 1
                values: tab.numbers(0, 60)
                currentValue: String(tab.draft.smokeDuration || 0)
                onSelected: function(index) { tab.put("smokeDuration", index) }
            }
            Entry.SwitchEntry {
                text: "Smoke armed"
                checkedExternally: !!tab.draft.smokeArmed
                onClicked: tab.put("smokeArmed", !tab.draft.smokeArmed)
            }
            Entry.PrefsEntry {
                id: flashEntry
                text: "Smoke flash (hold)"
                readonly property bool held: flashButton.pressed
                enabled: !!tab.draft.smokeArmed && tab.running
                Entry.PrefsEntryButton {
                    id: flashButton
                    anchors { right: parent.right; rightMargin: 24; verticalCenter: parent.verticalCenter }
                    implicitWidth: 136
                    text: "Hold"
                    opacity: enabled ? 1 : 0.3
                    onPressed: tab.panel.request({action: "flash", held: true})
                    onReleased: tab.panel.request({action: "flash", held: false})
                    onCanceled: tab.panel.request({action: "flash", held: false})
                }
            }
            NativeHint {
                text: "Apply after changing these. Duration 0 is flash only. A flash stops within half a second when you let go; smoke disarms after a restart or blackout. Only fixtures with the Smoke profile smoke."
            }
        },
        NativeSection {
            label: "Stage"
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredWidth: 540
                Layout.preferredHeight: 300
                color: Style.surface02Color
                Canvas {
                    id: stage
                    anchors.fill: parent
                    anchors.margins: 12
                    property var frames: tab.state.frames
                    onFramesChanged: requestPaint()
                    onVisibleChanged: if (visible) requestPaint()
                    onPaint: {
                        var ctx = getContext("2d")
                        ctx.clearRect(0, 0, width, height)
                        var fixtures = tab.config.patch || []
                        for (var i = 0; i < fixtures.length; ++i) {
                            var f = fixtures[i], x = (f.x === undefined ? 0.5 : f.x) * width, y = (f.y === undefined ? 0.5 : f.y) * height
                            var frame = tab.state.frames && tab.state.frames[String(f.universe)] || []
                            ctx.fillStyle = tab.running ? String(Style.active01Color) : String(Style.font02Color)
                            ctx.beginPath(); ctx.arc(x, y, 12, 0, Math.PI * 2); ctx.fill()
                            ctx.fillStyle = String(Style.font01Color)
                            ctx.fillText(f.profile + " U" + f.universe + ":" + f.address, x + 16, y)
                            if (f.profile.indexOf("Moving Head") === 0) {
                                var pan = ((frame[f.address - 1] || 0) * 256 + (frame[f.address] || 0)) / 65535
                                var tilt = ((frame[f.address + 1] || 0) * 256 + (frame[f.address + 2] || 0)) / 65535
                                ctx.strokeStyle = String(Style.active01Color)
                                ctx.beginPath(); ctx.moveTo(x, y); ctx.lineTo(x + (pan - 0.5) * 160, y + (tilt - 0.5) * 160); ctx.stroke()
                            }
                        }
                    }
                }
                Text {
                    anchors.centerIn: parent
                    visible: !(tab.config.patch && tab.config.patch.length)
                    text: "No fixtures in the patch"
                    color: Style.font02Color
                    font: Style.fontH2
                }
            }
        },
        NativeSection {
            label: "Channel monitor · universe " + tab.universe
            Grid {
                id: channelGrid
                Layout.fillWidth: true
                Layout.preferredWidth: 540
                columns: Math.max(1, Math.min(16, Math.floor((width + spacing) / (60 + spacing))))
                spacing: 4
                readonly property var levels: tab.state.frames && tab.state.frames[String(tab.universe)] || []
                Repeater {
                    model: 512
                    Rectangle {
                        width: Math.floor((channelGrid.width + channelGrid.spacing) / channelGrid.columns) - channelGrid.spacing
                        height: 36
                        readonly property int level: channelGrid.levels[index] || 0
                        color: Qt.tint(Style.surface02Color, Qt.rgba(Style.active01Color.r, Style.active01Color.g, Style.active01Color.b, level / 400))
                        Text {
                            anchors.centerIn: parent
                            text: (index + 1) + "·" + parent.level
                            font.family: Style.fontH2.family
                            font.pixelSize: 12
                            color: Style.font01Color
                        }
                    }
                }
            }
        },
        Item { Layout.preferredHeight: 32 }
    ]
}
