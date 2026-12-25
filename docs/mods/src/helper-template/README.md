# Mod helper template (Go)

The decks run Engine OS without Python, a compiler or a package manager. A Mod is:

- QML (`Panel.qml` and other files listed in `mod.json` → `qmlFiles`);
- optionally a busybox `sh` lifecycle script (`mod.json` → `script`), run as `start.sh start` / `start.sh stop`;
- optionally a **static helper binary per CPU**: `linux/arm` `GOARM=7` (all gen-1 and gen-2 armhf decks) and `linux/arm64` (PRIME 4 G2 / SYSTEM ONE). Go with `CGO_ENABLED=0` is recommended: no runtime dependency on the deck.

Build both helpers on your computer:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o bin/helper-armv7 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/helper-arm64 .
```

Then pack `mod.json`, your QML, `start.sh` and `bin/` (keep the executable bits) into a `.tar.gz` (up to 16 MiB).
`main.go` shows the contract the official Mods follow: loopback-only JSON on a fixed port, `GET /status`, `POST /action`,
a `health` command for `start.sh`, the PID in `$ENGINEX_MOD_STATE/<id>/helper.pid`, and SIGTERM to stop.
The official Mods' shared helper (`../helper`, `../modkit`) is a larger example of the same contract.

## A tile in the Control Center

Your Mod can add tiles of its own to the Control Center. They come after the tiles that are there already, next to those of other
Mods, and you do not replace `ControlCenterTab.qml` for it: a copy of that file hides the tiles of every other Mod and whatever
EngineX adds to it later.

This needs EngineX OS 5.4.0.5 r2 or later. An older one ignores the entry: your Mod installs and works, without the tile.

```json
{
  "id": "my-mod",
  "name": "My Mod",
  "version": "1.0.0",
  "qmlFiles": { "Tile.qml": "EngineXMods/my-mod/Tile.qml" },
  "controlCenterTiles": [ { "file": "Tile.qml", "order": 20 } ]
}
```

- `file`: one of your `qmlFiles`. Its target is `EngineXMods/<your id>/<Name>.qml`.
- `order`: 0 to 99, small first, 50 if you leave it out. Tiles with the same number are sorted by Mod id.
- `wide`: `true` for a tile twice as wide.

`Tile.qml` is one file with one item. This one uses the button of the stock tiles, so it follows Day Mode by itself:

```qml
import QtQuick
import "qrc:/Skins/Embedded/Views/ControlCenter/Tabs/ControlCenter/Entries/Base"

CCButtonEntry {
    text: "My Mod"
    icon.source: "qrc:/Skins/UIKit/Icons/Quantise.png"
    onClicked: {
        const x = new XMLHttpRequest()
        x.open("POST", "http://127.0.0.1:17900/action")   // your own helper
        x.send("{}")
    }
}
```

What to know:

- **Size.** The tile is 256 x 104, or 536 x 104 when wide. EngineX sets the size and cuts off what is larger. UI Scale, portrait
  screens and a full page are taken care of. The background is there already; if you paint your own, give it `radius: 16`.
- **It lives only while it is seen.** The tile is loaded when the Control Center is open on its first page, and removed when it is
  closed or another tab is chosen. A timer in it does not run in the background. Keep what must last in your helper and ask for it in
  `Component.onCompleted`.
- **Be quick.** Everything in a tile runs in the deck's interface. Ask your helper with an `XMLHttpRequest`, never wait in a loop.
- **One file.** A tile cannot use a second QML file of yours as a type; put small parts into the same file with
  `component Knob: Rectangle { ... }`. It may import modules (`QtQuick`, `UIKit.Style`) and stock files by `qrc:/...`, no other
  paths. It cannot open a window. At most 64 KiB.
- **How many.** Up to 4 tiles for one Mod. The page shows 8 tiles of Mods in all; each further row makes every tile smaller, so one
  tile that opens your panel is better than four buttons.
- **Languages.** The text is yours. `root.scLang` is the language of the screen (`en`, `zh-Hans`, `zh-Hant`, `es`).
- **If it does not load,** its place stays closed and everything else works. The log of the deck (Web Console) then has a line
  `EngineX: Control Center tile ... left out`, and above it the file and the line with the mistake.
- **After an update** of your Mod the open Control Center shows the new tile within a few seconds, without a restart.
- Tiles are shown in the Standard performance mode only, like the screens of Mods.
- **Keys.** Write them exactly as here: `controlCenterTiles`, `file`, `order`, `wide`. Other letters (`Order`) are refused.

## A screen of Engine that you change

A Mod can replace a screen: put your changed copy into the package and name its place in `qmlFiles`, for example
`"BrowseView.qml": "Skins/Embedded/Views/Browse/BrowseView.qml"`. Take the copy from a unit that runs a released version; its screens
lie in `/data/enginex/ui/packs/en` on it.

**You build it once.** From EngineX OS 5.4.0.5 r8 on, a copy that was made for an older version keeps working in every later one:

- The unit knows its screens of every released version since 5.4.0.1. It finds the one your copy was made of and sees what you changed in it.
- What EngineX has changed on that screen since then is laid into your copy. What you changed stays as you wrote it.
- Where both changed the same thing, yours stays. EngineX's part of it is missing then, and the Web Console says how many places that are.
- Two Mods that change different things on one screen work together. Where they change the same thing, the Mod whose `id` comes later
  in the alphabet wins; it is the same after every start.
- It is made when the Mod is switched on and once after an update of EngineX, on the unit. Your package is never changed.

To make it easy for the unit (none of it is a must):

- Begin with the untouched copy of one version, and do not mix pieces of two versions in one file.
- Keep the names (`id`) and the functions that are there; add your own beside them. Layout, line breaks and comments do not matter.
- Put what is new into objects of its own instead of rewriting a long one that is there.
- Change as few screens as you can. For a button of your own take a tile (above), not a copy of `ControlCenterTab.qml`.
- The file must be right: with one missing bracket the unit cannot read it and shows it exactly as you wrote it, as older versions of
  EngineX do. The packer on the website and `qmllint` find such a mistake.

In the Web Console, Mods, your Mod then says for which version its screens were made and what this version added to them.

For every Mod, with tiles or without: at most 512 files in `qmlFiles` and `assets` together, 8 MiB of QML and 16 MiB of assets. On a USB
drive the deck reads up to 32 MiB of Mods.

The deck checks all this when the Mod is installed and says what is wrong; the packer on
[enginexdj.com/#mods](https://enginexdj.com/#mods) checks the same in your browser.
