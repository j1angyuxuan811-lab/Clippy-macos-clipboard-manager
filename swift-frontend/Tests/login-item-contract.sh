#!/usr/bin/env sh
set -eu
src="${1:-swift-frontend/Sources/ClippyApp.swift}"
grep -q 'import ServiceManagement' "$src"
grep -q 'SMAppService.mainApp.register()' "$src"
grep -q 'SMAppService.mainApp.unregister()' "$src"
grep -q 'SMAppService.openSystemSettingsLoginItems()' "$src"
grep -q 'loginItemMigrationCompleted' "$src"
grep -q '登录时启动' "$src"
grep -q 'configureLoginItem()' "$src"
grep -q 'status == .notRegistered || status == .notFound' "$src"
