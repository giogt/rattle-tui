//! Game rules and state transitions for Snake.
//!
//! This module has no terminal or UI dependencies, so every rule can be
//! tested directly.

use std::collections::VecDeque;
use std::fmt;
use std::time::Duration;

pub const DEFAULT_WIDTH: usize = 30;
pub const DEFAULT_HEIGHT: usize = 18;

const INITIAL_LENGTH: usize = 3;

/// The snake speeds up once for every `FOODS_PER_SPEEDUP` items eaten.
const FOODS_PER_SPEEDUP: u32 = 10;
const SPEEDUP_STEP_MS: u64 = 5;

/// Difficulty level that controls the starting speed and acceleration.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Speed {
    Slow,
    #[default]
    Medium,
    Fast,
}

impl Speed {
    const fn start_interval(self) -> Duration {
        match self {
            Speed::Slow => Duration::from_millis(200),
            Speed::Medium => Duration::from_millis(150),
            Speed::Fast => Duration::from_millis(100),
        }
    }

    /// Returns the next speed in the cycle Slow -> Medium -> Fast -> Slow.
    pub const fn next(self) -> Self {
        match self {
            Speed::Slow => Speed::Medium,
            Speed::Medium => Speed::Fast,
            Speed::Fast => Speed::Slow,
        }
    }
}

impl fmt::Display for Speed {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(match self {
            Speed::Slow => "Slow",
            Speed::Medium => "Medium",
            Speed::Fast => "Fast",
        })
    }
}

/// Current phase of a game.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum State {
    Ready,
    Playing,
    Paused,
    Won,
    Lost,
}

impl fmt::Display for State {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(match self {
            State::Ready => "ready",
            State::Playing => "playing",
            State::Paused => "paused",
            State::Won => "won",
            State::Lost => "game over",
        })
    }
}

/// A cardinal direction on the board.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Direction {
    Up,
    Down,
    Left,
    Right,
}

impl Direction {
    pub const fn opposite(self) -> Self {
        match self {
            Direction::Up => Direction::Down,
            Direction::Down => Direction::Up,
            Direction::Left => Direction::Right,
            Direction::Right => Direction::Left,
        }
    }
}

/// A cell coordinate. `x` grows to the right and `y` grows downward.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub struct Point {
    pub x: i32,
    pub y: i32,
}

impl Point {
    pub const fn new(x: i32, y: i32) -> Self {
        Self { x, y }
    }

    const fn moved(self, direction: Direction) -> Self {
        match direction {
            Direction::Up => Self::new(self.x, self.y - 1),
            Direction::Down => Self::new(self.x, self.y + 1),
            Direction::Left => Self::new(self.x - 1, self.y),
            Direction::Right => Self::new(self.x + 1, self.y),
        }
    }
}

/// All state for one game of Snake.
pub struct Game {
    width: usize,
    height: usize,
    rng: Box<dyn FnMut(usize) -> usize>,

    snake: VecDeque<Point>, // head first, tail last
    direction: Direction,
    turns: VecDeque<Direction>,
    food: Option<Point>,
    score: u32,
    speed: Speed,
    state: State,
}

impl Game {
    /// Creates a game on a `width` by `height` board using a random food source.
    ///
    /// Panics if the board is too small for the starting snake.
    pub fn new(width: usize, height: usize) -> Self {
        Self::with_rng(width, height, |n| fastrand::usize(..n))
    }

    /// Creates a game with an injectable random source, where the closure
    /// receives `n` and must return an index in `0..n`.
    ///
    /// Panics if the board is too small for the starting snake.
    pub fn with_rng<F>(width: usize, height: usize, rng: F) -> Self
    where
        F: FnMut(usize) -> usize + 'static,
    {
        assert!(width > INITIAL_LENGTH, "board width must be at least 4");
        assert!(height >= 1, "board height must be at least 1");

        let mut game = Self {
            width,
            height,
            rng: Box::new(rng),
            snake: VecDeque::new(),
            direction: Direction::Right,
            turns: VecDeque::new(),
            food: None,
            score: 0,
            speed: Speed::default(),
            state: State::Ready,
        };
        game.reset();
        game
    }

