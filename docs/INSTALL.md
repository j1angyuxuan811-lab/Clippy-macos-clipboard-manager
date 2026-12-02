# Install / 安装

Choose arm64 for Apple Silicon and x86_64 for Intel, then drag Clippy into Applications. Public beta.1 Releases currently contain arm64 only; the real-device-tested Intel beta is distributed separately. See [compatibility](COMPATIBILITY.md) and [Intel instructions](INTEL-BETA.md).
M 系列选择 arm64，Intel 选择 x86_64，然后将 Clippy 拖入 Applications。公开 beta.1 Release 目前只有 arm64；已收到实机成功反馈的 Intel 测试包仍单独分发，详见[兼容性记录](COMPATIBILITY.md)和[Intel 说明](INTEL-BETA.md)。

This beta is ad-hoc signed, **not Developer ID signed or Apple notarized**. If blocked, verify the source, attempt to open once, then use System Settings → Privacy & Security → Open Anyway. Do not disable Gatekeeper globally. Organizational policies may prevent opening unnotarized software.

此版本为 ad-hoc 签名，**没有 Developer ID 签名或 Apple 公证**。若被拦截，请确认来源可信，尝试启动一次，再到“系统设置 → 隐私与安全”选择“仍要打开”。不需要全局关闭安全防护；受组织管理的 Mac 可能禁止运行未公证软件。

Apple guidance / Apple 官方说明：https://support.apple.com/en-us/102445

Enable Accessibility for direct paste and input-aware positioning. This permission must be granted on each user's Mac; it cannot be included in the installer.
直接粘贴和输入框定位需要辅助功能权限，每位用户需在自己的 Mac 上单独授权，安装包不能预先授予。

Update by quitting Clippy and replacing the app. No automatic updater is included.
更新时退出 Clippy 后替换应用，当前不含自动更新器。
