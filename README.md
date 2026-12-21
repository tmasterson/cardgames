<!-- Copyright (C) 2026 Tom Masterson -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Cardgames

This repository contains a terminal-based Klondike solitaire game.

## Prerequisites

### Running a release

Prebuilt releases are provided for 64-bit Linux on `amd64` and `arm64`.
You need:

- A Linux system with a terminal emulator
- A terminal at least 40 columns by 21 rows
- `curl` or `wget` to download the archive
- `tar` to extract the archive

Go is **not** required when using a prebuilt release.

### Building from source

To build from source, install Go 1.24 or newer:

- [Install Go from the official instructions](https://go.dev/doc/install)
- On Debian or Ubuntu, install the distribution package with:
  `sudo apt update && sudo apt install golang`

The project also requires Git to clone the repository. Install it with
`sudo apt install git` on Debian or Ubuntu, or use your operating system's
package manager.

## Install the latest release

1. Download the archive for your CPU architecture from the
   [latest GitHub release](https://github.com/tmasterson/cardgames/releases/latest).
   Choose:
   - `klondike-<version>-linux-amd64.tar.gz` for Intel or AMD 64-bit Linux
   - `klondike-<version>-linux-arm64.tar.gz` for ARM 64-bit Linux
2. Extract the archive:

   ```sh
   tar -xzf klondike-<version>-linux-<architecture>.tar.gz
   ```

3. Install the executable in a directory on your `PATH`. For a per-user
   installation:

   ```sh
   mkdir -p "$HOME/.local/bin"
   install -m 755 klondike "$HOME/.local/bin/klondike"
   ```

   If `~/.local/bin` is not already on your `PATH`, add this line to
   `~/.profile`, then start a new login session:

   ```sh
   export PATH="$HOME/.local/bin:$PATH"
   ```

4. Start the game:

   ```sh
   klondike
   ```

The `-v` option selects the waste-deal variant: `-v 1` deals one card at a
time, while `-v 3` deals three cards at a time (the default).

Use `-voice` to enable self-voicing through the `espeak` command. The speech
command must be installed and available on `PATH`; use `-voice-command` to
select another compatible command. If the command is unavailable or fails,
the game reports the problem and remains playable without speech:

```sh
klondike -voice
klondike -voice -voice-command say
```

During play, select tableau piles with `A` through `G`, select the waste with
`W`, and enter a number to move that many cards. Press `Enter` to complete a
move to the selected pile, `M` to move available cards to their foundations,
`Space` to deal the next waste group, and `Q` to quit.

## Build and run from source

```sh
git clone https://github.com/tmasterson/cardgames.git
cd cardgames
go run ./solitaire/klondike -v 3
```

To build an executable instead:

```sh
go build -o klondike ./solitaire/klondike
./klondike
```

## Development

Run the project checks with:

```sh
go build ./...
go test ./...
go vet ./...
test -z "$(gofmt -l generic solitaire)"
```

The `generic` package provides cards and decks. The `solitaire` package
provides reusable piles and move operations. Klondike game state and rules are
separated from terminal rendering and input handling in
`solitaire/klondike`.

Continuous integration runs formatting, tests, vet, and builds for pushes and
pull requests.

## License

This project is licensed under the GNU General Public License version 3. See
[LICENSE](LICENSE).
