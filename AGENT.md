# SyncMaid.go

Windows-only pure-Go (`CGO_ENABLED=0`) one-way file sync app using MyGo Native UI (`go tool mygo build -skip-installer`).

## Architecture & UI
- View builders describe UI only; do not perform unconditional I/O or start background work during render.
- Keep task/filter core pure; separate config, live run state, and last run result.
- Prefer Go standard library, small interfaces, and explicit state transitions owned by the UI main thread.

## File Safety & Compatibility Invariants
- Never overwrite target files in place: stage to temp file, verify, then atomically publish.
- Move deletes the source file only after verified publication and handle re-verification; never treat Add-only skip as Move success.
- Mirror requires a single `all` filter, complete scan, non-empty source, and explicit per-run confirmation. Recycle Bin is best-effort with no permanent-delete fallback.
- Never overwrite unreadable/corrupt config with an empty list. Preserve unknown JSON fields; never treat unverified checks (`taskconfig.Validation.Unverified`), unconfirmed/stale regexes, or unknown metadata as execution/deletion permission.
- Unconfirmed/stale/unknown-profile regex blocks only the affected Sync destination, but blocks the entire Move task.
- Zero-destination tasks are no-op and must not register Watch/Scheduled triggers or authorize deletion.

## Verification & Releases
- Run targeted tests for small changes; run `go vet ./...` and `go test -count=1 ./...` for cross-module changes.
- Use Conventional Commits (`feat:`, `fix:`, `perf:`, etc.; `type!:` / `BREAKING CHANGE:` only for manual-intervention breaking changes).
- Never bump `mygo.json` `version` or create release tags during normal development; release only when explicitly requested via `scripts/bump-version.ps1`.
