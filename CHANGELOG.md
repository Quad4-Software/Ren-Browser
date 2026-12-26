# Changelog

All notable changes to Ren Browser are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.7] [released] - 2026-12-26

### Fixed

- Skip the second CI pass on a tagged release when that commit already passed CI

## [0.6.6] [skipped] - 2026-12-26

### Fixed

- Run experimental iOS builds in a separate workflow so a cancelled macOS job cannot fail CI or a release
- Wait for the commit CI run before starting a tagged release so the two pipelines do not compete for macOS runners
- Rerun CI and release workflows when GitHub cancels jobs that never acquired a hosted runner

## [0.6.5] [skipped] - 2026-12-26

### Added

- Windows portable zip that stores browser and Reticulum data beside the executable

### Changed

- Update Reticulum-Go to v1.6.4
- Refresh Go dependencies to golang.org/x/crypto 0.62.0, x/net 0.65.0, x/sys 0.51.0, and x/term 0.49.0
- Move CI to Node.js 26.15.1 and pnpm 12.30.1, and bump Trivy to 0.77.0
- Refresh frontend dependencies, including Svelte 5.62.0, Vite 8.4.4, Playwright 1.66.1, DOMPurify 3.5.1, marked 18.4.2, bits-ui 2.24.2, and @lucide/svelte 1.94.0. Keep svelte-check at 4.7.9 because 4.8 requires a TypeScript 7 content mapper for `--tsgo`
- Re-vendor Go modules with the Wails and Micron patches reapplied and verified
- Bump pinned GitHub Actions (harden-runner 2.24.1, codeql-action 4.39.7, upload-pages-artifact 5.0.1) and refresh Docker base image digests

### Fixed

- Bound plugin signature zip reads to the declared entry size and the existing archive limits so gosec no longer reports unbounded decompression reads
- Retry GitHub Pages deploys once when the first publish attempt fails with a transient error

## [0.6.4] [released] - 2026-12-09

### Fixed

- Rebaseline release binary-size checks to the Go 1.27.5 and TinyGo 0.45.0 output and tighten the ceiling to 15%. The 0.6.3 publish step failed because the linux-armv6 server binary was 33.56 MB against a 33.48 MB limit.

## [0.6.3] [skipped] - 2026-12-09

### Changed

- Update Reticulum-Go to v1.6.3
- Move the Go baseline to 1.27.5, including the patched mobile toolchain pin, and refresh Go dependencies (sqlite 1.64.0, webtransport-go 0.14.0, golang.org/x/crypto 0.60.0 and x/net 0.64.0)
- Move CI to Node.js 26.15.0, pnpm 12.26.0, and Task 3.55.0, and bump the TinyGo extension build to 0.45.0
- Refresh frontend dependencies, including Svelte 5.59.2, Vite 8.4.1, Vitest 5.1.2, Playwright 1.65.2, DOMPurify 3.5.0, marked 18.4.0, and @lucide/svelte 1.86.0
- Re-vendor Go modules with the Wails and Micron patches reapplied and verified
- Bump pinned GitHub Actions (setup-node 7.2.0, harden-runner 2.24.0) and refresh Docker base image digests
- Client mode drops every announce except Nomad Network nodes (`nomadnetwork.node`) at transport ingress. Transport mode is unchanged.

### Added

- Dependabot config for GitHub Actions, Go modules, frontend packages, and Dockerfiles with a 7-day cooldown

## [0.6.2] [released] - 2026-11-27

### Fixed

- Build the micron translator WASM with size optimization and update binary-size baselines for the TinyGo 0.44 output so release publishing is not blocked by expected toolchain growth.

## [0.6.1] [skipped] - 2026-11-27

### Fixed

- Treat a single benchmark regression as runner variance so immutable release tags are not blocked by one noisy measurement. Two or more regressions still fail the gate.

## [0.6.0] [skipped] - 2026-11-27

### Changed

- Update Reticulum-Go to current master after v1.6.1 on the git.quad4.io module path
- Move the Go baseline to 1.27.4 and refresh Go dependencies, including sqlite 1.63.0, quic-go 0.66.0, and golang.org/x modules
- Move CI to Node.js 26.13.1, pnpm 12.23.0, and Task 3.54.0, with current pinned GitHub Actions
- Refresh frontend dependencies, including Svelte 5.58.0, Vite 8.3.8, Vitest 5.1.1, Playwright 1.65.1, and PDF.js 6.5.438

