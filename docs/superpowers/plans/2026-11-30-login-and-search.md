# Login and history search implementation plan

Goal: prevent missed recording after login and allow searching all retained history without accidental deletion.
Architecture: SMAppService.mainApp owns login registration. A one-time migration enables login launch; subsequent launches respect user/system changes. Native menu reflects OS status and offers an off switch. Search sends q to the existing authenticated API, removes the database search cap, treats wildcard characters literally, and ignores outdated responses.

- [x] Add failing search regression tests: more than 200 history items, more than 50 matches, literal wildcard input, request query encoding and response ordering.
- [x] Implement database and frontend search changes; run Node and Go tests.
- [x] Add native Login Items registration, first-run migration, menu controls and error reporting; run contract checks and Swift release build.
- [x] Package and install locally with the existing scripts; verify health, installed files and registration log. Real reboot remains a user acceptance check.

Keep retention, ignored applications, and existing user data unchanged. Work in the existing checkout to preserve the prior uncommitted bug fix. No remote writes.

Verification: Node regression tests 11/11; all Swift shell contracts; go test ./...; Swift release build and signed app packaging; installed health status ok, paused false; login status 1 (enabled=true). Installed signed frontend SHA256 matches built bundle. Native UI automation timed out, so interactive menu/search verification and an actual reboot are not claimed.
