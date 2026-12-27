<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# FreeCell roadmap

This roadmap describes the work required to add FreeCell as a reusable
solitaire game and a terminal command without coupling game rules to terminal
rendering.

## Architecture and package boundaries

- [ ] Define a reusable FreeCell package under `solitaire/freecell`.
- [ ] Keep game state, move validation, dealing, win detection, and undo
  history independent of `tcell` and terminal input.
- [ ] Expose a small public API for game creation, deterministic deck setup,
  state inspection, move application, restart, undo, and win status.
- [ ] Reuse `generic.Card`, `generic.Deck`, `generic.Stack`, and
  `solitaire.Pile` where their invariants fit FreeCell.
- [ ] Keep the terminal command thin and separate from the importable game
  package.
- [ ] Avoid duplicating focus, selection, layout, speech, and rendering logic
  that already belongs in `terminalui`.

## FreeCell rules and state

- [ ] Model eight tableau columns, four free cells, and four foundations with
  stable typed identifiers.
- [ ] Deal all 52 cards face-up into eight tableau columns using the standard
  7/7/7/7/6/6/6/6 distribution.
- [ ] Preserve deterministic deck injection for reproducible games and tests.
- [ ] Implement alternating-color, descending-rank tableau moves.
- [ ] Allow empty tableau columns to receive any valid movable card sequence.
- [ ] Allow a card to move to an empty free cell only when that cell is empty.
- [ ] Implement same-suit, ascending-rank foundation moves beginning with
  aces.
- [ ] Calculate the maximum movable sequence from the available free cells and
  empty tableau columns.
- [ ] Validate multi-card moves against the calculated sequence capacity.
- [ ] Detect completed foundations and the overall win state.
- [ ] Define behavior for invalid moves without mutating game state.
- [ ] Add undo snapshots for every successful state-changing action.

## Game actions and API

- [ ] Define typed actions for moving cards, moving to foundations, moving to
  free cells, restarting, and undoing.
- [ ] Return explicit move results suitable for both text status messages and
  self-voicing.
- [ ] Report invalid source, destination, sequence, capacity, and occupied
  free-cell errors deterministically.
- [ ] Provide read-only state access for rendering and accessibility layers.
- [ ] Keep all state transitions centralized in the FreeCell game package.

## Terminal interface

- [ ] Add a `solitaire/freecell` terminal command while preserving the
  existing Klondike command.
- [ ] Add focus navigation for tableau columns, free cells, and foundations.
- [ ] Support keyboard selection, movement, undo, restart, help, and quit.
- [ ] Render all cards face-up with clear column, free-cell, and foundation
  labels.
- [ ] Show legal move context, selected cards, move capacity, and status text.
- [ ] Preserve ASCII readability when color or reverse video is unavailable.
- [ ] Reuse compact-layout, resize, minimum-size, and redraw behavior from the
  existing terminal UI patterns.

## Self-voicing and accessibility

- [ ] Reuse the command-line self-voicing option and speech backend.
- [ ] Announce focus changes with the focused pile and visible cards.
- [ ] Announce selections, valid moves, invalid moves, undo, restart, deals,
  available actions, and win/loss states.
- [ ] Describe free-cell occupancy, foundation progress, and movable-sequence
  capacity concisely.
- [ ] Keep spoken announcements synchronized with fixed status-area text.
- [ ] Add an accessible help screen describing FreeCell-specific controls.

## Testing

- [ ] Add deterministic setup tests for the standard deal distribution.
- [ ] Test tableau, free-cell, foundation, and empty-column move validation.
- [ ] Test sequence-capacity calculations across free-cell and empty-column
  combinations.
- [ ] Test that invalid moves do not mutate piles, foundations, or undo state.
- [ ] Test successful moves, undo, restart, and win detection.
- [ ] Test the public package without requiring a terminal or `tcell.Screen`.
- [ ] Add simulation-screen tests for focus, selection, labels, compact layouts,
  resize handling, redraw clearing, and status text.
- [ ] Add self-voicing tests for card descriptions, action announcements,
  disabled speech, and backend failures.
- [ ] Add command-level integration coverage for the terminal/package boundary.

## Documentation and delivery

- [ ] Document FreeCell controls, command-line usage, variants if added, and
  deterministic test setup.
- [ ] Document the FreeCell package API and rule assumptions.
- [ ] Update the README with build, run, terminal-size, and self-voicing
  instructions.
- [ ] Add a changelog entry describing the new game.
- [ ] Add CI coverage for formatting, tests, vet, and builds.
- [ ] Run `gofmt -l generic solitaire`, `go test ./...`, `go vet ./...`,
  `go build ./...`, and `git diff --check`.
