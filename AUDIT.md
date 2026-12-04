# EngineX OS — Deep Audit & Final Audit

Audit of the repository for logic bugs, security vulnerabilities, race conditions, leaks,
SQLite integrity issues and maintainability bottlenecks. Ten bugs were found; all are fixed,
each with a regression test where the bug was behavioural. This file records the findings,
the fixes and the verification.

## Findings (10)

| # | Bug | Location | Track | Status | Regression / verification |
|---|-----|----------|-------|--------|---------------------------|
| 1 | `BPMStore.spotifySearch` race condition: `spotifyGate` lazy-initialised without sync | `pkg/providers/bpm.go` | A (core) | fixed | gate is pre-filled under the mutex; slot take/return uses the channel token |
| 2 | `BPMStore.enqueuePreview` channel leak: channel created in lock, worker goroutine started outside | `pkg/providers/bpm.go` | A (core) | fixed | worker started via `sync.Once` outside the mutex; full queue retries later |
| 3 | `AppleMusic.developerToken` deadlock risk: multiple lock acquisitions in different orders | `pkg/providers/applemusic.go` | A (core) | fixed | lock order flattened; single-flight `tokenFetch` for developer-token fetches |
| 4 | `Spotify.CompletePKCE` race: token saved before `ExchangeOAuthCredentials`, no rollback | `pkg/providers/spotify.go` | A (core) | fixed | token update and session-closed check under one lock; token update skipped if another caller won |
| 5 | Rekordbox SQLite writes missing `PRAGMA foreign_keys = ON` (cue/metadata/grid updates) | `pkg/rekordbox/sqlite_write.go` | A (storage) | fixed | `PRAGMA foreign_keys = ON` executed before journal mode in all three writers |
| 6 | `SoundCloud.HasGoPlus` used a package-level mutex with instance fields (shared state corruption) | `pkg/providers/soundcloud.go` | B (surface) | fixed | per-instance mutex; `TestSoundCloudHasGoPlusIsPerInstance` |
| 7 | `SoundCloud.webClientID` cache never invalidated (stale client IDs cause 401 loops) | `pkg/providers/soundcloud.go` | B (surface) | fixed | cache carries the fetch time with a 24h TTL and honours explicit renew; `TestSoundCloudWebClientIDExpiresAndRenews` |
| 8 | `provider.go SaveJSON` concurrent write corruption (no serialisation per credential path) | `pkg/providers/provider.go` | B (surface) | fixed | per-path mutex serialises concurrent writes; `TestSaveJSONConcurrentWritesStayValid` |
| 9 | `dbhealer/db.go` WAL checkpoint race: unbounded, ignored busy/connection state | `pkg/dbhealer/db.go` | B (surface) | fixed | `checkpointWAL`: 5s bounded context, skips on a cancelled heal, reports a busy WAL; `TestCheckpointWALTruncatesCompletedWAL`, `TestCheckpointWALSkipsCancelledContext` |
| 10 | Test timeout fixes: `TestColdCursorLatency300ms`, `TestPlaylistPathCacheMatchesVendorAcrossTrees` | `pkg/providers/*_test.go`, `pkg/dbhealer/*_test.go` | B (tests) | fixed | tests re-tuned to the real deadlines; suites green |

Regression tests for Track B (6-9) live in `pkg/providers/trackb_soundcloud_test.go`,
`pkg/providers/savejson_concurrency_test.go` and `pkg/dbhealer/trackb_checkpoint_test.go`.
Track A fixes are covered by the existing provider/dbhealer/rekordbox suites
(race detectors on).

## Final audit (this pass)

- `cmd/enginex-installer` `TestSigpipeStdoutSubprocess` was environment-gated: the child
  subprocess runs the mode B flow, which needs root plus `python3`, `mke2fs`, `debugfs`,
  `e2fsck` and `dumpe2fs`. The test now calls `need(t, "python3", "mke2fs", "debugfs", "e2fsck", "dumpe2fs")`
  like its sibling mode B tests, so it skips in constrained environments instead of
  spawning a child that dies on the broken stdout.
- Docs (`SPEC.md`, `PLAN.md`, `PROGRESS.md`) were synchronised with the fixes.

## Verification

- `go vet ./...` — exit 0
- `go build ./...` — exit 0
- `go test -race -count=1 ./pkg/providers/...` — ok (42s)
- `go test -race -count=1 ./pkg/dbhealer/ -timeout 900s` — ok (826s; the dbhealer -race
  suite exceeds the default 10m `go test` timeout, so the extended timeout is required)
- `go test -count=1 ./cmd/...` — ok
- Targeted dbhealer heal/checkpoint tests — ok

## Publication
- Branch `cez/38e1a805` pushed to the fork `Djpd66/EngineX-OS`.
- PR #392 open: https://github.com/Cd1s/EngineX-OS/pull/392 (base `Cd1s/EngineX-OS:main`).
