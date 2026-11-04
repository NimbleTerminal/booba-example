# Booba Example migration handoff

Prepared 2026-11-04 in `/Users/evan/projects/booba-example` on `migration/vanity`.

## Preserved history

- `origin`: `git@github.com:NimbleTerminal/booba-example.git` (public, currently empty).
- `legacy`: `git@github.com:NimbleMarkets/go-booba-example.git` (unchanged).
- Original main: `2e9e8c60bdc02162328cfc6371a674bfc5efb2b4`, 11 reachable commits.
- Historical lightweight tag `v0.7.0`: `3304f1c148904d506bc9a5f79302bc4e16bc6481`.
- No additional source branches or nested Go modules were found.
- No history was rewritten, tags moved, refs pushed, or repositories archived.

The historical tag retains `github.com/NimbleMarkets/go-booba-example` as its
module path. It must not be used as a vanity-path release.

## Migration and validation

The root module and self-imports now use `nimbleterminal.dev/booba-example`.
The library and asset tool resolve the published `nimbleterminal.dev/booba@v0.12.1`;
there is no local Booba replacement. The Bubble Tea replacement is pinned to
`github.com/neomantra/bubbletea/v2 v2.0.0-20261020122444-536722b0bdb6`, matching Booba.

Passed `task ci`, `task go-lint` with golangci-lint v2.15.0, `actionlint`, and
`git diff --check`. This includes module tidy/verify, native compilation, vet,
Go package tests (the example has no test cases), WASM compilation, and asset
generation. Generated files are ignored and the custom index is preserved.

The generated site was served at `http://127.0.0.1:8124/booba-example/` and
checked in Chrome: the WASM program rendered, keyboard Down/Enter selected
"Go to the market", the countdown and terminal dimensions appeared, and the
program exited normally. This is a desktop WASM smoke check, not a full
mobile/browser or WebSocket/WebTransport compatibility matrix.

The infrastructure mapping was added to `NimbleTerminal-infra/terraform/main.tf`.
The reviewed Terraform plan changed only the vanity Worker's MODULES binding:
zero resources added or destroyed, one updated. It was applied successfully.
`task check MODULE=booba-example` passed. Root and subpackage discovery should
return this root mapping:

```html
<meta name="go-import" content="nimbleterminal.dev/booba-example git https://github.com/NimbleTerminal/booba-example">
```

## User-operated import and deployment

Actions is currently **disabled** on the destination. Its prior policy was enabled,
all actions allowed, with no SHA-pinning requirement. Historical workflows can
run even if the migration branch contains guards, so keep it disabled until the
old refs have been imported and compared.

1. Recheck the destination is empty and source IDs above have not changed:

   ```sh
   git ls-remote origin
   git ls-remote legacy 'refs/heads/*' 'refs/tags/*'
   ```

2. Push the unchanged history and historical tag explicitly:

   ```sh
   git push --atomic origin refs/remotes/legacy/main:refs/heads/main refs/tags/v0.7.0:refs/tags/v0.7.0
   ```

3. Compare source/destination main and tag IDs. Restore Actions to its prior policy.
   Then push the prepared branch for CI:

   ```sh
   git push -u origin migration/vanity
   ```

4. Require green CI. Enable Pages with GitHub Actions as the source and configure
   the github-pages environment. Review and merge the migration into main, then
   push main and verify https://nimbleterminal.github.io/booba-example/.
   Relative asset URLs support the project path without a custom domain.

5. From a temporary module, test vanity resolution at the pushed migration commit
   with `GOWORK=off`, with no local example replacement. Do not publish a new
   module tag until this succeeds. Keep existing tags unchanged.

6. Push Booba's separately prepared starter-template link update after the new
   repository and deployed demo are usable. Add the legacy README notice below
   and archive the original example only after validation. Coordinate that with
   retiring NimbleMarkets/go-booba. Preserve old tags and release attachments.

## Legacy README notice (prepared, not published)

> This example has moved to [NimbleTerminal/booba-example](https://github.com/NimbleTerminal/booba-example).
> Use [the new demo](https://nimbleterminal.github.io/booba-example/) and its
> migration instructions. The maintained example uses `nimbleterminal.dev/booba`;
> this repository is retained for historical commits and the old `v0.7.0` tag.
