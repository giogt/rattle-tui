# Rattle TUI

A small Snake game for the terminal on macOS and Linux, written in Go with
no third-party dependencies.

The name is a nod to [ratatui](https://ratatui.rs), with a rattle because
this one is a snake.

## Requirements

- macOS or Linux
- A terminal with ANSI color support and box-drawing characters
- Go 1.22 or newer to build

## Run

```sh
go run .
```

To install it into your Go bin directory:

```sh
go install github.com/giogt/rattle-tui@latest
rattle-tui
```

To build a standalone binary:

```sh
go build -o rattle-tui .
./rattle-tui
```

## Controls

| Key | Action |
| --- | --- |
| Arrow keys or `W` `A` `S` `D` | Start the game, then turn |
| `Tab` | Cycle speed: Slow → Medium → Fast |
| `p` or Space | Pause / resume |
| `r` | Restart |
| `q` or `Ctrl+C` | Quit |

The first direction key starts the game. Reversing directly into yourself is
ignored, and up to two turns can be queued for quick corners.

## Gameplay

- Standard board: 30 x 18 cells.
- Each food item is worth 1 point and makes the snake one segment longer.
- Hitting a wall or the snake's body ends the game.
- Filling the entire board with the snake wins the game.

The default speed is Medium. Press `Tab` at any time to cycle through the
levels; the header shows the current selection. A speed change takes effect
immediately, even during play, and is kept when restarting.

Each level starts at its first-move interval. Every 10th food eaten reduces
that interval by 5 ms, down to half the starting interval.

| Speed | First move | Speed-up | Minimum interval |
| --- | --- | --- | --- |
| Slow | 200 ms | −5 ms every 10 food | 100 ms |
| Medium | 150 ms | −5 ms every 10 food | 75 ms |
| Fast | 100 ms | −5 ms every 10 food | 50 ms |

The interface needs a terminal of at least **62 x 22** characters. In a
smaller terminal the game displays a resize notice and recovers automatically
when the window is enlarged again.

## How it works

The project uses only the Go standard library. A small termios wrapper puts
the terminal into raw mode, reads its size, and restores the original settings
on every exit path, including signals. The UI uses the alternate screen and
redraws a complete frame on each change.

```text
main.go                     Entry point
internal/game/game.go       Rules: movement, growth, collisions, food, speed
internal/ui/model.go        Input/tick state machine with stale-tick protection
internal/ui/keys.go         Key and escape-sequence parser
internal/ui/render.go       ANSI layout and rendering
internal/ui/app.go          Event loop, timers, resize handling, cleanup
internal/term/term.go       Raw mode and terminal size via termios ioctls
```

Game logic is independent of the terminal and takes an injectable random
source, so food placement and every state transition can be tested
deterministically. Rendering is also pure: it takes a terminal size and
returns complete screen lines.

## Development

```sh
go test ./...
go vet ./...
```

The test suite covers game rules, speed selection, key parsing, stale timer
generations, resize behavior, and rendered layout. Linux builds can be
checked from macOS with:

```sh
GOOS=linux GOARCH=amd64 go build ./...
GOOS=linux GOARCH=arm64 go build ./...
```

## License

MIT. See [LICENSE](LICENSE).
