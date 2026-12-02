# Intel beta

The public beta.1 Release now offers both arm64 and x86_64 DMGs. Intel Macs must use [Clippy-1.3.1-x86_64-beta.dmg](https://github.com/j1angyuxuan811-lab/Clippy-macos-clipboard-manager/releases/download/v1.3.1-beta.1/Clippy-1.3.1-x86_64-beta.dmg). The arm64 package cannot run on Intel.

An experimental x86_64 build can now be produced from a clean committed checkout:

```sh
CLIPPY_ARCH=x86_64 ./scripts/verify-release.sh v1.3.1-intel-beta.2
```

This builds **both** Swift frontend and CGO/SQLite Go backend for x86_64, targets macOS 13, checks that the two executables match, and writes `dist/Clippy-1.3.1-x86_64-beta.dmg` with a source/verification manifest and checksums. Intel binaries can be smoke-tested under translation on the developer's Apple Silicon machine; this does not verify Intel hardware or macOS 15 compatibility.

On macOS 15 the app uses its NSVisualEffectView fallback, not macOS 26 Liquid Glass. On 2026-12-02 an external tester reported successful testing on an Intel MacBook Pro (2019) / macOS 15.8.3. Individual OCR, Accessibility, login launch and sleep/wake test results were not separately collected. See [the compatibility record](COMPATIBILITY.md).

Recipients should use the x86_64 DMG, check its matching SHA256SUMS.txt, drag Clippy into Applications and follow docs/INSTALL.md. The beta is ad-hoc signed and not notarized. Do not disable Gatekeeper globally. Verify with synthetic text in TextEdit, without sharing personal clipboard history.

Report hardware, macOS version, app version, exact error message and which synthetic test failed. Describe this as a beta with one reported successful Intel environment, not a guarantee for all Intel Macs.
