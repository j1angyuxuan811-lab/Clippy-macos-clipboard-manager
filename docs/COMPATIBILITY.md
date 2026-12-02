# Compatibility / 实机兼容性记录

Updated / 更新日期：2026-12-02（Asia/Shanghai）

## Reported results / 已收到的结果

Two external testers reported successful testing of the Intel and Apple Silicon DMGs. The developer also uses Clippy on an M4 Mac. These are small-sample compatibility reports, not a controlled usability study or a guarantee for every Mac.

已收到两位外部测试者对 Intel 与 Apple Silicon 两种 DMG 的成功反馈，另有开发者本机使用与开发验证。以下只记录匿名技术环境，不包含序列号、设备所有者姓名、保修状态或个人剪贴板内容。

| 环境 / Environment | 内存 / RAM | 系统 / macOS | 包架构 / Package | 证据 / Evidence |
| --- | --- | --- | --- | --- |
| MacBook Pro 13-inch, 2019, two Thunderbolt 3 ports; Intel Core i7 1.7 GHz quad-core | 16 GB | Sequoia 15.8.3 | x86_64 | 外部测试者报告测试成功 / External tester reported success |
| MacBook Air 15-inch, M2, 2023 | 8 GB | 27.0.1 | arm64 | 外部测试者报告测试成功 / External tester reported success |
| MacBook Air 13-inch, M4, 2025 | 16 GB | 27.0.1 | arm64 | 开发者本机使用及已有工程验证 / Developer use and engineering validation |

## Scope / 如何解读

- The external feedback was “testing succeeded.” Exact task steps, target applications, assistance needed, duration, installer hashes and individual feature results were not separately collected.
- 外部反馈目前为“测试成功”，尚未逐项收集任务步骤、目标应用、是否需要协助、测试时长、安装包哈希及单项功能结果。不要据此宣称 OCR、睡眠唤醒、多屏、自动启动、升级或所有粘贴目标均已通过实机测试。
- The two external reports and developer environment are distinct evidence sources. Do not present this as three independent external testers, a representative success rate, proven retention, satisfaction or productivity improvement.
- Intel/macOS 15 uses NSVisualEffectView fallback. Native Liquid Glass requires macOS 26+.
- The compiled deployment target is macOS 13. This is not evidence that macOS 13/14 or other unlisted systems were tested.
- Both packages remain beta, ad-hoc signed and unnotarized. Intel hardware testing is no longer wholly pending, but broader coverage is still pending.

## Obtain the correct package / 选择安装包

- Apple Silicon (M series): `Clippy-1.3.1-arm64-beta.dmg`; public beta.1 is available in GitHub Releases.
- Intel: `Clippy-1.3.1-x86_64-beta.dmg`; this separately distributed test package has received real-device success feedback. It is not yet attached to the public Releases page as of this update. Request it from the maintainer or follow [Intel build instructions](INTEL-BETA.md).
- Do not use the arm64 DMG on Intel. Follow [installation instructions](INSTALL.md).

Further feedback should use synthetic content and anonymous technical environments. Never attach serial numbers, device owner names or private clipboard history.
