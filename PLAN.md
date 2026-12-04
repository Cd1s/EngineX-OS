# EngineX OS — Deep Audit & Refactor Plan

## Architecture Overview
- **pkg/providers**: Music service integrations (Spotify, Apple Music, SoundCloud, Deezer, Beatport, NetEase, Self-hosted)
- **pkg/dbhealer**: SQLite database repair and maintenance for Engine OS libraries
- **pkg/rekordbox**: Rekordbox library parsing and analysis
- **pkg/enginedb**: Engine database operations
- **pkg/bridge**, **pkg/prolink**, **pkg/mods**, **pkg/webui**, **pkg/wifi**, **pkg/resourceguard**, **pkg/analyzer**, **pkg/compat**, **pkg/deemixclient**, **pkg/djay**, **pkg/rbstate**: Supporting packages

## Workstreams & File Ownership

Track A (Core/Domain/Storage) — zero overlapping files with Track B:

| File | Responsibility |
|------|----------------|
| `pkg/providers/bpm.go` | BPM store concurrency: `spotifySearch` gate lazy-init race and `enqueuePreview` channel leak |
| `pkg/providers/applemusic.go` | Apple Music developer-token single-flight and lock-order deadlock |
| `pkg/providers/spotify.go` | Spotify CompletePKCE token-save/rollback race |
| `pkg/rekordbox/sqlite_write.go` | Rekordbox SQLite `PRAGMA foreign_keys = ON` for cue/metadata/grid writes |

Track B (Surface/API/CLI/UI/Tests) — zero overlapping files with Track A:

| File | Responsibility |
|------|----------------|
| `pkg/providers/soundcloud.go` | SoundCloud `HasGoPlus` per-instance mutex and `webClientID` cache TTL/renew |
| `pkg/providers/provider.go` | `SaveJSON` serialisation per credential path |
| `pkg/dbhealer/db.go` | Bounded, busy-reporting WAL checkpoint (`checkpointWAL`) |
| `pkg/dbhealer/trackb_checkpoint_test.go` | Regression tests for the WAL checkpoint fix |
| `pkg/providers/trackb_soundcloud_test.go` | Regression tests for the SoundCloud fixes |
| `pkg/providers/savejson_concurrency_test.go` | Regression test for the SaveJSON fix |
| `cmd/enginex-installer/main_test.go` | `TestSigpipeStdoutSubprocess` environment gating |

## Bugs to Fix (10 Total)

### Track A (5 bugs)
1. **BPMStore.spotifySearch race condition** — `spotifyGate` lazy initialization without sync
2. **BPMStore.enqueuePreview channel leak** — Channel created in lock, goroutine started outside
3. **AppleMusic.developerToken deadlock risk** — Multiple lock acquisitions in different orders
4. **Spotify.CompletePKCE race** — Token saved before ExchangeOAuthCredentials, no rollback
5. **Rekordbox sqlite.go foreign key enforcement** — PRAGMA foreign_keys not consistently enabled

### Track B (5 bugs)
6. **SoundCloud.HasGoPlus package-level mutex with instance fields** — Shared state corruption
7. **SoundCloud.webClientID cache never invalidated** — Stale client IDs cause 401 loops
8. **provider.go SaveJSON concurrent write corruption** — No file locking for credential files
9. **dbhealer/db.go WAL checkpoint race** — Checkpoint ran unbounded and ignored busy/connection state; now `checkpointWAL` uses a 5s bounded context, skips on a cancelled heal, and reports a busy WAL
10. **Test timeout fixes** — TestColdCursorLatency300ms and TestPlaylistPathCacheMatchesVendorAcrossTrees

### Track B Regression Tests
| Bug | Test | File |
|-----|------|------|
| 6 | `TestSoundCloudHasGoPlusIsPerInstance` | `pkg/providers/trackb_soundcloud_test.go` |
| 7 | `TestSoundCloudWebClientIDExpiresAndRenews` | `pkg/providers/trackb_soundcloud_test.go` |
| 8 | `TestSaveJSONConcurrentWritesStayValid` | `pkg/providers/savejson_concurrency_test.go` |
| 9 | `TestCheckpointWALTruncatesCompletedWAL`, `TestCheckpointWALSkipsCancelledContext` | `pkg/dbhealer/trackb_checkpoint_test.go` |
| 10 | existing timeout-adjusted tests | `pkg/providers/*_test.go`, `pkg/dbhealer/*_test.go` |

## Dependencies
- Go 1.26.0
- modernc.org/sqlite v1.61.1
- github.com/gorilla/websocket v1.5.3
- Other deps per go.mod

## Verification Commands
```bash
go vet ./...
go build ./...
go test -race -count=1 ./pkg/providers/...
go test -race -count=1 ./pkg/dbhealer/ -timeout 900s
go test -count=1 ./cmd/...
```
Note: the dbhealer `-race` suite exceeds the default 10m `go test` timeout in this
container, so the extended `-timeout 900s` is required for it.

## Milestones
1. Create SPEC.md, PLAN.md, PROGRESS.md
2. Fix Track A bugs (5 bugs)
3. Fix Track B bugs (5 bugs)
4. Run verification gates
5. Commit and push to GitHub
