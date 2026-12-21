<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Refactor roadmap

This document tracks the remaining architecture and terminal UI improvements.

## Completed refactor

### Initial cleanup

- [x] Replace Klondike pile-index magic numbers with named constants.
- [x] Group terminal box coordinates in `screenLayout`.
- [x] Consolidate terminal rendering to one `Show()` call per game-loop iteration.
- [x] Centralize suit-to-foundation mapping.
- [x] Remove redundant slice conversions.
- [x] Add bounds protection to `Pile.CheckMove`.
- [x] Encapsulate deck, piles, variant, and current move in `game`.
- [x] Remove the gameplay variant global and pass the variant explicitly.
- [x] Separate keyboard parsing from state mutation; key parsing now emits a deal action.
- [x] Update tests for variants, layout invariants, invalid indexes, and side-effect-free key parsing.

### Foundation and package boundaries

- [x] Separate Klondike game rules from terminal UI rendering and input handling.
- [x] Encapsulate pile transitions and preserve `Firstfaceup` invariants through `MoveStart` and `MoveTo`.
- [x] Replace raw pile types and move counts with typed/domain values.
- [x] Keep move validation centralized while exposing a reusable move execution boundary.

### Reusable solitaire engine

- [x] Clarify move semantics by separating card counts from source indexes.
- [x] Move generic move representation and execution into `solitaire`.
- [x] Keep reusable game state, waste recycling, pass handling, and win-state mechanics outside terminal rendering.
- [x] Inject deterministic deck sources for reproducible game setup tests.
- [x] Centralize variant selection and game configuration in the game state.

### Klondike cleanup

- [x] Keep Klondike setup, tableau/foundation rules, and waste-1/waste-3 behavior in the non-rendering game layer.
- [x] Keep terminal rendering layout data-driven through `screenLayout`.
- [x] Remove stale commented code, obsolete interfaces, and unnecessary compatibility wrappers.

### Validation and automation

- [x] Add focused tests for the reusable solitaire engine and game/UI boundary.
- [x] Add CI checks for formatting, tests, vet, and builds.

### Completed refactor validation

The completed refactor passes:

```text
go test ./...
go vet ./...
go build ./...
git diff --check
```

## Generic card containers

- [x] Extract reusable ordered-card operations into `generic.Stack`.
- [x] Keep `Firstfaceup`, pile roles, and move validation in `solitaire.Pile`.
- [x] Add focused tests for generic stack transfers and preserved solitaire behavior.

## Accessible terminal UI

### UI and game boundaries

- [x] Separate terminal focus/selection state from game state.
- [x] Keep input translation, rendering, and game-rule application in separate layers.
- [x] Preserve existing keyboard shortcuts while introducing the new navigation model.

### Focus and selection

- [x] Add keyboard focus navigation with arrows and `hjkl`.
- [x] Use `Enter` to select or move and `Esc` to clear a selection.
- [x] Add stable textual labels for waste, tableau piles, and foundations.
- [x] Add ASCII/text markers for focus and selection; do not rely on color or reverse video.
- [x] Report focused pile, selected pile, selected cards, and the next valid action in a fixed status area.
- [x] Report successful moves and invalid moves as text messages.
- [x] Keep status text compact and stable for braille displays and screen readers.

### Rendering

- [x] Render face-down cards with visible card-back placeholders.
- [x] Offset tableau cards so hidden and face-up cards remain distinguishable.
- [x] Highlight selected cards using text markers, styles, and status text.
- [x] Redraw the complete frame from current state.
- [x] Clear card regions before drawing to prevent stale cards.
- [x] Separate board, status, and help rendering.

### Terminal behavior

- [x] Add suit colors and distinct styles for focus, selection, errors, and status.
- [x] Treat colors, borders, and reverse video as supplemental cues only.
- [x] Preserve readable ASCII behavior without color support.
- [x] Recompute layout on terminal resize events.
- [x] Provide compact layouts where possible while retaining a clear minimum-size error.
- [x] Add in-terminal quit confirmation, restart, and win/loss screens.

### Self-voicing

- [ ] Add a command-line argument to enable self-voicing without changing the default silent behavior.
- [ ] Define a speech interface and injectable implementation so game logic is independent of the platform speech backend.
- [ ] Announce focus changes, selections, available actions, moves, invalid moves, deals, resize errors, and win/loss states.
- [ ] Keep announcements concise, deterministic, and coordinated with the fixed status-area text.
- [ ] Handle unavailable or failing speech backends explicitly while keeping the terminal game playable.
- [ ] Document the command-line option, supported speech backend requirements, and fallback behavior.
- [ ] Add tests for argument parsing, announcement content, event ordering, disabled self-voicing, and speech-backend failures.

## UI validation

- [x] Test focus and selection status text with simulation screens.
- [x] Test textual markers independently of color and cursor styling.
- [x] Test face-down card rendering and tableau offsets.
- [x] Test invalid-move and successful-move messages.
- [x] Test redraw clearing after moves.
- [x] Test resize handling and minimum-size behavior.
- [x] Run `gofmt -l generic solitaire`.
- [x] Run `go test ./...`.
- [x] Run `go vet ./...`.
- [x] Run `go build ./...`.

## Future architecture

### Injectable Klondike rules

- [x] Identify the validation decisions currently embedded in the Klondike game layer.
- [x] Define a rules interface for legal moves, pile transitions, waste recycling, pass limits, and win detection.
- [x] Move the existing Klondike validation into the default rules implementation without changing behavior.
- [x] Inject the rules implementation into game construction and move application.
- [x] Add focused tests using the default rules and a deterministic test double.
- [x] Verify that invalid moves, waste variants, pass limits, and win detection remain unchanged.

### Importable game package

- [x] Separate reusable Klondike state transitions from terminal-specific types, rendering, input, logging, and screen management.
- [x] Create an importable Klondike package with a small public API for game creation, state inspection, move application, dealing, restart, and game status.
- [x] Keep command-line parsing and terminal initialization in a thin `main` package.
- [x] Update the terminal command to use the importable package without duplicating game rules.
- [x] Preserve existing keyboard shortcuts, variants, status messages, and terminal behavior.
- [x] Add package-level tests that do not require a terminal or `tcell.Screen`.
- [x] Add an integration test covering the terminal command and package boundary.
- [x] Run `gofmt -l generic solitaire`, `go test ./...`, `go vet ./...`, and `go build ./...`.
