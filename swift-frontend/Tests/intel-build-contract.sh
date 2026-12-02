#!/usr/bin/env sh
set -eu
grep -q 'CLIPPY_ARCH' build.sh
grep -q 'x86_64' build.sh
grep -q 'CGO_CFLAGS' build.sh
grep -q 'BACKEND_ARCH' scripts/package-beta.sh
grep -q -- '--show-bin-path' build.sh
