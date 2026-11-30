#!/usr/bin/env sh
set -eu
src="${1:-swift-frontend/Sources/ClippyApp.swift}"
if grep -q 'Settings { EmptyView() }' "$src"; then
 echo 'Clippy must not register an empty SwiftUI Settings window' >&2
 exit 1
fi
grep -q 'NSApplication.shared' "$src"
grep -q 'applicationShouldHandleReopen' "$src"
