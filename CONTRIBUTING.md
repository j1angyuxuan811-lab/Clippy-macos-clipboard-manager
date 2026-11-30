# Contributing

Use synthetic clipboard records in tests, screenshots and bug reports. Never commit databases, tokens, logs, signing keys or private clipboard contents.
测试、截图和反馈请使用合成记录，禁止提交数据库、令牌、日志、签名私钥或私人剪贴板内容。

## Build

Requirements: Apple Silicon Mac, full Xcode with macOS 26+ SDK (Icon Composer / actool), Swift Package Manager, and Go matching `go-backend/go.mod` (currently 1.26.2). Node.js and Python 3 are needed for regression tests. An active Xcode developer directory may be selected with DEVELOPER_DIR.

```sh
./build.sh
# Optional: replaces /Applications/Clippy.app and launches it
./install.sh
# Creates an explicitly unnotarized arm64 beta DMG
./scripts/package-beta.sh
```

## Tests

```sh
(cd go-backend && go test ./...)
node --test ui-prototype/Tests/*.cjs
for test in swift-frontend/Tests/*.sh; do sh "$test" || exit; done
python3 tests/integration_smoke.py
python3 tests/panel-placement-test.py
```

Native UI rendering (visible test windows; synthetic data only):

```sh
swiftc swift-frontend/Sources/NativeGlass.swift tests/NativeUIQuality.swift -o /tmp/clippy-ui-qa
/tmp/clippy-ui-qa "$PWD"
```

Keep changes focused. Include reproducible steps and relevant tests with bug fixes.
