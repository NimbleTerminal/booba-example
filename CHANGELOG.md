# Booba Example changelog

## [Unreleased]

### Added

- `task build-web`, `task serve`, and the WASM build tasks accept
  `TOOLCHAIN=tinygo` (using `-gc=boehm -no-debug`) alongside the default Go
  build, with TinyGo trade-offs and flag guidance in `README.md` and
  `AGENTS.md`.

### Fixed

- The browser page handles both Go and TinyGo `wasm_exec.js` exit lifecycles
  and pending timers cleanly.

## [0.14.0] - 2026-12-14

### Changed

- The example moved to [NimbleTerminal/booba-example](https://github.com/NimbleTerminal/booba-example).
  Its Go module path changed from `github.com/NimbleMarkets/go-booba-example`
  to `nimbleterminal.dev/booba-example`.
- The app and asset tool now use `nimbleterminal.dev/booba` v0.14.0.
  Upstream Bubble Tea v2.3.0 supports WebAssembly. If you based your app on
  the previous example, remove the `replace` directive for the
  `neomantra/bubbletea` fork when upgrading.
- The checklist stays open until you quit. The 30-second countdown is gone.
- `task serve` now uses Python 3’s built-in HTTP server on
  `127.0.0.1:3000`. You can still serve `web/` with any static server
  that supports WebAssembly.

### Added

- The checklist shows how many items are complete. Click or tap a row to
  toggle it, or press **r** to reset the checklist.
- The browser page shows loading and error messages and offers a restart
  link after the program exits.
- `task ci` and GitHub Actions check formatting, modules, tests, vet, and
  native and WASM builds. New tests cover checklist input, resizing, and quit.

### Fixed

- Long rows stay aligned with their click targets in narrow terminals.
- The web build regenerates the WASM binary and `wasm_exec.js` together
  when switching Go toolchains.
- The browser reports nonzero Go exit codes and releases terminal resources
  on exit so keyboard focus can move to Restart.
- The server no longer applies Booba’s terminal settings twice or treats
  a normal shutdown as an error.

## [0.7.0] - 2026-09-29

The first tagged version used `github.com/NimbleMarkets/go-booba-example`
and `go-booba` v0.7.0. It included a shared Bubble Tea checklist, native
and WebAssembly builds, an HTTP/WebSocket server, and GitHub Pages deployment.

[Unreleased]: https://github.com/NimbleTerminal/booba-example/compare/v0.14.0...main
[0.14.0]: https://github.com/NimbleTerminal/booba-example/compare/v0.7.0...v0.14.0
[0.7.0]: https://github.com/NimbleTerminal/booba-example/tree/v0.7.0
