# Clipboard quality implementation plan

Goal: implement the user-approved reliability, undo, search/preview, formatting/privacy and snippets/OCR improvements.

- [x] Native capture, original formats, queue/retry, local OCR, status, app picker and backend supervision. Owned by native worker: Swift sources/tests and main.go.
- [x] SQLite metadata migrations, filtered queries, soft delete/restore, snippets and native capture API. Owned by storage worker: internal/db and internal/api.
- [x] Status/filter/preview/undo/snippet/privacy interface and behavioral regression tests. Owned by UI worker: ui-prototype.
- [x] Fix legacy monitor success acknowledgement and whitespace handling; backup existing local data; update release documentation/version. Owned by primary agent.
- [x] Integrate, review code, run appropriate tests/builds, install signed app, verify synthetic end-to-end behavior and backend recovery. Primary agent.

Keep retention and ignored apps unchanged. Store local backups only. No commits or remote writes required.

Verification completed: 25 Node behavioral tests; Swift shell contracts; executable capture policy/completion-gate tests; go test -race ./...; signed release build; isolated synthetic API integration including legacy migration, original formats, filters, snippets, restore and permanent privacy cleanup. Browser fixture manually exercised source/type/snippet filtering, preview, delete/Cmd+Z restore and snippet naming at panel size. Installed /Applications/Clippy.app version 1.3.0; signed frontend hash matches staged build. Controlled installed backend termination verified restart, token rotation and authenticated API recovery. Login item status enabled.

OCR test: synthetic Vision recognition compiled but timed out in this environment. Native capture has a tested one-shot completion gate and 3-second image fallback; actual OCR accuracy is not claimed. AppKit observes every 200ms, so copies overwritten within that interval cannot be guaranteed. Existing local data/settings backed up under Application Support/Clippy/Backups/before-1.3.0-20261130-104557. No actual reboot or remote writes performed.
