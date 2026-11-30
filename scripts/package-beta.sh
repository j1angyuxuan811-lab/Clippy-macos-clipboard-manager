#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP="${1:-$ROOT/.clippy-build/Clippy.app}"
OUT="$ROOT/dist"
VERSION=$(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' "$APP/Contents/Info.plist")
TAG="${CLIPPY_RELEASE_TAG:?Set CLIPPY_RELEASE_TAG to the verified source tag}"
if [ -n "$(git -C "$ROOT" status --porcelain)" ]; then
  echo "Commit all source changes before packaging a release." >&2; exit 1
fi
ARCH=$(lipo -archs "$APP/Contents/MacOS/Clippy")
if [ "$ARCH" != arm64 ]; then echo "This beta packaging script expects an arm64 app." >&2; exit 1; fi
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/image" "$OUT"
ditto "$APP" "$WORK/image/Clippy.app"
LICENSES="$WORK/image/Clippy.app/Contents/Resources/Licenses"
mkdir -p "$LICENSES"
cp "$ROOT/assets/licenses/Lucide-LICENSE.txt" "$LICENSES/Lucide-ISC.txt"
cp "$ROOT/LICENSE" "$LICENSES/Clippy-MIT.txt"
cp "$ROOT/THIRD_PARTY_NOTICES.md" "$LICENSES/"
cp "$ROOT/swift-frontend/.build/checkouts/HotKey/LICENSE" "$LICENSES/HotKey-MIT.txt"
MODCACHE=$(cd "$ROOT/go-backend" && go env GOMODCACHE)
cp "$MODCACHE/github.com/gorilla/mux@v1.8.1/LICENSE" "$LICENSES/gorilla-mux-BSD.txt"
cp "$MODCACHE/github.com/mattn/go-sqlite3@v1.14.42/LICENSE" "$LICENSES/go-sqlite3-MIT.txt"
chmod u+w "$LICENSES"/*
# Developer-local certificates are not distribution credentials. This beta is ad-hoc signed.
xattr -cr "$WORK/image/Clippy.app"
codesign --force --sign - "$WORK/image/Clippy.app/Contents/Resources/go-backend/clippy-server"
codesign --force --sign - "$WORK/image/Clippy.app"
codesign --verify --deep --strict "$WORK/image/Clippy.app"
ln -s /Applications "$WORK/image/Applications"
cp "$ROOT/docs/release/BETA-INSTALL.txt" "$WORK/image/READ-ME-FIRST.txt"
DMG="$OUT/Clippy-$VERSION-arm64-beta.dmg"
hdiutil create -volname "Clippy $VERSION Beta" -srcfolder "$WORK/image" -ov -format UDZO "$DMG"
hdiutil verify "$DMG"
python3 "$ROOT/scripts/release_manifest.py" "$ROOT" "$APP" "$DMG" "$TAG" "$OUT/verification.json" "$OUT/release-manifest.json"
(cd "$OUT" && shasum -a 256 "$(basename "$DMG")" release-manifest.json verification.json > SHA256SUMS.txt)
echo "Prepared UNNOTARIZED beta: $DMG"
