//! Terminal rendering for the game using ratatui.

use std::collections::HashSet;

use ratatui::buffer::Buffer;
use ratatui::layout::Rect;
use ratatui::style::{Color, Modifier, Style};
use ratatui::symbols::border;
use ratatui::text::{Line, Span};
use ratatui::widgets::{Block, Widget};
use ratatui::Frame;

use crate::game::{Game, Point, State};

pub const TITLE: &str = " SNAKE";

pub const READY_FOOTER: &str = "Arrows / WASD to start  |  Tab: speed  |  q: quit";
pub const PLAYING_FOOTER: &str = "p: pause  r: restart  Tab: speed  |  q: quit";
pub const PAUSED_FOOTER: &str = "PAUSED - press p or space to resume  |  Tab: speed";
pub const WIN_FOOTER: &str = "You win! r: restart  Tab: speed  q: quit";
pub const LOST_FOOTER: &str = "Game over! r: restart  Tab: speed  q: quit";

const TITLE_STYLE: Style = Style::new()
    .fg(Color::LightGreen)
    .add_modifier(Modifier::BOLD);
const SPEED_STYLE: Style = Style::new().fg(Color::Cyan);
const SCORE_STYLE: Style = Style::new().add_modifier(Modifier::BOLD);
const BORDER_STYLE: Style = Style::new().fg(Color::DarkGray);
const HEAD_STYLE: Style = Style::new()
    .fg(Color::LightGreen)
    .add_modifier(Modifier::BOLD);
const BODY_STYLE: Style = Style::new().fg(Color::Green);
const FOOD_STYLE: Style = Style::new()
    .fg(Color::LightRed)
    .add_modifier(Modifier::BOLD);

/// Minimum area needed to draw a game's board, header, and footer.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct RequiredSize {
    pub width: u16,
    pub height: u16,
}

/// Minimum terminal size for the current game and state, accounting for the
/// board, the header, and the widest footer message.
pub fn required_size(game: &Game) -> RequiredSize {
    let board_width = game.width() * 2 + 2;
    let board_height = game.height() + 4;

    let speed = format!("  Speed: {}", game.speed());
    let score = format!("Score: {} ", game.score());
    let header_width = TITLE.len() + speed.len() + 1 + score.len();
    let footer_width = footer_text(game.state()).len();

    let width = board_width.max(header_width).max(footer_width);
    RequiredSize {
        width: u16::try_from(width).unwrap_or(u16::MAX),
        height: u16::try_from(board_height).unwrap_or(u16::MAX),
    }
}

pub fn footer_text(state: State) -> &'static str {
    match state {
        State::Ready => READY_FOOTER,
        State::Playing => PLAYING_FOOTER,
        State::Paused => PAUSED_FOOTER,
        State::Won => WIN_FOOTER,
        State::Lost => LOST_FOOTER,
    }
}

pub fn footer_style(state: State) -> Style {
    match state {
        State::Ready => Style::new().fg(Color::Cyan),
        State::Playing => Style::new().fg(Color::DarkGray),
        State::Paused => Style::new()
            .fg(Color::LightYellow)
            .add_modifier(Modifier::BOLD),
        State::Won => Style::new()
            .fg(Color::LightGreen)
            .add_modifier(Modifier::BOLD),
        State::Lost => Style::new()
            .fg(Color::LightRed)
            .add_modifier(Modifier::BOLD),
    }
}

/// Draws a complete frame for `game` into the frame's terminal area.
///
/// The view is centered when the terminal has extra space. If the terminal is
/// too small for the board and interface, a centered resize notice is shown
/// instead of clipping the board.
pub fn draw(frame: &mut Frame, game: &Game) {
    let area = frame.area();
    let required = required_size(game);
    let buffer = frame.buffer_mut();

    if area.width < required.width || area.height < required.height {
        draw_too_small(buffer, area, required);
        return;
    }

    let content = Rect {
        x: area.x + (area.width - required.width) / 2,
        y: area.y + (area.height - required.height) / 2,
        width: required.width,
        height: required.height,
    };

    draw_header(buffer, content, game);
    draw_board(buffer, content, game);
    draw_footer(buffer, content, game);
}

