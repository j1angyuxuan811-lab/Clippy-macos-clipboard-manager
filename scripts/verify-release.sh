#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
TAG="${1:?Usage: ./scripts/verify-release.sh vVERSION-beta.N}"
git check-ref-format "refs/tags/$TAG"
if [ -n "$(git status --porcelain)" ]; then echo 'Commit all changes before release verification.' >&2; exit 1; fi
COMMIT="$(git rev-parse HEAD)"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
  [ "$(git rev-parse "$TAG^{commit}")" = "$COMMIT" ] || { echo 'Existing tag points elsewhere; choose a new tag.' >&2; exit 1; }
fi
mkdir -p dist .clippy-build
{
  (cd go-backend && go test ./...)
  node --test ui-prototype/Tests/*.cjs
  for test in swift-frontend/Tests/*.sh; do sh "$test"; done
  python3 tests/test_release_manifest.py
  python3 tests/panel-placement-test.py
  swiftc swift-frontend/Sources/CapturePolicy.swift swift-frontend/Tests/native-capture-test.swift -o "$ROOT/.clippy-build/capture-policy-test"
  "$ROOT/.clippy-build/capture-policy-test"
  ./build.sh
  python3 tests/integration_smoke.py
} 2>&1 | tee dist/verification.log
# Verification may not silently mutate the source that was tested.
[ "$(git rev-parse HEAD)" = "$COMMIT" ] && [ -z "$(git status --porcelain)" ]
python3 - "$COMMIT" <<'PY'
import datetime,json,sys,pathlib
pathlib.Path('dist/verification.json').write_text(json.dumps({
 'commit':sys.argv[1], 'status':'passed',
 'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),
 'checks':['Go tests','Node behavioral tests','Swift shell contracts','release manifest regression','panel placement regression','native capture policy','signed release build','isolated synthetic API integration'],
 'not_verified':['external user beta','OCR runtime accuracy','older macOS compatibility','clean-machine installation']
},indent=2)+'\n')
PY
if ! git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then git tag -a "$TAG" -m "Verified beta source $COMMIT"; fi
CLIPPY_RELEASE_TAG="$TAG" ./scripts/package-beta.sh
