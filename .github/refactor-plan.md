<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Refactor plan

## Completed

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

## Completed in this refactor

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

## Validation

The current refactor passes:

```text
go test ./...
go vet ./...
go build ./...
git diff --check
```

## Future architecture

- Move Klondike-specific validation behind an injectable rules interface.
- Split the Klondike game layer into an importable package and a thin terminal command.
