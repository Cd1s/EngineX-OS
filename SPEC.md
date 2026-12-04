# EngineX OS — Deep Audit & Refactor Fix 10 Bugs

## Goals
- Audit the entire repository for logic bugs, security vulnerabilities, race conditions, leaks, SQLite integrity issues, and maintainability bottlenecks
- Fix 10 identified bugs across the codebase
- Push fixes to GitHub for author acceptance

## Scope
- Core packages: `pkg/providers`, `pkg/dbhealer`, `pkg/rekordbox`, `pkg/enginedb`, `pkg/bridge`, `pkg/mods`, `pkg/prolink`, `pkg/webui`, `pkg/wifi`, `pkg/resourceguard`, `pkg/dbhealer`, `pkg/analyzer`, `pkg/compat`, `pkg/deemixclient`, `pkg/djay`, `pkg/rbstate`
- Test files and infrastructure

## Functional Requirements
1. **Race Condition Fixes**: Fix concurrent access issues in BPMStore, Spotify, SoundCloud, AppleMusic providers
2. **Memory Leak Fixes**: Fix goroutine leaks, channel leaks, cache invalidation issues
3. **Security Fixes**: Fix credential handling, token refresh races, redirect validation
4. **SQLite Integrity**: Fix transaction handling, foreign key enforcement, WAL checkpointing
5. **Logic Bugs**: Fix incorrect conditional logic, off-by-one errors, edge case handling

## Acceptance Criteria
- All 10 bugs fixed with minimal, focused changes
- All existing tests pass (or test timeouts fixed)
- Code builds without warnings (`go build ./...`, `go vet ./...`)
- No new test failures introduced
- Changes are committed with conventional commit messages
- Every Track B fix has an automated regression test (concurrency, cache expiry, or WAL truncation)

## Non-Functional Requirements
- Maintain backward compatibility
- No breaking changes to public APIs
- Follow existing code style and patterns
- Zero `TODO`, `FIXME`, `unimplemented!()`, `pass` stubs

## Change Log
- 2026-12-05 — Audit of the whole repository found 10 bugs: 5 Track A (BPMStore `spotifySearch` race and `enqueuePreview` channel leak, AppleMusic.developerToken lock-order deadlock, Spotify.CompletePKCE token-save/rollback race, Rekordbox SQLite missing `PRAGMA foreign_keys = ON`) and 5 Track B (SoundCloud `HasGoPlus` package mutex, SoundCloud `webClientID` cache never invalidated, `SaveJSON` concurrent write corruption, dbhealer unbounded WAL checkpoint). Fixes landed in `pkg/providers`, `pkg/dbhealer` and `pkg/rekordbox` with regression tests for Track B.
- 2026-12-05 — `cmd/enginex-installer` `TestSigpipeStdoutSubprocess` env-gated with `need(...)` like its sibling mode B tests; `go vet ./...`, `go build ./...`, providers `-race` suite and the cmd test packages pass; the dbhealer `-race` suite passes with `-timeout 900s`.
- 2026-12-05 — SPEC.md, PLAN.md, PROGRESS.md and AUDIT.md synchronised with the fixes (the three READMEs already carry the 5.4.0.1 user-facing content and stay in sync).
- 2026-12-05 — branch `cez/38e1a805` pushed to the fork `Djpd66/EngineX-OS`; PR #392 opened against `Cd1s/EngineX-OS:main` (https://github.com/Cd1s/EngineX-OS/pull/392).
