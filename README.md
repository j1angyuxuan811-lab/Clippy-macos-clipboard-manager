<p align="center"><img src="assets/AppIcon.icon/Assets/Artwork.png" width="112" alt="Clippy icon"></p>

# Clippy

English · [简体中文](README.zh-CN.md)

Your clipboard history, right beside your input.

Clippy is an open-source clipboard manager for macOS. Press **⌘⇧V** to find previous text, images and links near your current input, then continue your work.

[Download](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases) · [Installation](docs/INSTALL.md) · [Report a problem](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/issues)

**[↓ Download for Apple Silicon](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-arm64-beta.dmg)**

Apple Silicon · Unnotarized beta · No developer tools required

![Clippy demo using synthetic clipboard records](screenshots/release-demo.gif)

Synthetic records and a simulated input target, rendered with the production UI.

## Features

- **Close at hand:** opens near the active input when Accessibility information is available.
- **Keyboard-first:** arrows to select, Enter to paste, Space to preview, Esc to close.
- **Find past copies:** search retained history and filter by type or source app.
- **Keep useful content:** pin records or save named snippets with optional groups.
- **Beyond plain text:** images, links, rich text and file references; local image OCR.
- **Local history:** on-device storage, ignored applications, recording pause and recent-history cleanup.
- **System material:** native Liquid Glass on macOS 26+, with a fallback material on earlier systems.

## Install

1. Download `Clippy-1.3.1-arm64-beta.dmg` from [Releases](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases).
2. Open it and drag **Clippy** into **Applications**.
3. Launch Clippy. No Go, Swift, Xcode or Homebrew installation is required.

**Beta signing status:** ad-hoc signed, without Developer ID signing or Apple notarization. macOS may block the first launch. If you trust the download, follow [the installation instructions](docs/INSTALL.md); do not disable Gatekeeper globally.

**Compatibility:** Apple Silicon only. Tested locally on macOS 27.0.1. The declared deployment target is macOS 13, but earlier-system compatibility has not been verified. Intel builds are not provided. The beta app interface is primarily Chinese; both README languages describe the same app.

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

## Updates and development

There is no in-app automatic updater. Download a newer release, quit Clippy and replace the app in Applications.

Built with Swift / AppKit, WKWebView, Go and SQLite. See [CONTRIBUTING.md](CONTRIBUTING.md) for build and test instructions.

## Origins and license

This release continues the [original Clippy project](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager), with updated UI, capture, keyboard handling and distribution materials. Existing Git history is preserved.

[MIT License](LICENSE). Third-party components retain their respective licenses; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
