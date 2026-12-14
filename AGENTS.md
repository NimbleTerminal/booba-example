# Agents Guide — `booba-example`

This repository demonstrates running one shared Bubble Tea v2 model
(`internal/model`) across three targets using `nimbleterminal.dev/booba`:

1. **Native terminal CLI**: `cmd/example/main.go` (`booba.Run`)
2. **Browser WebAssembly**: `cmd/example/main.go` compiled to `web/app.wasm`
   with `go` or `tinygo`, hosted by `web/index.html` and assets generated via
   `go tool booba-assets`
3. **Go HTTP / WebSocket / WebTransport server**: `cmd/example-server/main.go`
   (`booba/serve`)

## Key Invariants

- **Preserve `web/index.html`**: `web/index.html` is hand-maintained (loading,
  error, and restart states). Always pass `--no-index` when running
  `booba-assets` so the starter template does not overwrite it.
- **Generated files stay untracked**: `bin/`, `web/app.wasm`,
  `web/wasm_exec.js`, `web/booba/`, `web/ntwebterm/`, and `web/ghostty-web/`
  are build outputs ignored by `.gitignore`.
- **Preflight checks**: Run `task ci` (fmt, tidy, verify, test, vet, native +
  WASM build, `git diff --check`) and `task go-lint` before finishing changes.

## Go vs. TinyGo WASM Builds (`TOOLCHAIN=go|tinygo`)

`Taskfile.yml` supports `TOOLCHAIN=go` (default) and `TOOLCHAIN=tinygo` across
`build-wasm`, `build-assets`, `build-web`, `build`, and `serve`:

```sh
task build-web                    # standard Go (default)
task build-web TOOLCHAIN=tinygo   # TinyGo with -gc=boehm -no-debug
```

### Motivation & Trade-offs

- **Standard Go (`GOOS=js GOARCH=wasm go build`)**: ~6.5 MB raw (~1.8 MB
  gzipped), ~12.4 MiB initial WASM linear memory. Fast incremental builds,
  preemptive goroutine scheduling, and full Go language/stdlib/reflection
  compatibility. Used by default in `task ci` and GitHub Pages.
- **TinyGo (`tinygo build -target=wasm -gc=boehm -no-debug`)**: ~1.7 MB raw
  (~632 KB gzipped, ~3x smaller) and ~5.0 MiB WASM linear memory. Better for
  bandwidth-sensitive browser loads and cold-start latency, at the cost of
  slower full-program LLVM + Asyncify builds (~10s), single-threaded
  cooperative `asyncify` scheduling, and TinyGo's stdlib/reflection subset.

### Required TinyGo Flags & Operational Knowledge

1. **Always use `-gc=boehm` for Bubble Tea / Booba WASM**:
   - TinyGo's `-target=wasm` defaults to `-gc=precise`, which uses TinyGo's
     embedded 16-byte block mark-and-sweep allocator (`gc_blocks.go`) designed
     for microcontrollers with tiny static heaps.
   - Bubble Tea v2, Lipgloss, and Ultraviolet allocate strings, ANSI buffers,
     styles, and cell grids on every frame (~60 fps). `-gc=boehm` links the
     Boehm-Demers-Weiser collector (`bdwgc`) with TinyGo's explicit pointer
     layout descriptors, handling high-rate TUI allocation churn, heap growth,
     and finalizers reliably for only ~100 KB raw (~26 KB gzipped) overhead.

2. **Always pass `-no-debug` for release and size builds**:
   - TinyGo embeds ~5 MB of DWARF debug sections by default (~6.7 MB with
     DWARF vs. ~1.7 MB with `-no-debug`), hiding the size reduction if omitted.

3. **Always pair `app.wasm` with the matching `wasm_exec.js`**:
   - Standard Go (`lib/wasm/wasm_exec.js`) and TinyGo (`targets/wasm_exec.js`)
     shims are incompatible. Always run `go tool booba-assets --toolchain
     tinygo --no-index web/` when building with TinyGo, and `--toolchain go`
     (default) when building with standard Go.

4. **Pin `GOTOOLCHAIN` to `go.mod` when invoking `tinygo`**:
   - TinyGo lags brand-new Go minor releases (for example, TinyGo 0.45 supports
     Go <= 1.26 and fails compiling Go 1.27's `internal/runtime/maps`).
   - Always ensure `GOTOOLCHAIN` matches the `go` directive in `go.mod` (e.g.,
     `GOTOOLCHAIN=go1.26.8`) when running `tinygo` on hosts with a newer system
     `go`. `Taskfile.yml` derives this automatically from `go.mod`.

5. **Keep `web/index.html` compatible with both `wasm_exec.js` lifecycles**:
   - **Standard Go** invokes `go.exit(code)`, stores timers in
     `go._scheduledTimeouts`, and resolves `go.run(instance)` when `main()`
     returns.
   - **TinyGo** sets `go.exited = true` and `go.exitCode = code` only on WASI
     `proc_exit` (`os.Exit`), stores its scheduler wakeup timer in
     `go._scheduledWakeup`, and leaves `go.run(instance)` pending when `main()`
     returns asynchronously after `_start` yields. On a clean Bubble Tea quit,
     `booba/wasm` sets `window.bubbletea_exited = true` and `BoobaWasmAdapter`
     transitions `BoobaTerminal` to `'disconnected'`. Any edits to
     `web/index.html` must preserve handling for both runtimes.
