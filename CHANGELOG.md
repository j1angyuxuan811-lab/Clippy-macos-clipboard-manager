# 1.3.1 — 2026-11-30

- Compact preview/snippet dialogs with explicit typography and internal preview scrolling.
- Preserve history scroll position during background refresh; only keyboard navigation reveals the selected item.
- Update settings diagnostics without rebuilding forms or discarding unsaved edits.
- Remove the empty SwiftUI Settings window; app reopen shows the clipboard panel and native Settings opens the existing settings UI.

# 1.3.0 — 2026-11-30

- Native pasteboard capture with source metadata, durable write acknowledgement, transient retry, status and bounded backend recovery.
- Preserve original whitespace, HTML/RTF and file references; background local OCR with image fallback.
- Source/type/pinned/snippet filters, highlighted matching excerpts and full-content preview.
- Recoverable deletion with Option+Backspace and Command+Z; permanent privacy clearing blocks delayed capture replay.
- Named/grouped snippets, application picker and one-click current-app exclusion.
- Login launch registration and full retained-history search; keyboard editing and IME protections.
- Compatible database migration, reference-safe image cleanup and synthetic end-to-end regression tests.

# CHANGELOG

## 2026-04-27 14:00

**修改文件：**
- `README.md` — 新增

**摘要：** 添加项目说明文档，包含功能列表、项目结构、快速开始和技术栈说明。

**目的：** 方便其他人了解项目概况和快速上手。

---

