# Clippy Liquid Glass UI

Approved scope: user requested diagnosis followed by implementation, preserving app icon, business data and shortcuts.

## Diagnosis
Missing image files return 404. render → loadClipImages → render retries these without a terminal state, continually replacing row DOM and losing button presses. Unchanged two-second polls also rebuild rows. Scrollbars are explicitly hidden. The window uses popover material forced to Aqua under multiple CSS backdrop filters.

## Design and implementation
- Native NSGlassEffectView regular material containing transparent WKWebView on macOS 26+, NSVisualEffectView behind-window fallback on macOS 13–25. Follow system appearance and accessibility settings.
- Compact search/filter capsules; flat list with local neutral raised selection; floating action toolbar without layout shift; quiet footer and visible scrollbar. No fixed blue/purple decorative gradients.
- Image requests cached and deduplicated, failure states terminal until explicit retry. Patch only the image slot. Unchanged polling preserves row nodes, selection and scroll.
- Uploaded clipboard SVG becomes monochrome template menu-bar icon. Existing AppIcon.icon remains unchanged.

## Files and checks
ClippyApp.swift, NativeGlass.swift, index.html, liquid-glass.css, assets/MenuBarIcon.*, build.sh, UI regression tests, native rendering QA harness.
Run JS regression tests, Swift build and existing focus/shortcut contracts. Run native WebKit/AppKit visual QA on light, dark and complex backdrops using synthetic records only; inspect real image, missing image, each toolbar action, DOM stability, scroll and selection. Install and validate signature and backend health.

## Verification results
- 33 Node regression tests passed, including terminal image errors, request deduplication, stable polling, native copy routing and Space-preview completion with string IDs.
- All existing Swift shell contracts passed; release build, code signature and installed backend health passed.
- Isolated backend smoke passed migration, capture/auth/privacy, formats, filters, snippets, undo, images and permanent cleanup.
- NativeUIQuality.swift ran production NativeGlass.swift and production HTML/CSS in an actual AppKit NSPanel/WKWebView, with synthetic data and an intercepted API. It checked five actions, native copy message, decoded image, missing-image state, stable DOM across polls and absence of JS errors. Native screenshots: tests/ui-artifacts/{light,dark,complex}.png. This is a rendering/interaction harness, not a screenshot of private clipboard contents; it does not test the real system clipboard write itself.
- Focused independent review found a preview ID type mismatch; fixed and covered by a failing-then-passing regression test.
- Four currently missing historical image files could not be found in old local app-data or backup directories. UI reports the missing originals; no personal content was exported.
