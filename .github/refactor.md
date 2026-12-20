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

- [ ] Separate terminal focus/selection state from game state.
- [ ] Keep input translation, rendering, and game-rule application in separate layers.
- [ ] Preserve existing keyboard shortcuts while introducing the new navigation model.

### Focus and selection

- [ ] Add keyboard focus navigation with arrows and `hjkl`.
- [ ] Use `Enter` to select or move and `Esc` to clear a selection.
- [ ] Add stable textual labels for waste, tableau piles, and foundations.
- [ ] Add ASCII/text markers for focus and selection; do not rely on color or reverse video.
- [ ] Report focused pile, selected pile, selected cards, and the next valid action in a fixed status area.
- [ ] Report successful moves and invalid moves as text messages.
- [ ] Keep status text compact and stable for braille displays and screen readers.

### Rendering

- [ ] Render face-down cards with visible card-back placeholders.
- [ ] Offset tableau cards so hidden and face-up cards remain distinguishable.
- [ ] Highlight selected cards using text markers, styles, and status text.
- [ ] Redraw the complete frame from current state.
- [ ] Clear card regions before drawing to prevent stale cards.
- [ ] Separate board, status, and help rendering.

### Terminal behavior

- [ ] Add suit colors and distinct styles for focus, selection, errors, and status.
- [ ] Treat colors, borders, and reverse video as supplemental cues only.
- [ ] Preserve readable ASCII behavior without color support.
- [ ] Recompute layout on terminal resize events.
- [ ] Provide compact layouts where possible while retaining a clear minimum-size error.
- [ ] Add in-terminal quit confirmation, restart, and win/loss screens.

## UI validation

- [ ] Test focus and selection status text with simulation screens.
- [ ] Test textual markers independently of color and cursor styling.
- [ ] Test face-down card rendering and tableau offsets.
- [ ] Test invalid-move and successful-move messages.
- [ ] Test redraw clearing after moves.
- [ ] Test resize handling and minimum-size behavior.
- [ ] Run `gofmt -l generic solitaire`.
- [ ] Run `go test ./...`.
- [ ] Run `go vet ./...`.
- [ ] Run `go build ./...`.
