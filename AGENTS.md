# Repository

- Maintain the Node package and Go CLI/GUI in parallel. Fix shared behavior in both implementations unless the user narrows the scope.
- Use PowerShell on Windows and prefer `/` in paths. Use pnpm with separate lockfiles at the root and in `go/gui/frontend`.
- Keep `fixtures/`, `go/` and test data out of the published Node package via `.npmignore`.
- Treat `fixtures/` as the shared parser and metadata contract. Favor distinct DOM and metadata cases over duplicate pages.
- Use only user-provided local captures for THBWiki fixtures. Never automate crawling or fixture refreshes.

# Go

- Keep the CLI and GUI thin. Share business logic through `go/internal/application`, with domain types in `domain`, providers in `source` and composition in `bootstrap`. Follow `go/.go-arch-lint.yml` for dependencies.
- Preserve plan previews, output conflict checks and two-phase renames with rollback on rename failure. Tags are written per file, in place when they fit and via a temporary file otherwise. A failed write can leave earlier changes in place.
- Use the Go and Wails versions in `go/go.mod` and invoke Wails via `go tool wails3`.
- Keep architecture-specific `.syso` resources beside each `main` package. Both use `assets/logo.ico`. The root `pnpm run version:sync` updates Windows version metadata and generates the CLI resource. The Wails build generates the GUI resource.

# GUI

- Use Vue 3, Pinia and PrimeVue with TypeScript and TSX. Keep business rules in Go. Do not add Vue SFCs or `vue-tsc`.
- In `go/gui/frontend/src`, access Wails through `GUIApi` in `shared/api`. Keep `shared/api/native.ts` and `shared/fixture-api` in sync. Never hand-edit generated `bindings/` or `embed/dist/` under `go/gui/frontend`.
- Pass plain DTOs to `structuredClone`. Unwrap Vue and Pinia proxies with `toRaw` first.
- Use only native `div` elements in TSX, except for `label` in shared form fields. Use shared or PrimeVue components for controls and media. Preserve attribute passthrough in shared components. Leave `aria-*`, `role` and `tabindex` to the UI library.
- Keep layouts compact and consistent across pages, dialogs and empty states. Derive loading UI from the active operation and avoid layout shifts, duplicate placeholders and unusable controls.
- Add guards only for reachable interactions. Consider shortcuts, drops, rapid repeats and navigation during async work. Avoid duplicating guarantees from the UI or session lifecycle.
- Native modal dialogs block their owner. If a picker needs a guard against repeated requests, apply it only to the initiating action.
- Handle filesystem and network failures, directory conflicts, file changes after preview, shutdown and concurrent access at the layer that owns them.

# GUI debugging

- Interactive checks are optional. Use Computer Use to interact with the native GUI. Reuse the running GUI and stop only processes you started for the check.
- Exercise the affected interaction, including rapid repeats and immediate navigation when relevant. Report runtime observations separately from build results.
- Keep fixture mode offline and away from real music files. Fixture results cannot verify native behavior.
- If debugging fails, report the failure and what remains unverified. Do not substitute WSL, Linux cross-builds or a separate Wails server.

# Validation

Run only the checks relevant to the change.

- Node (root) — `pnpm run check`, `pnpm run build`, `pnpm run test`.
- Go (`go/`) — `go test ./...`, `golangci-lint run --config .golangci.yml`, `go build -trimpath -o ./bin/thtag.exe ./cmd/thtag`. For dependency changes, run the Go architecture check from `.github/workflows/ci.yml`.
- GUI (`go/gui/`) — `go tool wails3 task build:frontend` regenerates bindings as needed and runs the frontend checks and build. For the full app, run `go tool wails3 task build` once and verify `../bin/TouhouTagger.exe`. This includes the frontend build.
- WASM (root) — rebuild with `./go/wasm-src/build.ps1`, then run the Go CLI build and `go test ./internal/imagecodec/...` from `go/`. A matching hash alone does not verify behavior.
