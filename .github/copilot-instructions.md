<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Copilot instructions

## Build, test, and run

This is a Go module (`github.com/tmasterson/cardgames`) with Go 1.14 declared in `go.mod`.

- Build all packages: `go build ./...`
- Run all tests: `go test ./...`
- Run tests for one package: `go test ./generic`, `go test ./solitaire`, or `go test ./solitaire/klondike`
- Run one test: `go test ./generic -run '^TestDeal$'` (replace the package and test name as needed)
- Run static checks: `go vet ./...`
- Check formatting: `gofmt -l generic solitaire`; format changed files with `gofmt -w <files>`
- Start the terminal game: `go run ./solitaire/klondike -v 3`

The `-v` flag accepts only `1` or `3` and selects the Klondike waste-deal variant. The terminal UI requires a screen at least 80 columns by 25 rows.

## Architecture

- `generic` contains card and deck primitives shared by games. `Card` stores display values (`Rank`, `Suit`), rule values (`Rvalue`, `Svalue`), color, and face-up state. `Deck.Deal` advances `LastDealt` without removing cards and sets `AllDealt` when the deck is exhausted.
- `solitaire` contains the reusable `Pile` model and move operations. `CheckMove` enforces tableau/foundation rules; `MoveTo` transfers a suffix of cards and reveals the next hidden card through `Firstfaceup`.
- `solitaire/klondike` is an executable `main` package combining setup, input handling, game rules orchestration, and tcell rendering. It uses a fixed 12-pile layout: tableau `0..6`, waste `7`, and foundations `8..11`.
- The Klondike loop deals the tableau, deals the initial waste, polls tcell events, translates key sequences into a `move`, validates/transfers cards through `Pile`, redraws the screen, and ends after a win or the selected number of waste passes. Aces are converted from rank value 14 to 1 during game setup.
- Klondike UI tests use `tcell.NewSimulationScreen`; keep rendering logic testable without requiring a real terminal.

## Repository-specific conventions

- Pile type uses `solitaire.PileType`: `solitaire.Tableau`, `solitaire.Waste`, and `solitaire.Foundation`. Preserve the pile index mapping when changing game logic.
- `Firstfaceup` is the index of the first face-up card, not the number of face-up cards. Move and reveal operations must keep it synchronized with `Cards`.
- Card actions are represented by the local `move` struct (`from`, `to`, `pass`, `count`, `deal`). `parseKey` only translates input; `game.apply` performs waste dealing and card movement.
- The terminal UI uses compact rank/suit strings and fixed coordinates. Changes to screen layout should preserve the minimum-size check and use `putString`/`makeBox` rather than writing runes directly in multiple places.
- Tests construct cards with explicit numeric rank/suit values and colors. When adding rules or fixtures, keep those fields consistent with the displayed rank and suit because move validation uses the numeric/color fields.
- The repository has no Makefile or CONTRIBUTING guide; use the commands above as the canonical local checks. CI runs formatting, tests, vet, and builds.