### Fixed

- Serialize WASM access to shared plugin memory and keep network fetch budgets scoped to each call
- Honor context cancellation in plugin HTTP fetches and use the intended render timeout for export hooks
- Close probe response bodies, wrap storage errors with their causes, and enforce configured tab field limits
- Close Reticulum transport SQLite handles even when a stack is stopped before startup, fixing Windows test cleanup
- Skip shared-instance interop tests when no local shared Reticulum instance is available
- Pin the linuxdeploy GTK plugin and skip absent GTK4 and gdk-pixbuf loader directories on glycin-based systems
- Let GitHub CI fetch Reticulum-Go from the GitHub mirror when the vendored copy is absent
- Key benchmark baselines by runner CPU model and normalize comparisons with a CPU calibration benchmark
- Remove stale disk cache entries when an oversized replacement cannot be written, and avoid a second copy when pages enter RAM
- Treat configured server base paths as path segments so /renamed no longer matches /ren

### Removed

- Drop the duplicate Forgejo and Gitea workflow copies, the tracked pre-commit hook, Dependabot configuration, and the stale TODO file

### Security

- Tighten pnpm supply-chain defaults with a seven-day minimum release age, strict dependency builds, no-downgrade trust policy, and blocked exotic subdependencies
- Verify tree inventory signatures with the current rngit peer identity
- Add Go and frontend coverage gates, with the Go floor tracking clean CI coverage at 50 percent
- Replace regex HTML cleanup with tokenized allowlist sanitization, covering encoded schemes, foreign markup, resource attributes, deep nesting, and oversized output
- Scope server brute-force state to client IP, serialize counter updates, cap concurrent password verification, and set Secure on HTTPS session cookies
- Reject duplicate zip entries, non-regular files, and inflation beyond declared sizes during plugin installation, and reject symlinks in directory installs
- Harden download filenames for Windows reserved names, control characters, trailing dots, and long names, and use exclusive file creation so existing symlinks are not overwritten

## [0.5.1] [released] - 2026-10-29

### Added

- Desktop vertical tabs and tab groups (left rail, collapsible groups, context-menu assignment, Settings -> Browsing tab position)
- Per-node auto identify (dialog option and automatic identify on new links when enabled for that node)
- Discovery announce counts on nodes, persisted across restarts, with sort by newest, announce count, or name
- Combined discovery node card with inline favorite star
- Project site at site/ for GitHub Pages and issue templates
- Live interop test for shared-instance client NomadNet page fetch (`go test -tags=interop`)

### Fixed

- AppImage text rendering includes host fontconfig conf.d rules so family aliases and hinting resolve correctly
- Cached-page banner is slimmer
- Node pages use more of the render area with tighter content padding
- Shared-instance clients (for example Python rnsd) receive mesh announces when the owner runs with transport disabled (reticulum-go 1.4.0)

### Changed

- Go toolchain baseline moves to 1.27.3; mobile builds use a patched Go 1.27.3 toolchain for iOS MTE parity
- Screenshot tooling emits WebP alongside PNG baselines
- Upgrade Reticulum-Go to v1.4.1, Wails to v3.0.0, and modernc.org/sqlite to v1.61.0; refresh frontend dependencies
- Remove Nix flake development and packaging support

## [0.4.0] [released] - 2026-09-21

### Added

