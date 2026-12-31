# EngineX Remote Pro

Wireless 4-Deck Booth Controller, Unified USB + Streaming AutoMix DJ Queue, and Authentic Denon Engine OS Booth Screen Lock for [EngineX OS](https://github.com/Cd1s/EngineX-OS).

- **Author:** [@JaviLabarumDJ](https://github.com/JaviLabarumDJ)
- **Android Companion App (APK) & Prebuilt Mod Archive:** [EngineX-Remote-Pro Releases](https://github.com/JaviLabarumDJ/EngineX-Remote-Pro/releases/latest)
- **Android App Source Code:** [JaviLabarumDJ/EngineX-Remote-Pro](https://github.com/JaviLabarumDJ/EngineX-Remote-Pro)

## Features
- **Live 4-Deck Telemetry & Control (`RemoteBridge.qml` + `enginex-remoted`):** WebSocket state streaming (`:17910`), UDP LAN auto-discovery (`:17911`), Transport (Play/Pause/Cue/Sync/KeyLock/Slip), Waveform Seek, BeatJump, Loop, 4-Part Stems (Mute/Solo), and Channel Mixer / Crossfader control.
- **Unified USB/SSD + Streaming AutoMix DJ Queue:** Strictly read-only SQLite browsing of `Engine Library/Database2/m.db` alongside EngineX's localhost gateway (`127.0.0.1:8080`) for logged-in streaming services (TIDAL, Deezer, Spotify, SoundCloud, Beatport, Apple Music, NetEase, Offline, NAS). Uses EngineX's native `/v1/enginex/automix/fade` hook and immediately yields control if the DJ touches any physical deck control.
- **Authentic Denon Engine OS Booth Screen Lock (`ScreenLockOverlay.qml` + `LockTile.qml`):** Full-screen `Overlay.overlay` (`z: 25000`) touch shield with automatic Engine OS Day Mode (Light) / Night Mode (Dark) adaptation, OLED Dim mode, vector Canvas padlock, rotating Platter LCD, live Now Playing / Next Up bar, 1-tap Control Center lock tile, and on-screen 4-digit emergency PIN unlock. Always boots unlocked after a restart.

## Safety
- **Zero real-time audio impact:** Never touches Engine's RT audio callback or audio threads; delegates fades to EngineX's existing `/v1/enginex/automix/fade` endpoint.
- **Read-only library access:** Opens `m.db` strictly with `?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(500)`.
- **Authenticated API:** Reuses EngineX's own Console Access Code / PIN verification.

## Build
```sh
./build.sh
```

## License
GPL-3.0-or-later. Unofficial community Mod, not made or endorsed by inMusic or Denon DJ.
