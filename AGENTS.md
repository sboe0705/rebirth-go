# AGENTS.md

Notes for AI agents and contributors.

## Project
Go implementation of a hex board game using Ebitengine (`github.com/hajimehoshi/ebiten/v2`). Goal: playable PC version including a computer opponent. Currently 1–4 players (the user plus computer players on level easy, normal or hard; each level plays an `ai.Strategy`, see `internal/ai`; `-simulate` lets strategies play each other without window): random draws from shuffled tile supplies, placement and scoring including castles and Scotland mission cards (no round tower bonuses).

## Rules
- Minimal and working; short explanations. Language for docs, comments, commit messages and user-facing text: **English**.
- Strictly separate game logic and rendering: `internal/hex`, `internal/board` and `internal/ai` never import Ebitengine and know nothing about pixels. Pixel math only in `internal/layout`, drawing only in `internal/render`.
- Coordinates: axial `(q, r)`, pointy-top, neighbor directions `(+1,0) (+1,-1) (0,-1) (-1,0) (-1,+1) (0,+1)`. Formulas per Red Blob Games "Hexagonal Grids".
- Board: `map[hex.Hex]*Tile`; a missing entry means no tile.
- Maps are text files in `internal/board/maps/` (format see README).
- Do not add graphics, texts or map layouts from commercial games to the repo.

## Checks
```sh
go vet ./... && go test ./...
shellcheck scripts/*.sh
./scripts/build.sh
```
The Linux build needs CGO and X11/GL headers (see README); Windows is cross-compiled with `CGO_ENABLED=0`.
Cover new logic in `hex`, `layout`, `board`, `ai` with tests (they run without a display).
Shell scripts must pass `shellcheck` (CI) and run with `set -euo pipefail`.

## Release
`./scripts/release.sh` suggests the next version from the commits since the last tag, runs the checks and pushes the tag `vX.Y.Z` from `main` (`--dry-run` to try it out). `.github/workflows/release.yml` builds `rebirth-linux-amd64.tar.gz` and `rebirth-windows-amd64.zip` (version-independent names) and publishes the GitHub release. Tags with a hyphen are pre-releases.

## Browser
`./scripts/build-web.sh` builds the WebAssembly version (`web/index.html` + `wasm_exec.js` + `rebirth.wasm`) into `bin/web/`; `./scripts/run-web.sh [port]` builds and serves it locally. `.github/workflows/pages.yml` deploys it to GitHub Pages on every push to `main`. In the browser (`runtime.GOOS == "js"`) the game always uses random maps; `-map` is ignored. On narrow (usually portrait) screens the HUD uses compact half-width panels without the move log and the board may use the full window. On touch screens a tap places a tile, dragging pans the board and two-finger pinching zooms it (Ebitengine suppresses mouse events on touch, so touches are handled via the touch API).
