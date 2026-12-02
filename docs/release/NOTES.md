## Compatibility update / 兼容性更新 · 2026-12-02

Two external testers reported success with the separate Intel/x86_64 and Apple Silicon/arm64 DMGs. The reported environments are Intel MacBook Pro (2019) / macOS 15.8.3 and M2 MacBook Air (2023) / macOS 27.0.1, alongside the developer's M4 MacBook Air / macOS 27.0.1. Individual feature outcomes were not separately collected. [Evidence and package availability](../COMPATIBILITY.md).

两位外部测试者已报告两个架构安装包测试成功。具体机型及证据边界见兼容性记录；这不是长期使用或所有功能均通过的结论。下方为原公开 arm64 beta.1 的历史发布说明，Intel 包仍单独分发。

---

# Clippy 1.3.1 Beta / 测试版

Apple Silicon only. Ad-hoc signed; NOT Developer ID signed or Apple notarized.
仅适用于 Apple Silicon。ad-hoc 签名，未完成 Developer ID 签名或 Apple 公证。

Download the DMG, open it and drag Clippy into Applications. Developer tools are not required.
下载 DMG 后将 Clippy 拖入 Applications，无需安装开发工具。

First launch may be blocked. If the source is trusted, use Privacy & Security → Open Anyway. Direct paste and caret placement require Accessibility permission.
首次运行可能被拦截；确认来源可信后，在“隐私与安全”选择“仍要打开”。直接粘贴和输入框定位需要辅助功能权限。

- Native Liquid Glass material, light/dark appearance and floating actions.
- Stable keyboard invocation and closer input-field placement.
- History search, snippets, image previews and local OCR.
- Lucide clipboard-list menu-bar icon with ISC notice.
- Bilingual documentation and synthetic-data demonstration.

Native Liquid Glass requires macOS 26+. Local interactive validation was on macOS 27.0.1; older-system compatibility remains unverified. No Intel installer or automatic updater is provided.
原生 Liquid Glass 需要 macOS 26+，本机交互验证系统为 macOS 27.0.1，旧系统兼容性尚待验证。暂不提供 Intel 安装包或自动更新。

Use SHA256SUMS.txt to verify the installer. Clipboard history is local and is not an encrypted vault.
可用 SHA256SUMS.txt 校验安装包；剪贴板历史保存在本机，并非加密保险库。
