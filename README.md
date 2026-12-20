# Rattle TUI

A small Snake game for the terminal on macOS and Linux, written in Rust with
[ratatui](https://ratatui.rs) and crossterm.

The name is a nod to ratatui, with a rattle because this one is a snake.

## Requirements

- macOS or Linux
- A terminal with ANSI color support and box-drawing characters
- Rust 1.88 or newer to build
- [`just`](https://github.com/casey/just) command runner to drive the build

## Run

```sh
just run
```

Run `just` with no arguments to list all available recipes. For a quicker
edit–build–run cycle during development, `just run-debug` skips the release
optimizations.

To build a standalone release binary:

```sh
just build
./target/release/rattle-tui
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

The game uses a single-threaded poll loop: no threads or async runtime are
needed. The app keeps one reschedulable tick deadline, and the loop polls
crossterm for input and resize events until that deadline. Pausing clears the
deadline and resuming schedules a fresh one, so there is no stale timer to
guard against. Terminal setup and cleanup, including panic handling and
`SIGINT`/`SIGTERM`/`SIGHUP` exits, are handled by ratatui, crossterm, and
signal-hook.

```text
src/main.rs     Terminal setup, event loop, signal handling, cleanup
src/game.rs     Rules: movement, growth, collisions, food, speed
src/app.rs      Input/tick state machine with one reschedulable deadline
src/input.rs    Crossterm key mapping
src/ui.rs       ratatui layout and rendering
```

Game logic is independent of the terminal and takes an injectable random
source, so food placement and every state transition can be tested
deterministically. Rendering is tested against ratatui's `TestBackend` for
layout, styling, resize notices, and state messages.

## Development

```sh
just check
```

`just check` runs the formatting check, clippy, and the test suite. Use
`just fmt` to fix formatting in place, and `just clean` to remove build
artifacts.

The test suite covers game rules, speed selection and acceleration, key
mapping, tick deadline scheduling, resize behavior, and rendered layout.

## License

MIT. See [LICENSE](LICENSE).
