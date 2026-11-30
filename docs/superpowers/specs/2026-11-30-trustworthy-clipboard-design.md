# Reliable clipboard workflow

User approved the researched recommendations on 2026-11-30. Implement in the existing personal checkout and preserve earlier uncommitted fixes. No remote writes or private-data uploads.

Native AppKit monitors NSPasteboard changes and captures immutable snapshots with source application and original text/HTML/RTF/file references. Ignore confidential/transient pasteboard types. Submit sequentially to authenticated loopback API; only acknowledge successful persistence, retry transient failures, and expose state to the UI. OCR uses local Vision in a background worker. Backend checks current pause and ignore configuration for every capture. Restart crashed backend with bounded backoff and reload token.

Database migrations preserve existing rows. Ordinary deletion soft-deletes and supports restore, while explicit privacy cleanup permanently deletes matching items (including trash). Search/filter excludes trash; expired trash is purged. Retained images remain available for undo. Store named/grouped snippets as protected records. Sources and formats travel with clipboard items.

UI keeps lightweight panel with visible recording status, source/type/favorite/snippet filters, safe highlighted excerpts, spacebar preview, Option+Backspace delete and Cmd+Z undo outside editable controls. Text input owns normal editing shortcuts. Privacy uses an application picker with manual Bundle ID fallback and one-click ignore-current-app. Preserve existing keyboard/paste behavior and original formatting.

Validation: failure-first tests for persistence retry and whitespace; API/database migration, filters, undo/permanent clearing and capture privacy tests; UI keyboard/search concurrency tests; Swift build/contracts and native pure logic tests; signed local app install and synthetic end-to-end captures without exposing existing history; backend restart and login registration checks. Actual reboot is not performed.