fn header_line(game: &Game, width: u16) -> Line<'static> {
    let speed = format!("  Speed: {}", game.speed());
    let score = format!("Score: {} ", game.score());
    let used = TITLE.len() + speed.len() + score.len();
    let gap = (width as usize).saturating_sub(used).max(1);

    Line::from(vec![
        Span::styled(TITLE, TITLE_STYLE),
        Span::styled(speed, SPEED_STYLE),
        Span::raw(" ".repeat(gap)),
        Span::styled(score, SCORE_STYLE),
    ])
}

fn draw_header(buffer: &mut Buffer, content: Rect, game: &Game) {
    let line = header_line(game, content.width);
    buffer.set_line(content.x, content.y, &line, content.width);
}

fn draw_board(buffer: &mut Buffer, content: Rect, game: &Game) {
    let board_width = u16::try_from(game.width() * 2 + 2).expect("board fits in terminal");
    let board_height = u16::try_from(game.height() + 2).expect("board fits in terminal");
    let board_area = Rect {
        x: content.x + (content.width - board_width) / 2,
        y: content.y + 1,
        width: board_width,
        height: board_height,
    };

    let block = Block::bordered()
        .border_set(border::ROUNDED)
        .border_style(BORDER_STYLE);
    let inner = block.inner(board_area);
    block.render(board_area, buffer);

    let head = game.snake().front().copied();
    let food = game.food();
    let body: HashSet<Point> = game.snake().iter().skip(1).copied().collect();

    for y in 0..game.height() {
        for x in 0..game.width() {
            let point = Point::new(x as i32, y as i32);
            let (glyph, style) = if head == Some(point) {
                ('@', HEAD_STYLE)
            } else if food == Some(point) {
                ('*', FOOD_STYLE)
            } else if body.contains(&point) {
                ('o', BODY_STYLE)
            } else {
                continue;
            };

            let cell_x = inner.x + (x as u16) * 2;
            let cell_y = inner.y + (y as u16);
            if let Some(cell) = buffer.cell_mut((cell_x, cell_y)) {
                cell.set_char(glyph).set_style(style);
            }
        }
    }
}

fn draw_footer(buffer: &mut Buffer, content: Rect, game: &Game) {
    let text = footer_text(game.state());
    let text_width = text.len() as u16;
    let x = content.x + content.width.saturating_sub(text_width) / 2;
    let y = content.y + content.height - 1;
    buffer.set_stringn(
        x,
        y,
        text,
        content.width as usize,
        footer_style(game.state()),
    );
}