    /// Starts a fresh game in the ready state, keeping the board, random
    /// source, and selected speed.
    pub fn reset(&mut self) {
        let y = (self.height / 2) as i32;
        let head_x = (self.width / 2) as i32;
        self.snake = (0..INITIAL_LENGTH)
            .map(|i| Point::new(head_x - i as i32, y))
            .collect();
        self.direction = Direction::Right;
        self.turns.clear();
        self.score = 0;
        self.state = State::Ready;
        self.place_food();
    }

    pub const fn width(&self) -> usize {
        self.width
    }

    pub const fn height(&self) -> usize {
        self.height
    }

    pub const fn state(&self) -> State {
        self.state
    }

    pub const fn score(&self) -> u32 {
        self.score
    }

    pub const fn speed(&self) -> Speed {
        self.speed
    }

    /// Advances to the next speed level and returns it.
    pub fn cycle_speed(&mut self) -> Speed {
        self.speed = self.speed.next();
        self.speed
    }

    /// Returns the snake's segments with the head first.
    pub fn snake(&self) -> &VecDeque<Point> {
        &self.snake
    }

    /// Returns the food position, or `None` when the board is full.
    pub const fn food(&self) -> Option<Point> {
        self.food
    }

    /// Returns how long to wait between moves at the current score and speed.
    ///
    /// The interval drops by 5 ms once for every 10 foods eaten, down to half
    /// the starting interval for the selected speed.
    pub fn tick_interval(&self) -> Duration {
        let start = self.speed.start_interval();
        let steps = self.score / FOODS_PER_SPEEDUP;
        let speedup = Duration::from_millis(u64::from(steps) * SPEEDUP_STEP_MS);
        start.saturating_sub(speedup).max(start / 2)
    }

    /// Requests a change of direction.
    ///
    /// In the ready state this starts the game. Reversals, duplicate turns,
    /// turns beyond the two-slot queue, and inputs while paused or after game
    /// over are ignored. Returns whether the input was accepted.
    pub fn turn(&mut self, direction: Direction) -> bool {
        match self.state {
            State::Ready => {
                if direction == self.direction.opposite() {
                    return false;
                }
                self.direction = direction;
                self.turns.clear();
                self.state = State::Playing;
                true
            }
            State::Playing => {
                let last = self.turns.back().copied().unwrap_or(self.direction);
                if direction == last || direction == last.opposite() || self.turns.len() >= 2 {
                    return false;
                }
                self.turns.push_back(direction);
                true
            }
            _ => false,
        }
    }

    /// Pauses a playing game. Returns whether the state changed.
    pub fn pause(&mut self) -> bool {
        if self.state != State::Playing {
            return false;
        }
        self.state = State::Paused;
        true
    }

    /// Resumes a paused game. Returns whether the state changed.
    pub fn resume(&mut self) -> bool {
        if self.state != State::Paused {
            return false;
        }
        self.state = State::Playing;
        true
    }

    /// Advances the game by one move. Does nothing unless the game is playing.
    pub fn step(&mut self) {
        if self.state != State::Playing {
            return;
        }

        if let Some(turn) = self.turns.pop_front() {
            self.direction = turn;
        }

        let head = *self.snake.front().expect("snake is never empty");
        let next = head.moved(self.direction);
        if next.x < 0 || next.x >= self.width as i32 || next.y < 0 || next.y >= self.height as i32 {
            self.state = State::Lost;
            return;
        }

        let eating = self.food == Some(next);

        // The tail vacates its cell during this step unless the snake is
        // growing, so moving into the current tail cell is legal.
        let check_len = if eating {
            self.snake.len()
        } else {
            self.snake.len().saturating_sub(1)
        };
        if self.snake.iter().take(check_len).any(|&p| p == next) {
            self.state = State::Lost;
            return;
        }

        if eating {
            self.snake.push_front(next);
            self.score += 1;
            self.food = None;
            if self.snake.len() == self.width * self.height {
                self.state = State::Won;
                return;
            }
            self.place_food();
        } else {
            self.snake.push_front(next);
            self.snake.pop_back();
        }
    }