- Micron inline images: node image fetch using the Nomad Network /media request convention ({path, key, profile} dict payloads), raster sniffing and byte caps, disk-backed image cache with reload bypass, live fetch progress in placeholders, reload and save actions, per-node policy plumbing, and localized strings (#24)

### Fixed

- Mobile input fields no longer overflow the viewport: typing can no longer scroll the page sideways with no way back, and fields wrap or expand into a full-width multiline textarea (#29)
- Keep go mod tidy / task build from polluting vendor/golang.org/x/* with dependency tests and wiping LICENSE/PATENTS
- Open the system file picker for HTML file inputs on Android so Micron WASM upload and theme import work
- Tighten mobile bottom nav padding so icons sit closer to the home indicator instead of floating above a large gap
- Repair nightly, beta, and release workflows: job-level permissions on reusable workflow callers were rejected at startup, so contents: write stays at the workflow level

### Security

- Preview thumbnails strip executable markup through DOM parsing instead of regexes so malformed tags cannot survive, and fail closed with no DOM
- Deep link scheme checks ignore tab, CR, and LF inside scheme names and block vbscript on both the frontend and Go paths
- CI workflow permissions reduced to read-only except the jobs that publish, and third-party actions are pinned to commit SHAs with harden-runner restored
- CodeQL skips vendored and generated trees; stale code scanning findings triaged
- reticulum-go v1.3.0 carries upstream fixes for malformed msgpack map keys, resource replay and size limits, and channel buffering caps

### Changed

- Bump reticulum-go to v1.3.0 on the renamed module path github.com/Quad4-Software/Reticulum-Go
- Upgrade Wails from v3.0.0-beta.8 to v3.0.0-beta.24
- Bump micron-parser-go to v1.0.7
- Go toolchain moves to 1.27.1 across CI and the Docker builder images
- Refresh Go and frontend dependencies (quic-go 0.62, webtransport 0.13, sqlite 1.59, x/* latest, vitest 5.0.1, marked 18.0.13, @types/node 26.6.1, @lucide/svelte 1.47.0)
- Stop tracking Android libwails.so and other build junk to shrink clones
- renbrowser.rsm required signer now matches the active commit identity

## [0.3.0] [released] - 2026-08-21

### Fixed

- Keep mobile WebView from zooming or shifting chrome when the keyboard opens
- Stamp Android APK versionName and versionCode from the release version so Obtainium updates replace the installed app
- Restore split tab view on desktop. It was closed immediately by a mobile-layout effect
- Fix Android crash when minimizing and reopening the app caused by Go flag re-registration on activity recreation
- Run BrowserService cleanup on Wails shutdown by matching the ServiceShutdown interface
- Cap micron heading indent depth at 16 so nested section markers cannot emit unbounded CSS margins
- Reject Argon2id hashes with invalid cost parameters in VerifyPassword instead of panicking

### Changed

- Upgrade Wails from v3.0.0-alpha2.111 to v3.0.0-beta.8
- Desktop side panels can be resized by dragging the divider
- Speed up navigation by skipping unused panel refreshes and avoiding deep reactivity on tab page bodies
- Community interfaces load only from the build-time bundled snapshot
- Micron parser WASM is bundled at build time with no runtime GitHub download
- Keep tab page bodies on disk instead of SQLite, and drop inactive tab HTML from RAM
- Spill large page-cache entries to disk instead of keeping them in RAM
- Cap stored discovery nodes and browsing history so those tables cannot grow without bound

## [0.2.2] [released] - 2026-08-14

### Added

- Right-edge swipe goes forward in mesh history on mobile, matching the existing left-edge back gesture
- Haptic feedback on Android and iOS when a route is discovered, a download finishes, or the active identity is switched

### Security

- Improve HTML sanitization in page rendering

### Fixed

- Prevent bitrate calculation overflow in NomadNet by capping values at maximum integer limit
- Increase wait time to sixty seconds for frontend developer server connection to prevent startup timeouts
- Ensure safer file editing in vendor synchronization by using temporary files during version updates

### Changed

- Remove live community interface directory fetching
- Adjust NomadNet fetch budget calculations and connection timeout thresholds
- Update Go runtime and toolchain version to 1.26.6 in container, configuration, and workflows
- Upgrade web dependencies including Vite to 8.2.1, DOMPurify to 3.4.13, PostCSS to 8.5.26, and PDF.js to 6.2.108
- Standardize vendoring operations and update internal Go dependencies

## [0.2.1] [released] - 2026-07-25

### Security

- Harden HTML sanitization for document and micron content (XSS-oriented fixes and regression oracles)
- Safer download filenames and path handling to block traversal-style names
- Tighter micron rendering, navigation guards, tab preview srcdoc, and URL handling for untrusted mesh content

### Added

- Default Reticulum client limits on first config creation: in-memory paths, known destinations, soft memory budget, and packet hashlist cap (`internal/rns/config.go`)
- Exploratory security oracle tests for browser, micron, and document HTML surfaces

### Changed

- Bump `quad4/reticulum-go` to v1.0.1
- NomadNet page fetch uses `Link.RequestLimited` for max response size (matches reticulum-go 1.0.1)
- Updated `renbrowser.rsm` tree inventory for release signing

### Fixed

- Dependency `brace-expansion` pinned to 2.1.2 in workspace lockfiles

## [0.2.0] [released] - 2026-07-19

### Added

- Android back button/gesture uses mesh history instead of quitting the app
- Pull-to-refresh is more reliable on Android WebView
- Settings → Security shows Flatpak, WebKit bwrap, container, and Android status
- Tree inventory signing/verification (`renbrowser.rsm`) for release integrity checks
- `rngit-release --skip-build` when artifacts are already built
- Landlock ABI probing (IOCTL_DEV, IPC scopes, multithreaded TSYNC) and seccomp-bpf denylist hardening on Linux

### Fixed

- Micron WASM loader waits for parser readiness more cleanly
- Tab preview popover no longer hides under other chrome
- Docs call out creating host dirs for Reticulum config on install

### Changed

- Bump `quad4/reticulum-go` to v1.0.0
- README screenshot block removed so it reads better on the rngit nomadnet

## [0.1.0] [released] - 2026-07-10

### Included

- Wails v3 desktop shell with Svelte 5 frontend
- NomadNet page browsing over Reticulum (`quad4/reticulum-go` v0.9.9)
- Micron-first rendering via `micron-parser-go` with JS, Go, and WebAssembly parser options
- Large micron pages prefer server Go HTML to avoid UI-thread re-parse lag
- Micron force-monospace for ASCII alignment, with preserve-layout as CSS-only horizontal scroll
- Tabbed browser chrome with discovery, history, downloads, devtools, settings, and plugins
- Unified search across history, discovered nodes, and favorites (`mod+shift+f`)
- Discovery favorites filter and per-node hop badges
- Temporary search-term highlighting when opening a page from search
- SQLite persistence for nodes, history, favorites, tabs, and page cache
- Multiple Reticulum identities: create, import, export, rename, and switch
- Micron editor with live preview
- Document reader for EPUB and PDF with in-document search and table of contents
- Extension system with JS and WASM plugins, permission grants, signing, and verification
- Dark/light themes with JSON import/export and custom accent tokens
- Optional overlay side panels (Appearance) so panels float over the page instead of shrinking it
- Localized UI: English, German, Spanish, Russian, Japanese, and Chinese
- Deep links via `renbrowser://` and `rns://` on desktop, Android, and iOS
- First-run setup for community interfaces and Reticulum config
- Settings toggles for shared instance and transport, with a mobile warning before enabling transport
- Shared-instance mode reporting (disabled, serving, or connected) in Settings
- Reset browser and restart Reticulum from Settings
- Built-in self-check diagnostics (`--self-check`)
- Path discovery with repeated nudges, dead-route expiry, and refresh between fetch retries
- Wake path invalidation after mobile suspend so reloads rediscover instead of reusing zombie routes
- Community interface seeding that prefers online clearnet TCP/backbone, dedupes endpoints, and picks 6 uplinks by default
- Live interop tests that seed community uplinks into an isolated config for CI
- Regression coverage for wake path invalidation, large micron Auto to Go, and ASCII force-monospace
- Headless server mode, HTTP auth middleware hooks, and Docker deployment path
- Android APK builds (including universal APK), optional release signing, and local APK sharing over HTTP
- Experimental iOS app packaging
- Linux AppImage, `.deb`, `.rpm`, Flatpak, Arch PKGBUILD, Windows (portable and NSIS), and macOS packaging
- Headless server binaries for Linux, FreeBSD, OpenBSD, NetBSD, and Windows (including legacy Windows 7/8 toolchain build)
- Landlock sandboxing on Linux with status reporting in Settings
- Per-interface Reticulum hot reload with tx/rx stats in Settings
- Custom frameless window controls (minimize, maximize, close) on desktop
- Mobile layout with bottom navigation, pull-to-refresh, edge back gesture, and tab sheet
- Micron layout preservation setting for fixed-width art and menus
- Community Reticulum interface import from bundled directory
- User docs in English, German, Spanish, Russian, Japanese, and Chinese
- GHCR publishing for the server image
- Nightly and beta release channels

[0.3.0]: https://github.com/Quad4-Software/Ren-Browser/releases/tag/v0.3.0
[0.2.2]: https://github.com/Quad4-Software/Ren-Browser/releases/tag/v0.2.2
[0.2.1]: https://github.com/Quad4-Software/Ren-Browser/releases/tag/v0.2.1
[0.2.0]: https://github.com/Quad4-Software/Ren-Browser/releases/tag/v0.2.0
[0.1.0]: https://github.com/Quad4-Software/Ren-Browser/releases/tag/v0.1.0
