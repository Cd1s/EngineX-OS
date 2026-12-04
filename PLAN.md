# EngineX OS — Deep Audit & Refactor Plan

## Architecture Overview
- **pkg/providers**: Music service integrations (Spotify, Apple Music, SoundCloud, Deezer, Beatport, NetEase, Self-hosted)
- **pkg/dbhealer**: SQLite database repair and maintenance for Engine OS libraries
- **pkg/rekordbox**: Rekordbox library parsing and analysis
- **pkg/enginedb**: Engine database operations
- **pkg/bridge**, **pkg/prolink**, **pkg/mods**, **pkg/webui**, **pkg/wifi**, **pkg/resourceguard**, **pkg/analyzer**, **pkg/compat**, **pkg/deemixclient**, **pkg/djay**, **pkg/rbstate**: Supporting packages

## Track A / B File Ownership Matrix

| File/Package | Track | Owner |
|--------------|-------|-------|
| pkg/providers/bpm.go | A | Race conditions, channel leaks |
| pkg/providers/applemusic.go | A | Token refresh races, cache invalidation |
| pkg/providers/spotify.go | A | PKCE race, token refresh double-lock |
| pkg/providers/soundcloud.go | B | GoPlus cache, webClientID cache |
| pkg/providers/provider.go | B | SaveJSON atomicity |
| pkg/dbhealer/db.go | B | Transaction handling, WAL checkpointing |
| pkg/rekordbox/sqlite.go | A | Foreign key enforcement, query safety |
| pkg/rekordbox/analysis.go | B | Goroutine management |
| tests/ | Both | Test timeout fixes |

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

## Verification Gates
```bash
go mod tidy && go vet ./... && go test -race ./pkg/rekordbox/... ./pkg/dbhealer/... -timeout 60s && go build ./...
```

## Milestones
1. Create SPEC.md, PLAN.md, PROGRESS.md
2. Fix Track A bugs (5 bugs)
3. Fix Track B bugs (5 bugs)
4. Run verification gates
5. Commit and push to GitHub