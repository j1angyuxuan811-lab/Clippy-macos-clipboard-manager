<p align="center"><img src="assets/AppIcon.icon/Assets/Artwork.png" width="112" alt="Clippy 图标"></p>

# Clippy

[English](README.md) · 简体中文

在输入框旁，找回你刚才复制的内容。

Clippy 是开源的 macOS 剪贴板管理工具。按下 **⌘⇧V**，在输入框附近找回之前复制的文字、图片或链接，再继续手头的工作。

**[↓ 下载 M 系列测试版](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-arm64-beta.dmg)** · [安装说明](docs/INSTALL.md) · [反馈问题](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/issues)

适用于 M 系列 Mac（Apple Silicon）｜尚未通过 Apple 公证

![使用合成记录录制的 Clippy 演示](screenshots/release-demo.gif)

使用正式 UI 渲染，演示数据及粘贴目标均为模拟，不包含私人剪贴板内容。

## 功能

- **随手唤出**：能读取辅助功能信息时，面板靠近当前输入位置出现。
- **键盘优先**：方向键选择、Enter 粘贴、空格预览、Esc 关闭。
- **快速找回**：搜索保留的历史记录，按类型或来源应用筛选。
- **保留常用内容**：固定记录，或保存为有名称和分组的常用片段。
- **不只文字**：支持图片、链接、富文本与文件引用，以及本机图片 OCR。
- **本地历史**：支持忽略应用、暂停记录和清理最近历史。
- **融入 macOS**：通透的玻璃界面，支持浅色与深色外观。

## 安装

1. 从 [Releases](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases) 下载 `Clippy-1.3.1-arm64-beta.dmg`。
2. 打开安装包，把 **Clippy** 拖入 **Applications**。
3. 从“应用程序”启动，无需安装 Go、Swift、Xcode 或 Homebrew。

**测试版签名状态**：使用 ad-hoc 签名，尚未完成 Developer ID 签名或 Apple 公证。首次打开可能被系统拦截；确认来源可信后，按照[安装说明](docs/INSTALL.md)单独放行，不需要全局关闭 Gatekeeper。

**兼容性**：分别提供 Apple Silicon 的 arm64 和 Intel 的 x86_64 测试包。两位外部测试者已反馈 Intel MacBook Pro／macOS 15.8.3、M2 MacBook Air／macOS 27.0.1 测试成功；开发者本机为 M4 MacBook Air／macOS 27.0.1。详见[实机兼容性与证据边界](docs/COMPATIBILITY.md)。上方公开 beta.1 下载仍为 arm64 包；已实机反馈成功的 Intel DMG 目前单独分发，见[Intel 安装与构建说明](docs/INTEL-BETA.md)。原生 Liquid Glass 需要 macOS 26+，macOS 15 使用回退材质。其他环境和单项功能仍需验证。测试版应用界面以中文为主。

## 开始使用

复制文字或图片，在输入框按下 **⌘⇧V**，选择记录后按 **Enter**。

直接粘贴和输入框定位需要在 **系统设置 → 隐私与安全 → 辅助功能** 中允许 Clippy。未授权仍可记录历史和复制，但直接粘贴及定位能力受限。部分应用可能不提供准确的输入框信息。

| 操作 | 快捷键 |
| --- | --- |
| 打开 / 关闭面板 | ⌘⇧V |
| 选择 / 粘贴 | ↑ ↓ / Enter |
| 纯文本粘贴 | ⇧Enter |
| 预览 | 空格 |
| 粘贴前九项 | ⌘1–⌘9 |
| 删除 / 撤销删除 | ⌥⌫ / ⌘Z |
| 关闭 | Esc |

记录删除、预览、撤销等快捷键在非文字编辑状态下使用。

## 隐私

历史和图片保存在 `~/Library/Application Support/Clippy/`，OCR 在本机完成，当前没有云同步。应用通过本机回环接口与内置后端通信。

本地存储**不是加密保险库**。请配置忽略应用，避免长期保存密码等敏感内容。反馈问题时请勿附带私人剪贴板记录。原图片文件缺失后，无法仅从历史记录重建。

## 更新与开发

当前没有应用内自动更新。请下载新版，退出 Clippy 后替换“应用程序”中的旧版本。

项目使用 Swift / AppKit、WKWebView、Go 和 SQLite。构建及测试步骤见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 项目来源与许可证

此版本在[原版 Clippy](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager)基础上继续开发，更新了 UI、采集、键盘交互和分发材料，保留原有 Git 历史。

使用 [MIT License](LICENSE)。第三方组件保留各自许可证，见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