    /// Places food on a uniformly chosen empty cell.
    fn place_food(&mut self) {
        self.food = None;
        let free = self.width * self.height - self.snake.len();
        if free == 0 {
            return;
        }

        let mut target = (self.rng)(free);
        if target >= free {
            target = 0;
        }

        for y in 0..self.height {
            for x in 0..self.width {
                let point = Point::new(x as i32, y as i32);
                if self.snake.contains(&point) {
                    continue;
                }
                if target == 0 {
                    self.food = Some(point);
                    return;
                }
                target -= 1;
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::Cell;
    use std::rc::Rc;

    fn zero_rng(_: usize) -> usize {
        0
    }

    fn new_small_game(width: usize, height: usize) -> Game {
        Game::with_rng(width, height, zero_rng)
    }

    fn points(game: &Game) -> Vec<Point> {
        game.snake().iter().copied().collect()
    }

    #[test]
    fn new_game_defaults() {
        let calls = Rc::new(Cell::new(0usize));
        let last_n = Rc::new(Cell::new(0usize));
        let calls_for_rng = Rc::clone(&calls);
        let last_for_rng = Rc::clone(&last_n);
        let game = Game::with_rng(30, 18, move |n| {
            calls_for_rng.set(calls_for_rng.get() + 1);
            last_for_rng.set(n);
            0
        });

        assert_eq!((game.width(), game.height()), (30, 18));
        assert_eq!(game.state(), State::Ready);
        assert_eq!(game.score(), 0);
        assert_ne!(game.state(), State::Won);
        assert_eq!(game.direction, Direction::Right);
        assert_eq!(game.speed(), Speed::Medium);
        assert_eq!(
            points(&game),
            vec![Point::new(15, 9), Point::new(14, 9), Point::new(13, 9)]
        );
        assert_eq!(game.food(), Some(Point::new(0, 0)));
        assert_eq!(calls.get(), 1);
        assert_eq!(last_n.get(), 30 * 18 - 3);
        assert_eq!(game.tick_interval(), Duration::from_millis(150));
    }

    #[test]
    #[should_panic(expected = "width")]
    fn rejects_narrow_board() {
        let _ = Game::with_rng(3, 5, zero_rng);
    }

    #[test]
    #[should_panic(expected = "width")]
    fn rejects_zero_width_board() {
        let _ = Game::with_rng(0, 5, zero_rng);
    }

    #[test]
    #[should_panic(expected = "height")]
    fn rejects_zero_height_board() {
        let _ = Game::with_rng(10, 0, zero_rng);
    }

    #[test]
    fn turn_starts_from_ready() {
        let mut game = new_small_game(10, 10);
        assert!(!game.turn(Direction::Left));
        assert_eq!(game.state(), State::Ready);

        assert!(game.turn(Direction::Right));
        assert_eq!(game.state(), State::Playing);
        assert_eq!(game.direction, Direction::Right);

        game.reset();
        assert!(game.turn(Direction::Up));
        assert_eq!(game.state(), State::Playing);
        assert_eq!(game.direction, Direction::Up);
    }

    #[test]
    fn direction_opposites() {
        assert_eq!(Direction::Up.opposite(), Direction::Down);
        assert_eq!(Direction::Down.opposite(), Direction::Up);
        assert_eq!(Direction::Left.opposite(), Direction::Right);
        assert_eq!(Direction::Right.opposite(), Direction::Left);
    }

    #[test]
    fn turn_queue_rejects_reversals_duplicates_and_overflow() {
        let mut game = new_small_game(10, 10);
        assert!(game.turn(Direction::Up));
        assert!(!game.turn(Direction::Down), "reversal of current direction");
        assert!(game.turn(Direction::Right), "first queued turn");
        assert!(!game.turn(Direction::Left), "reversal of queued turn");
        assert!(!game.turn(Direction::Right), "duplicate queued turn");
        assert!(game.turn(Direction::Down), "second queued turn");
        assert!(!game.turn(Direction::Left), "beyond two-slot queue");
        assert_eq!(game.turns.len(), 2);

        game.step();
        assert_eq!(game.direction, Direction::Right);
        assert_eq!(game.snake().front(), Some(&Point::new(6, 5)));

        game.step();
        assert_eq!(game.direction, Direction::Down);
        assert_eq!(game.snake().front(), Some(&Point::new(6, 6)));
        assert!(game.turns.is_empty());

        game.step();
        assert_eq!(game.snake().front(), Some(&Point::new(6, 7)));
    }

    #[test]
    fn step_without_turn_continues_straight() {
        let mut game = new_small_game(10, 10);
        assert!(game.turn(Direction::Up));
        game.step();
        game.step();
        assert_eq!(
            points(&game),
            vec![Point::new(5, 3), Point::new(5, 4), Point::new(5, 5)]
        );
    }

    #[test]
    fn eating_grows_snake_and_places_new_food() {
        let mut game = new_small_game(10, 6);
        game.state = State::Playing;
        game.direction = Direction::Right;
        game.turns.clear();
        game.snake = VecDeque::from([Point::new(3, 3), Point::new(2, 3), Point::new(1, 3)]);
        game.food = Some(Point::new(4, 3));
        game.score = 0;

        game.step();

        assert_eq!(game.state(), State::Playing);
        assert_eq!(game.score(), 1);
        assert_eq!(
            points(&game),
            vec![
                Point::new(4, 3),
                Point::new(3, 3),
                Point::new(2, 3),
                Point::new(1, 3),
            ]
        );
        let food = game.food().expect("new food should be placed");
        assert_eq!(food, Point::new(0, 0));
        assert!(!game.snake().contains(&food));
        assert_eq!(game.tick_interval(), Duration::from_millis(150));
    }

    #[test]
    fn wall_collision_ends_game() {
        let mut game = new_small_game(5, 3);
        game.state = State::Playing;
        game.direction = Direction::Right;
        game.snake = VecDeque::from([Point::new(4, 1), Point::new(3, 1), Point::new(2, 1)]);
        game.food = Some(Point::new(0, 0));

        game.step();

        assert_eq!(game.state(), State::Lost);
        assert_ne!(game.state(), State::Won);
        assert_eq!(
            points(&game),
            vec![Point::new(4, 1), Point::new(3, 1), Point::new(2, 1)]
        );

        assert!(!game.turn(Direction::Up));
        game.step();
        assert_eq!(
            points(&game),
            vec![Point::new(4, 1), Point::new(3, 1), Point::new(2, 1)]
        );
    }

    #[test]
    fn self_collision_ends_game() {
        let mut game = new_small_game(6, 6);
        game.state = State::Playing;
        game.direction = Direction::Left;
        game.snake = VecDeque::from([
            Point::new(2, 2),
            Point::new(2, 3),
            Point::new(1, 3),
            Point::new(1, 2),
            Point::new(1, 1),
            Point::new(2, 1),
        ]);
        game.food = Some(Point::new(5, 5));

        game.step();

        assert_eq!(game.state(), State::Lost);
        assert_ne!(game.state(), State::Won);
        assert_eq!(game.snake().front(), Some(&Point::new(2, 2)));
    }

    #[test]
    fn moving_into_vacated_tail_is_allowed() {
        let mut game = new_small_game(6, 6);
        game.state = State::Playing;
        game.direction = Direction::Left;
        game.snake = VecDeque::from([
            Point::new(2, 2),
            Point::new(2, 3),
            Point::new(1, 3),
            Point::new(1, 2),
        ]);
        game.food = Some(Point::new(5, 5));

        game.step();

        assert_eq!(game.state(), State::Playing);
        assert_eq!(
            points(&game),
            vec![
                Point::new(1, 2),
                Point::new(2, 2),
                Point::new(2, 3),
                Point::new(1, 3),
            ]
        );
    }

    #[test]
    fn filling_board_wins() {
        let mut game = new_small_game(4, 1);
        assert_eq!(game.food(), Some(Point::new(3, 0)));
        assert!(game.turn(Direction::Right));

        game.step();

        assert_eq!(game.state(), State::Won);
        assert_eq!(game.score(), 1);
        assert_eq!(game.snake().len(), 4);
        assert_eq!(game.food(), None);
    }

    #[test]
    fn food_placement_uses_random_index_and_skips_snake() {
        let got_n = Rc::new(Cell::new(0usize));
        let got_n_for_rng = Rc::clone(&got_n);
        let game = Game::with_rng(5, 3, move |n| {
            got_n_for_rng.set(n);
            n - 1
        });

        // Initial snake occupies (2,1), (1,1), (0,1). Row-major free cells
        // end at (4,2), so index free-1 selects it.
        assert_eq!(got_n.get(), 5 * 3 - 3);
        assert_eq!(game.food(), Some(Point::new(4, 2)));
    }

    #[test]
    fn pause_resume_and_ignored_inputs() {
        let mut game = new_small_game(10, 10);
        assert!(!game.pause());
        assert!(!game.resume());
        assert!(game.turn(Direction::Up));
        assert!(game.pause());
        assert_eq!(game.state(), State::Paused);
        assert!(!game.pause());

        let before = points(&game);
        game.step();
        assert_eq!(points(&game), before);
        assert!(!game.turn(Direction::Right));
        assert!(game.turns.is_empty());

        assert!(game.resume());
        assert_eq!(game.state(), State::Playing);
        game.step();
        assert_eq!(game.snake().front(), Some(&Point::new(5, 4)));

        game.state = State::Lost;
        assert!(!game.pause());
        assert!(!game.resume());
        assert!(!game.turn(Direction::Left));
    }

    #[test]
    fn reset_restores_initial_state() {
        let mut game = new_small_game(9, 7);
        game.turn(Direction::Up);
        game.step();
        game.turn(Direction::Right);
        game.score = 4;
        game.state = State::Won;

        game.reset();

        assert_eq!(game.state(), State::Ready);
        assert_ne!(game.state(), State::Won);
        assert_eq!(game.score(), 0);
        assert_eq!(game.direction, Direction::Right);
        assert!(game.turns.is_empty());
        assert_eq!(
            points(&game),
            vec![Point::new(4, 3), Point::new(3, 3), Point::new(2, 3)]
        );
        assert_eq!(game.food(), Some(Point::new(0, 0)));
        assert_eq!(game.tick_interval(), Duration::from_millis(150));
    }

    #[test]
    fn tick_interval_speeds_up_every_ten_foods_to_minimum() {
        let mut game = new_small_game(10, 10);
        let cases = [
            (Speed::Slow, 0, 200),
            (Speed::Slow, 9, 200),
            (Speed::Slow, 10, 195),
            (Speed::Slow, 19, 195),
            (Speed::Slow, 20, 190),
            (Speed::Slow, 199, 105),
            (Speed::Slow, 200, 100),
            (Speed::Slow, 500, 100),
            (Speed::Medium, 0, 150),
            (Speed::Medium, 9, 150),
            (Speed::Medium, 10, 145),
            (Speed::Medium, 20, 140),
            (Speed::Medium, 149, 80),
            (Speed::Medium, 150, 75),
            (Speed::Medium, 500, 75),
            (Speed::Fast, 0, 100),
            (Speed::Fast, 9, 100),
            (Speed::Fast, 10, 95),
            (Speed::Fast, 50, 75),
            (Speed::Fast, 90, 55),
            (Speed::Fast, 99, 55),
            (Speed::Fast, 100, 50),
            (Speed::Fast, 500, 50),
        ];
        for (speed, score, want_ms) in cases {
            game.speed = speed;
            game.score = score;
            assert_eq!(
                game.tick_interval(),
                Duration::from_millis(want_ms),
                "{speed} at score {score}"
            );
        }
    }

    #[test]
    fn speed_cycle_and_names() {
        let mut game = new_small_game(10, 10);
        assert_eq!(game.speed(), Speed::Medium);
        assert_eq!(game.cycle_speed().to_string(), "Fast");
        assert_eq!(game.cycle_speed().to_string(), "Slow");
        assert_eq!(game.cycle_speed().to_string(), "Medium");
        assert_eq!(game.speed(), Speed::Medium);

        assert_eq!(Speed::Slow.next(), Speed::Medium);
        assert_eq!(Speed::Medium.next(), Speed::Fast);
        assert_eq!(Speed::Fast.next(), Speed::Slow);
        assert_eq!(Speed::default(), Speed::Medium);
    }

    #[test]
    fn reset_preserves_selected_speed() {
        let mut game = new_small_game(10, 10);
        game.cycle_speed(); // medium -> fast
        assert_eq!(game.speed(), Speed::Fast);

        game.turn(Direction::Up);
        game.step();
        game.score = 3;
        game.reset();

        assert_eq!(game.speed(), Speed::Fast);
        assert_eq!(game.tick_interval(), Duration::from_millis(100));
    }

    #[test]
    fn state_strings() {
        assert_eq!(State::Ready.to_string(), "ready");
        assert_eq!(State::Playing.to_string(), "playing");
        assert_eq!(State::Paused.to_string(), "paused");
        assert_eq!(State::Won.to_string(), "won");
        assert_eq!(State::Lost.to_string(), "game over");
    }
}
