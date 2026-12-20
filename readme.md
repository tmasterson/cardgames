<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Cardgames

A collection of solitaire card games written in Go for the terminal. The
current game is Klondike, implemented with the `tcell` screen library.

## Requirements

- Go 1.24 or newer
- A terminal at least 80 columns by 25 rows

## Run Klondike

```sh
go run ./solitaire/klondike -v 3
```

The `-v` option selects the waste-deal variant:

- `-v 1`: deal one card from the deck
- `-v 3`: deal three cards from the deck

During play, select tableau piles with `A` through `G`, select the waste with
`W`, and enter a number to move that many cards. Press `Enter` to complete a
move to the selected pile, `M` to move all currently available cards to their
foundations, `Space` to deal the next waste group, and `Q` to quit.

## Development

Build, test, and validate the project with:

```sh
go build ./...
go test ./...
go vet ./...
test -z "$(gofmt -l generic solitaire)"
```

The `generic` package provides cards and decks. The `solitaire` package
provides reusable piles and move operations, including face-up-card
invariant handling. Klondike game state and variant rules are separated from
the terminal rendering and input code in `solitaire/klondike`.

Continuous integration runs formatting, tests, vet, and builds for pushes and
pull requests.

This project is licensed under the GNU General Public License version 3. See [LICENSE](LICENSE).
