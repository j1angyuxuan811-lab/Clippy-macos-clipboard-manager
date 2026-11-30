# Liquid Glass implementation plan

Goal: repair interactive clipboard rows and image loading, then adopt native glass while preserving existing shortcuts and app icon.
Architecture: AppKit material container + transparent WKWebView; existing Go API and capture unchanged.

1. Add failing regression tests for missing-image loops, concurrent image deduplication and stable polling.
2. Give image requests terminal states and explicit retry; patch image slots without rebuilding rows. Skip unchanged list renders.
3. Add NativeGlass.swift with NSGlassEffectView and availability fallback; integrate into the existing panel and allow native button interactions without background dragging.
4. Add scoped liquid-glass.css for capsules, raised selection, floating toolbar, visible scrollbars and light/dark/accessibility variants.
5. Render uploaded SVG to template PNG; package and load it as the status icon.
6. Run JS tests, native contracts, Swift release build, synthetic native rendering checks across three backgrounds and toolbar actions. Inspect screenshots before installation and verify installed health/signature.