fn draw_too_small(buffer: &mut Buffer, area: Rect, required: RequiredSize) {
    if area.width == 0 || area.height == 0 {
        return;
    }

    let lines = [
        "Terminal too small".to_string(),
        format!(
            "Need {} x {}, have {} x {}",
            required.width, required.height, area.width, area.height
        ),
        "Resize, or press q to quit".to_string(),
    ];

    let top = (usize::from(area.height).saturating_sub(lines.len())) / 2;
    for (i, line) in lines.iter().enumerate() {
        let row = top + i;
        if row >= usize::from(area.height) {
            break;
        }
        let clipped: String = line.chars().take(usize::from(area.width)).collect();
        let width = clipped.chars().count();
        let left = (usize::from(area.width) - width) / 2;
        let x = area.x + left as u16;
        let y = area.y + row as u16;
        buffer.set_string(x, y, clipped, Style::new());
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::app::App;
    use crate::game::{Direction, Speed, DEFAULT_HEIGHT, DEFAULT_WIDTH};
    use crate::input::Key;
    use ratatui::backend::TestBackend;
    use ratatui::Terminal;
    use std::time::{Duration, Instant};

    /// Width and height needed by the default 30 x 18 board and its interface.
    const MIN_TERMINAL_WIDTH: u16 = 62;
    const MIN_TERMINAL_HEIGHT: u16 = 22;

    fn zero_rng(_: usize) -> usize {
        0
    }

    fn new_game(width: usize, height: usize) -> Game {
        Game::with_rng(width, height, zero_rng)
    }

    fn render(game: &Game, width: u16, height: u16) -> Buffer {
        let backend = TestBackend::new(width, height);
        let mut terminal = Terminal::new(backend).expect("test terminal");
        terminal
            .draw(|frame| draw(frame, game))
            .expect("draw succeeds")
            .buffer
            .clone()
    }

    fn row_text(buffer: &Buffer, y: u16) -> String {
        (0..buffer.area.width)
            .map(|x| buffer[(x, y)].symbol())
            .collect()
    }

    fn all_text(buffer: &Buffer) -> String {
        (0..buffer.area.height)
            .map(|y| row_text(buffer, y))
            .collect::<Vec<_>>()
            .join("\n")
    }

    fn content_slice(buffer: &Buffer, y: u16, x: u16, width: u16) -> String {
        (x..x + width)
            .map(|col| buffer[(col, y)].symbol())
            .collect()
    }

    fn default_app() -> App {
        App::new(new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT))
    }

    #[test]
    fn ready_layout_is_centered_on_screen() {
        let game = new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT);
        let buffer = render(&game, 100, 30);

        assert_eq!(buffer.area, Rect::new(0, 0, 100, 30));
        assert_eq!((MIN_TERMINAL_WIDTH, MIN_TERMINAL_HEIGHT), (62, 22));

        let top = (30 - MIN_TERMINAL_HEIGHT) / 2;
        let left = (100 - MIN_TERMINAL_WIDTH) / 2;
        assert_eq!((top, left), (4, 19));

        for y in 0..30 {
            let text = row_text(&buffer, y);
            assert_eq!(text.chars().count(), 100);
            if y < top || y >= top + MIN_TERMINAL_HEIGHT {
                assert_eq!(text, " ".repeat(100), "padding row {y}");
                continue;
            }
            assert!(
                text.starts_with(&" ".repeat(left as usize)),
                "content row {y} lacks left padding"
            );
        }

        let header = content_slice(&buffer, top, left, MIN_TERMINAL_WIDTH);
        assert!(header.starts_with(" SNAKE"), "header: {header:?}");
        assert!(header.contains("Speed: Medium"), "header: {header:?}");
        assert!(header.ends_with("Score: 0 "), "header: {header:?}");

        // Header styling: title, speed, score.
        let title_cell = &buffer[(left, top)];
        assert_eq!(title_cell.fg, Color::LightGreen);
        assert!(title_cell.modifier.contains(Modifier::BOLD));
        let speed_start = left + TITLE.len() as u16;
        assert_eq!(buffer[(speed_start, top)].fg, Color::Cyan);
        let score_start = left + MIN_TERMINAL_WIDTH - 9;
        assert_eq!(buffer[(score_start, top)].fg, Color::Reset);
        assert!(buffer[(score_start, top)].modifier.contains(Modifier::BOLD));

        let border = "╭".to_string() + &"─".repeat(DEFAULT_WIDTH * 2) + "╮";
        let board_top = content_slice(&buffer, top + 1, left, MIN_TERMINAL_WIDTH);
        assert_eq!(board_top, border);
        assert_eq!(buffer[(left, top + 1)].fg, Color::DarkGray);

        let footer = content_slice(
            &buffer,
            top + MIN_TERMINAL_HEIGHT - 1,
            left,
            MIN_TERMINAL_WIDTH,
        );
        assert!(footer.contains("Arrows / WASD to start"));
        assert!(footer.contains("Tab: speed"));
        assert!(footer.contains("q: quit"));
        let footer_text_start = left + ((MIN_TERMINAL_WIDTH - READY_FOOTER.len() as u16) / 2);
        assert_eq!(
            buffer[(footer_text_start, top + MIN_TERMINAL_HEIGHT - 1)].fg,
            Color::Cyan
        );
    }

    #[test]
    fn fits_exact_minimum_terminal() {
        let game = new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT);
        let buffer = render(&game, MIN_TERMINAL_WIDTH, MIN_TERMINAL_HEIGHT);

        assert_eq!(
            buffer.area,
            Rect::new(0, 0, MIN_TERMINAL_WIDTH, MIN_TERMINAL_HEIGHT)
        );
        for y in 0..MIN_TERMINAL_HEIGHT {
            assert_eq!(
                row_text(&buffer, y).chars().count(),
                usize::from(MIN_TERMINAL_WIDTH)
            );
        }
        assert!(row_text(&buffer, 0).starts_with(" SNAKE"));
        assert!(row_text(&buffer, 0).ends_with("Score: 0 "));
        assert!(row_text(&buffer, 1).starts_with("╭"));
        assert!(row_text(&buffer, MIN_TERMINAL_HEIGHT - 1).contains("Arrows / WASD to start"));
    }

    #[test]
    fn shows_selected_speed() {
        let t0 = Instant::now();
        let mut app = default_app();
        for want in ["Fast", "Slow", "Medium"] {
            let outcome = app.handle_key(Key::Speed, t0);
            assert!(outcome.redraw);
            let buffer = render(app.game(), MIN_TERMINAL_WIDTH, MIN_TERMINAL_HEIGHT);
            let text = all_text(&buffer);
            let expected = format!("Speed: {want}");
            assert!(text.contains(&expected), "missing {expected}:\n{text}");
            for y in 0..MIN_TERMINAL_HEIGHT {
                assert_eq!(
                    row_text(&buffer, y).chars().count(),
                    usize::from(MIN_TERMINAL_WIDTH)
                );
            }
        }
    }

    #[test]
    fn maps_snake_and_food_to_cells() {
        let game = new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT);
        let buffer = render(&game, 80, 24);
        let top = (24 - MIN_TERMINAL_HEIGHT) / 2;
        let left = (80 - MIN_TERMINAL_WIDTH) / 2;
        assert_eq!((top, left), (1, 9));

        let board_start_y = top + 2;
        let board_start_x = left + 1;

        let food_row = row_text(&buffer, board_start_y);
        assert!(food_row.contains("│* "), "food row: {food_row:?}");
        assert!(!food_row.contains('@'));
        assert!(!food_row.contains('o'));
        assert_eq!(buffer[(board_start_x, board_start_y)].fg, Color::LightRed);
        assert!(buffer[(board_start_x, board_start_y)]
            .modifier
            .contains(Modifier::BOLD));

        // Head is at (15, 9), with body segments at x=14 and x=13.
        let head_row_y = board_start_y + 9;
        let head_row = row_text(&buffer, head_row_y);
        let want = format!("│{}o o @ ", "  ".repeat(13));
        assert!(head_row.contains(&want), "head row: {head_row:?}");
        assert!(!head_row.contains('*'));

        let head_x = board_start_x + 15 * 2;
        let body_x = board_start_x + 14 * 2;
        assert_eq!(buffer[(head_x, head_row_y)].symbol(), "@");
        assert_eq!(buffer[(head_x, head_row_y)].fg, Color::LightGreen);
        assert!(buffer[(head_x, head_row_y)]
            .modifier
            .contains(Modifier::BOLD));
        assert_eq!(buffer[(body_x, head_row_y)].symbol(), "o");
        assert_eq!(buffer[(body_x, head_row_y)].fg, Color::Green);

        // The cell pair uses two columns: glyph followed by a blank.
        assert_eq!(buffer[(head_x + 1, head_row_y)].symbol(), " ");
    }

    #[test]
    fn state_messages() {
        let t0 = Instant::now();
        let mut app = default_app();

        let ready = render(app.game(), 80, 24);
        assert!(all_text(&ready).contains("Arrows / WASD to start"));

        let start = app.handle_key(Key::Up, t0);
        assert!(start.redraw);
        let playing = render(app.game(), 80, 24);
        let text = all_text(&playing);
        assert!(text.contains("p: pause"));
        assert!(text.contains("r: restart"));

        let pause = app.handle_key(Key::Pause, t0);
        assert!(pause.redraw);
        let paused = render(app.game(), 80, 24);
        assert!(all_text(&paused).contains("PAUSED - press p or space to resume"));

        app.handle_key(Key::Pause, t0);
        let mut now = t0;
        let mut steps = 0;
        while app.game().state() == State::Playing && steps < 20 {
            let wait = app
                .poll_timeout(now)
                .expect("playing game should have a deadline");
            now += wait;
            assert!(app.on_tick(now));
            steps += 1;
        }
        assert_eq!(app.game().state(), State::Lost);
        assert_eq!(app.poll_timeout(now), None);
        let lost = render(app.game(), 80, 24);
        let lost_text = all_text(&lost);
        assert!(lost_text.contains("Game over! r: restart  Tab: speed  q: quit"));
        let last_row = MIN_TERMINAL_HEIGHT - 1 + ((24 - MIN_TERMINAL_HEIGHT) / 2);
        let footer_x =
            (80 - MIN_TERMINAL_WIDTH) / 2 + (MIN_TERMINAL_WIDTH - LOST_FOOTER.len() as u16) / 2;
        assert_eq!(buffer_fg_at(&lost, footer_x, last_row), Color::LightRed);
        assert!(lost[(footer_x, last_row)].modifier.contains(Modifier::BOLD));

        app.handle_key(Key::Restart, now);
        let restarted = render(app.game(), 80, 24);
        assert!(all_text(&restarted).contains("Arrows / WASD to start"));
    }

    fn buffer_fg_at(buffer: &Buffer, x: u16, y: u16) -> Color {
        buffer[(x, y)].fg
    }

    #[test]
    fn win_message() {
        let t0 = Instant::now();
        let mut app = App::new(new_game(4, 1));
        app.handle_key(Key::Right, t0);
        assert!(app.on_tick(t0 + Duration::from_millis(150)));
        assert_eq!(app.game().state(), State::Won);
        assert_eq!(app.poll_timeout(t0 + Duration::from_millis(150)), None);

        let buffer = render(app.game(), 60, 10);
        assert_eq!(buffer.area, Rect::new(0, 0, 60, 10));
        let text = all_text(&buffer);
        assert!(text.contains("You win! r: restart  Tab: speed  q: quit"));
        assert!(!text.contains("Game over!"));
        for y in 0..10 {
            assert_eq!(row_text(&buffer, y).chars().count(), 60);
        }
        let top = (10 - 5) / 2;
        let left = (60 - WIN_FOOTER.len() as u16) / 2;
        let footer_cell = &buffer[(left, top + 4)];
        assert_eq!(footer_cell.fg, Color::LightGreen);
        assert!(footer_cell.modifier.contains(Modifier::BOLD));
    }

    #[test]
    fn footer_texts_and_styles() {
        let cases = [
            (
                State::Ready,
                "Arrows / WASD to start  |  Tab: speed  |  q: quit",
                Color::Cyan,
                false,
            ),
            (
                State::Playing,
                "p: pause  r: restart  Tab: speed  |  q: quit",
                Color::DarkGray,
                false,
            ),
            (
                State::Paused,
                "PAUSED - press p or space to resume  |  Tab: speed",
                Color::LightYellow,
                true,
            ),
            (
                State::Lost,
                "Game over! r: restart  Tab: speed  q: quit",
                Color::LightRed,
                true,
            ),
            (
                State::Won,
                "You win! r: restart  Tab: speed  q: quit",
                Color::LightGreen,
                true,
            ),
        ];

        for (state, want_text, want_fg, want_bold) in cases {
            assert_eq!(footer_text(state), want_text, "state {state}");
            assert!(
                want_text.len() <= usize::from(MIN_TERMINAL_WIDTH),
                "footer too wide for state {state}"
            );
            let style = footer_style(state);
            assert_eq!(style.fg, Some(want_fg), "state {state}");
            assert_eq!(
                style.add_modifier.contains(Modifier::BOLD),
                want_bold,
                "state {state}"
            );
        }
    }

    #[test]
    fn too_small_notice() {
        let game = new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT);

        let buffer = render(&game, 40, 10);
        assert_eq!(buffer.area, Rect::new(0, 0, 40, 10));
        let text = all_text(&buffer);
        for want in [
            "Terminal too small",
            "Need 62 x 22, have 40 x 10",
            "Resize, or press q to quit",
        ] {
            assert!(text.contains(want), "missing {want:?}:\n{text}");
        }
        for y in 0..10 {
            assert_eq!(row_text(&buffer, y).chars().count(), 40);
        }
        for y in [0, 1, 2, 6, 7, 8, 9] {
            assert_eq!(row_text(&buffer, y), " ".repeat(40), "row {y}");
        }
        assert_eq!(row_text(&buffer, 3).trim(), "Terminal too small");
        assert_eq!(row_text(&buffer, 4).trim(), "Need 62 x 22, have 40 x 10");
        assert_eq!(row_text(&buffer, 5).trim(), "Resize, or press q to quit");

        for (width, height) in [(61, 22), (62, 21), (20, 5), (1, 1)] {
            let small = render(&game, width, height);
            assert_eq!(small.area, Rect::new(0, 0, width, height));
            for y in 0..height {
                assert_eq!(row_text(&small, y).chars().count(), usize::from(width));
            }
            if width >= 18 && height >= 5 {
                assert!(
                    all_text(&small).contains("Terminal too small"),
                    "{width}x{height}"
                );
            }
        }

        assert_eq!(row_text(&render(&game, 1, 1), 0), "T");

        let tiny = render(&game, 12, 2);
        assert_eq!(tiny.area, Rect::new(0, 0, 12, 2));
        assert_eq!(row_text(&tiny, 0).trim_end(), "Terminal too");
        assert_eq!(row_text(&tiny, 1).trim_end(), "Need 62 x 22");

        // Degenerate zero dimensions must not panic.
        let zero_width = render(&game, 0, 5);
        assert_eq!(zero_width.area, Rect::new(0, 0, 0, 5));
        let zero_height = render(&game, 80, 0);
        assert_eq!(zero_height.area, Rect::new(0, 0, 80, 0));
    }

    #[test]
    fn works_for_other_board_sizes() {
        let game = new_game(4, 1);
        let required = required_size(&game);
        assert_eq!(
            (required.width, required.height),
            (49, 5),
            "required size for 4x1 ready board"
        );

        let buffer = render(&game, 60, 8);
        assert_eq!(buffer.area, Rect::new(0, 0, 60, 8));
        for y in 0..8 {
            assert_eq!(row_text(&buffer, y).chars().count(), 60);
            if y == 0 || y >= 6 {
                assert_eq!(row_text(&buffer, y), " ".repeat(60), "row {y}");
            }
        }
        let header = row_text(&buffer, 1);
        assert!(header.starts_with("      SNAKE"), "header: {header:?}");
        let top_border = row_text(&buffer, 2);
        assert!(top_border.contains('╭') && top_border.contains('╮'));
        assert!(all_text(&buffer).contains('@'));

        // Content starts at x=5; the 10-column board is centered inside 49.
        let board_x = 5 + (49 - 10) / 2;
        assert_eq!(content_slice(&buffer, 2, board_x, 10), "╭────────╮");
        let footer = row_text(&buffer, 5);
        assert!(footer.contains(READY_FOOTER));

        let small = render(&game, 48, 8);
        assert!(all_text(&small).contains("Need 49 x 5, have 48 x 8"));
    }

    #[test]
    fn resizing_shows_notice_and_recovers() {
        let mut game = new_game(DEFAULT_WIDTH, DEFAULT_HEIGHT);
        assert!(game.turn(Direction::Up));
        assert!(game.pause());
        assert_eq!(game.speed(), Speed::Medium);

        let backend = TestBackend::new(40, 10);
        let mut terminal = Terminal::new(backend).expect("test terminal");

        let small = terminal
            .draw(|frame| draw(frame, &game))
            .expect("draw small")
            .buffer
            .clone();
        assert!(all_text(&small).contains("Terminal too small"));

        terminal.backend_mut().resize(100, 30);
        let big = terminal
            .draw(|frame| draw(frame, &game))
            .expect("draw big")
            .buffer
            .clone();
        let text = all_text(&big);
        assert!(text.contains("SNAKE"));
        assert!(text.contains("PAUSED - press p or space to resume"));
        assert!(!text.contains("Terminal too small"));
        assert!(text.contains('@'));

        terminal.backend_mut().resize(40, 10);
        let small_again = terminal
            .draw(|frame| draw(frame, &game))
            .expect("draw small again")
            .buffer
            .clone();
        assert!(all_text(&small_again).contains("Terminal too small"));

        terminal.backend_mut().resize(100, 30);
        let restored = terminal
            .draw(|frame| draw(frame, &game))
            .expect("draw restored")
            .buffer
            .clone();
        let restored_text = all_text(&restored);
        assert!(!restored_text.contains("Terminal too small"));
        assert!(restored_text.contains("PAUSED - press p or space to resume"));
    }
}
