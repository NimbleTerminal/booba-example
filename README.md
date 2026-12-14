# Booba Example

[Try the checklist on GitHub Pages](https://nimbleterminal.github.io/booba-example/) · [Changelog](CHANGELOG.md)

Run one [Bubble Tea](https://github.com/charmbracelet/bubbletea) model in a
terminal, in the browser with WebAssembly, or on a Go server.
[Booba](https://github.com/NimbleTerminal/booba) v0.14.0 uses upstream
Bubble Tea v2.3.0. A checkout and Go 1.26.8 or newer are enough to build
all three versions.

Example tags match the Booba version pinned in [go.mod](go.mod). We skip
versions when we don't publish an example, which is why `v0.14.0` follows
`v0.7.0`.

## Run locally

Start in your terminal with `go run ./cmd/example`.

Use **↑/↓** or **j/k** to move. Press **Space** or **Enter** to toggle an
item, or click or tap its row. Press **r** to reset and **q** to quit.
The checklist stays open until you quit. Each session starts fresh.

For the browser, run these commands from the repository root.

```sh
GOOS=js GOARCH=wasm go build -o web/app.wasm ./cmd/example
go tool booba-assets --no-index web/
python3 -m http.server 3000 --bind 127.0.0.1 --directory web
```

Open [127.0.0.1:3000](http://127.0.0.1:3000/). Python 3 is only used to
serve the files. Any static server that serves `.wasm` as `application/wasm`
will work. All application code runs in the browser.

With [Task](https://taskfile.dev/) installed, use `task run` for the terminal
or `task serve` for the browser.

## How it works

[The entrypoint](cmd/example/main.go) is the same on both platforms.

```go
func main() {
    if err := booba.Run(model.Model{}); err != nil {
        log.Fatal(err)
    }
}
```

Booba runs a native Bubble Tea program by default and installs its browser
bridge when compiled for `js/wasm`. To try your own app, replace
[the checklist](internal/model/model.go) with your Bubble Tea model.

[go.mod](go.mod) pins the library and the `booba-assets` tool together.
The tool copies Go’s `wasm_exec.js`, Booba, and the ntwebterm emulator into
`web/`. Run both build commands with the same Go toolchain so the runtime
matches the WASM binary. No npm install or Bubble Tea fork is needed.

This example uses `--no-index` because [web/index.html](web/index.html)
provides loading, error, and restart states. In a new project, omit that
flag to generate Booba’s starter page too.

## Run the Go server

To keep the application on the server, run the separate
[server entrypoint](cmd/example-server/main.go).

```sh
go run ./cmd/example-server --listen 127.0.0.1:8080
```

Open [127.0.0.1:8080](http://127.0.0.1:8080/) in two tabs to try independent
sessions. Booba serves its embedded terminal and connects each tab to a new
model over WebTransport or WebSocket. Booba supplies the terminal I/O
options automatically.
This mode needs no WASM build. If you have Booba’s native client installed,
connect with `booba-sip-client ws://127.0.0.1:8080/ws`.

## Deploy to GitHub Pages

1. Fork the repository and enable GitHub Actions.
2. Under **Settings → Pages**, choose **GitHub Actions** as the source.
3. Push to `main` or run **Deploy to GitHub Pages** from the Actions tab.

[The workflow](.github/workflows/pages.yml) builds and uploads `web/`.
Relative URLs keep the page working under a repository path such as
`/booba-example/`.

## Development

| Task | Purpose |
| --- | --- |
| `task build-web` | Build the static site in `web/` |
| `task run-server` | Start the Go server |
| `task ci` | Check formatting and modules, test, vet, and build all targets with `GOWORK=off` |
| `task go-lint` | Run golangci-lint |
| `task clean` | Remove generated files |
| `task list` | Show all tasks |

## License

[MIT](LICENSE.txt) © 2026 [Neomantra Corp](https://www.neomantra.com).

Made with :heart: and :fire: by the team behind [Nimble.Markets](https://nimble.markets).
