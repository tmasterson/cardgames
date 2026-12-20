<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Refactor roadmap

This document tracks the remaining architecture and terminal UI improvements.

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
- [ ] Provide compact layouts where possible while retaining a clear minimum-size error.
- [x] Add in-terminal quit confirmation, restart, and win/loss screens.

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
