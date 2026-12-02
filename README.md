<p align="center"><img src="assets/AppIcon.icon/Assets/Artwork.png" width="112" alt="Clippy icon"></p>

# Clippy

English · [简体中文](README.zh-CN.md)

Your clipboard history, right beside your input.

Clippy is an open-source clipboard manager for macOS. Press **⌘⇧V** to find previous text, images and links near your current input, then continue your work.

**[↓ Download Apple Silicon](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-arm64-beta.dmg) · [↓ Download Intel](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-x86_64-beta.dmg)** · [Installation](docs/INSTALL.md) · [Report a problem](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/issues)

For Apple Silicon and Intel Macs · Beta · Not notarized by Apple

![Clippy demo using synthetic clipboard records](screenshots/release-demo.gif)

Synthetic records and a simulated input target, rendered with the production UI.

## Features

- **Close at hand:** opens near the active input when Accessibility information is available.
- **Keyboard-first:** arrows to select, Enter to paste, Space to preview, Esc to close.
- **Find past copies:** search retained history and filter by type or source app.
- **Keep useful content:** pin records or save named snippets with optional groups.
- **Beyond plain text:** images, links, rich text and file references; local image OCR.
- **Local history:** on-device storage, ignored applications, recording pause and recent-history cleanup.
- **Fits your Mac:** a translucent glass interface with light and dark appearances.

## Install

Choose the installer matching your Mac:

| Mac processor | Installer |
| --- | --- |
| Apple Silicon: M1, M2, M3, M4 and other M-series chips | [Clippy-1.3.1-arm64-beta.dmg](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-arm64-beta.dmg) |
| Intel: Core i5, Core i7 and other Intel processors | [Clippy-1.3.1-x86_64-beta.dmg](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-x86_64-beta.dmg) |

Not sure? Open ** → About This Mac** and check “Chip” or “Processor”.

1. Download the matching DMG, open it and drag **Clippy** into **Applications**.
2. Launch Clippy. No Go, Swift, Xcode or Homebrew is required.
3. If macOS blocks the first launch, follow [installation instructions](docs/INSTALL.md) to allow this app individually. Do not disable Gatekeeper globally.
4. Enable Accessibility for direct paste and input-aware positioning.

### Environments with reported success

| Mac | Processor | macOS |
| --- | --- | --- |
| MacBook Pro 13-inch, 2019 | Intel Core i7 | 15.8.3 |
| MacBook Air 15-inch, 2023 | Apple M2 | 27.0.1 |
| MacBook Air 13-inch, 2025 | Apple M4 | 27.0.1 |

The first two are external tester reports; the M4 is the developer's environment. These reports do not establish support for every Mac or verify every feature. See [compatibility evidence](docs/COMPATIBILITY.md).

Native Liquid Glass requires macOS 26+; earlier systems use translucent fallback material. The beta is ad-hoc signed, without Developer ID signing or Apple notarization. The app interface is primarily Chinese.

## Get started

Copy text or an image, press **⌘⇧V** in a text field, choose a record and press **Enter**.

For direct paste and input-aware positioning, enable Clippy in **System Settings → Privacy & Security → Accessibility**. Without permission, history and copying remain available, while direct paste and positioning are limited. Some apps do not expose accurate input geometry.

| Action | Shortcut |
| --- | --- |
| Toggle panel | ⌘⇧V |
| Select / paste | ↑ ↓ / Enter |
| Plain-text paste | ⇧Enter |
| Preview | Space |
| Paste first nine records | ⌘1–⌘9 |
| Delete / undo | ⌥⌫ / ⌘Z |
| Close | Esc |

Record deletion, preview and undo shortcuts apply outside text-editing fields.

## Privacy

History and image files are stored in `~/Library/Application Support/Clippy/`. OCR runs locally. There is no cloud sync. The app communicates with its bundled backend on the local loopback interface.

Local storage is **not an encrypted vault**. Configure ignored apps and avoid retaining passwords or other sensitive content. Do not attach private clipboard contents when reporting issues. A missing original image file cannot be reconstructed from its history entry.

## Version history

| Date | Version / release update | Changes |
| --- | --- | --- |
| 2026-12-02 | 1.3.1 Beta · Intel installer added | Added the x86_64 DMG and its checksum file to the existing Release, with separate Apple Silicon / Intel download links and reported test environments. App version remains 1.3.1; the original arm64 package is unchanged. |
| 2026-11-30 | 1.3.1 | Refined preview/snippet dialogs; fixed scroll jumps, settings form rebuilds and the empty Settings window. |
| 2026-11-30 | 1.3.0 | Added native capture, recording status, backend recovery, undo deletion, source/type filters, snippets and local OCR timeout protection. |

See [CHANGELOG](CHANGELOG.md) for details and [Releases](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases) for installers.

## Updates and development

There is no in-app automatic updater. Download a newer release, quit Clippy and replace the app in Applications.

Built with Swift / AppKit, WKWebView, Go and SQLite. See [CONTRIBUTING.md](CONTRIBUTING.md) for build and test instructions.

## Origins and license

This release continues the [original Clippy project](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager), with updated UI, capture, keyboard handling and distribution materials. Existing Git history is preserved.

[MIT License](LICENSE). Third-party components retain their respective licenses; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
