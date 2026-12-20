<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Changelog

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
