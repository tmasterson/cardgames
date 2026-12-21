<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Changelog

## 2026-12-21

- Added compact terminal layouts for screens as small as 40x21 while
  preserving a clear minimum-size error and the standard 80x25 layout.
- Kept focus indicators within the visible tableau when compact layouts reduce
  the available card rows.
- Added an importable Klondike game engine with injectable rules for move
  validation, dealing, foundation automation, pass handling, and win detection.
- Updated the terminal command to delegate game state transitions to the
  reusable engine and added headless engine tests.
- Added optional self-voicing with `-voice` and configurable speech commands,
  including explicit unavailable-backend and runtime-failure reporting.
- Fixed gameplay input handling so self-voicing announces cursor movement and
  other status changes while the game is running.
- Self-voicing now reads the visible face-up cards in the focused pile using
  spoken rank and suit names.
- Consolidated the refactor roadmap and refactor plan into `.github/refactor.md`.
- Added roadmap items for self-voicing and the future injectable-rules and
  importable-game-package architecture.

## 2026-12-20

- Refactored Klondike game state, input handling, rendering, and rules into
  testable components.
- Added automatic movement of available cards to foundation piles with `M`
  ([#5](https://github.com/tmasterson/cardgames/issues/5)).
- Moved move validation into the Klondike game package and added reusable pile
  move operations ([#6](https://github.com/tmasterson/cardgames/issues/6)).
- Added comprehensive game, pile, and UI tests.
- Updated the project to Go 1.24 with CI checks and Linux release archives for
  `amd64` and `arm64`.
- Extracted reusable ordered-card operations into `generic.Stack` and updated
  solitaire piles to preserve face-up-card invariants.
- Added keyboard focus and selection state, textual pile labels and status
  messages, accessible movement controls, quit confirmation, restart handling,
  and simulation-screen coverage for the terminal UI.
- Added a refactor roadmap documenting the remaining UI and validation work.
- Extracted reusable terminal rendering, card display, box drawing, and focus
  state helpers into the `terminalui` package.
- Added deterministic headless Klondike tests covering setup, dealing, waste
  passes, move validation, automatic foundation moves, win detection, input
  actions, and terminal end screens.
- Expanded Klondike coverage for focus navigation, keyboard actions, rendering
  states, small-screen handling, and move-validation edge cases.
- Documented all Go functions with comments describing their purpose, inputs,
  and return values.
