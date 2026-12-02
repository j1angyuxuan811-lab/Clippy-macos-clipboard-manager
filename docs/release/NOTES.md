# Clippy 1.3.1 Beta — Apple Silicon & Intel

支持 Apple Silicon 与 Intel Mac。请按芯片选择对应 DMG：

| Mac | Installer / 安装包 |
| --- | --- |
| Apple Silicon / M 系列 | `Clippy-1.3.1-arm64-beta.dmg` |
| Intel / Core i5、i7 等 | `Clippy-1.3.1-x86_64-beta.dmg` |

Open the DMG and drag Clippy into Applications. No developer tools are needed.
打开 DMG，把 Clippy 拖入 Applications，无需 Go、Swift、Xcode 或 Homebrew。

Both packages are ad-hoc signed and **not Apple notarized**. If blocked, confirm the source and follow installation guidance to allow this app individually. Do not disable Gatekeeper globally. Accessibility permission enables direct paste and input-aware positioning.
两个包均为 ad-hoc 签名，**尚未通过 Apple 公证**。如被拦截，确认来源后在“隐私与安全”中单独允许；不要全局关闭 Gatekeeper。直接粘贴和输入位置定位需要辅助功能权限。

## Reported environments / 已收到成功反馈的环境

- Intel MacBook Pro 13-inch (2019), macOS 15.8.3 — external tester report.
- M2 MacBook Air 15-inch (2023), macOS 27.0.1 — external tester report.
- M4 MacBook Air 13-inch (2025), macOS 27.0.1 — developer environment.

前两台为外部测试者反馈，M4 为开发者使用环境；这不代表所有机型或所有单项功能均已验证。macOS 26+ 使用原生 Liquid Glass，较早系统使用回退材质。

[安装说明 / Installation](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/blob/main/docs/INSTALL.md) · [兼容性记录 / Compatibility](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/blob/main/docs/COMPATIBILITY.md)

The original arm64 package is unchanged. The tested Intel package was added on 2026-12-02. Verify arm64 with `SHA256SUMS.txt` and Intel with `SHA256SUMS-x86_64.txt`. Clipboard history stays local and is not an encrypted vault. No automatic updater is included.
原 arm64 包保持不变，Intel 已测试原包于 2026-12-02 补充上传。两个校验文件分别对应两个安装包。历史保存在本机，并非加密保险库；暂无自动更新器。
