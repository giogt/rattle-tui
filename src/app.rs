//! Input and tick state machine for a game in progress.
//!
//! The app owns a single tick deadline rather than a timer generation.
//! Because the terminal loop is single-threaded and reschedules this one
//! deadline on every relevant input, there is no stale timer that can fire.

use std::time::{Duration, Instant};

use crate::game::{Direction, Game, State};
use crate::input::Key;

/// What the terminal loop should do after feeding the app a key.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct Outcome {
    pub redraw: bool,
    pub quit: bool,
}

/// The game plus its pending tick deadline.
pub struct App {
    game: Game,
    deadline: Option<Instant>,
}

impl App {
    pub fn new(game: Game) -> Self {
        Self {
            game,
            deadline: None,
        }
    }

    pub fn game(&self) -> &Game {
        &self.game
    }

    /// Applies a key press at `now`.
    pub fn handle_key(&mut self, key: Key, now: Instant) -> Outcome {
        match key {
            Key::Quit => Outcome {
                redraw: false,
                quit: true,
            },

            Key::Restart => {
                self.game.reset();
                self.deadline = None;
                Outcome {
                    redraw: true,
                    quit: false,
                }
            }

            Key::Pause => match self.game.state() {
                State::Playing => {
                    self.game.pause();
                    self.deadline = None;
                    Outcome {
                        redraw: true,
                        quit: false,
                    }
                }
                State::Paused => {
                    self.game.resume();
                    self.schedule_tick(now);
                    Outcome {
                        redraw: true,
                        quit: false,
                    }
                }
                _ => Outcome::default(),
            },

            Key::Speed => {
                self.game.cycle_speed();
                if self.game.state() == State::Playing {
                    self.schedule_tick(now);
                } else {
                    self.deadline = None;
                }
                Outcome {
                    redraw: true,
                    quit: false,
                }
            }

            Key::Up => self.turn(Direction::Up, now),
            Key::Down => self.turn(Direction::Down, now),
            Key::Left => self.turn(Direction::Left, now),
            Key::Right => self.turn(Direction::Right, now),
        }
    }

    fn turn(&mut self, direction: Direction, now: Instant) -> Outcome {
        let was_ready = self.game.state() == State::Ready;
        if !self.game.turn(direction) {
            return Outcome::default();
        }
        if was_ready && self.game.state() == State::Playing {
            self.schedule_tick(now);
        }
        Outcome {
            redraw: true,
            quit: false,
        }
    }

    fn schedule_tick(&mut self, now: Instant) {
        self.deadline = Some(now + self.game.tick_interval());
    }

    /// Returns how long until the next tick is due, or `None` when no timer
    /// is running (ready, paused, or game over).
    pub fn poll_timeout(&self, now: Instant) -> Option<Duration> {
        let deadline = self.deadline?;
        Some(deadline.saturating_duration_since(now))
    }

    /// Returns whether a tick is due at `now`.
    pub fn tick_due(&self, now: Instant) -> bool {
        self.deadline.is_some_and(|deadline| now >= deadline) && self.game.state() == State::Playing
    }

    /// Advances the game if its deadline has passed at `now`, rescheduling
    /// the next tick when play continues. Returns whether the game moved.
    pub fn on_tick(&mut self, now: Instant) -> bool {
        if !self.tick_due(now) {
            return false;
        }

        self.game.step();
        if self.game.state() == State::Playing {
            self.schedule_tick(now);
        } else {
            self.deadline = None;
        }
        true
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::game::{Point, Speed};

    fn zero_rng(_: usize) -> usize {
        0
    }

    fn new_test_app(width: usize, height: usize) -> App {
        App::new(Game::with_rng(width, height, zero_rng))
    }

    fn at(base: Instant, millis: u64) -> Instant {
        base + Duration::from_millis(millis)
    }

    fn assert_no_outcome(outcome: Outcome) {
        assert!(!outcome.redraw, "unexpected redraw: {outcome:?}");
        assert!(!outcome.quit, "unexpected quit: {outcome:?}");
    }

    fn assert_deadline(app: &App, now: Instant, millis: u64) {
        assert_eq!(
            app.poll_timeout(now),
            Some(Duration::from_millis(millis)),
            "deadline from {now:?}"
        );
    }

    #[test]
    fn first_direction_starts_and_schedules_tick() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);

        assert_no_outcome(app.handle_key(Key::Left, t0));
        assert_eq!(app.game().state(), State::Ready);
        assert_eq!(app.poll_timeout(t0), None);

        assert_no_outcome(app.handle_key(Key::Pause, t0));

        let started = app.handle_key(Key::Up, t0);
        assert!(started.redraw);
        assert!(!started.quit);
        assert_eq!(app.game().state(), State::Playing);
        assert_deadline(&app, t0, 150);

        // Further turns update the queue without scheduling another timer.
        let turned = app.handle_key(Key::Right, at(t0, 20));
        assert!(turned.redraw);
        assert!(!turned.quit);
        assert_deadline(&app, at(t0, 20), 130);
    }

    #[test]
    fn tick_moves_snake_and_rejects_early_or_replayed_ticks() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        app.handle_key(Key::Up, t0);

        assert!(!app.tick_due(at(t0, 149)));
        assert!(!app.on_tick(at(t0, 149)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 9)));

        let t1 = at(t0, 150);
        assert!(app.on_tick(t1));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));
        assert_deadline(&app, t1, 150);

        // Replaying the timer that already fired must not move the snake.
        assert!(!app.on_tick(t1));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));

        let t2 = at(t1, 150);
        assert!(app.on_tick(t2));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 7)));
        assert_deadline(&app, t2, 150);
    }

    #[test]
    fn pause_and_resume_invalidate_pending_tick() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        app.handle_key(Key::Up, t0);
        assert_deadline(&app, t0, 150);

        let paused = app.handle_key(Key::Pause, at(t0, 10));
        assert!(paused.redraw);
        assert!(!paused.quit);
        assert_eq!(app.game().state(), State::Paused);
        assert_eq!(app.poll_timeout(at(t0, 10)), None);

        // The tick that was scheduled before pausing never fires.
        assert!(!app.tick_due(at(t0, 150)));
        assert!(!app.on_tick(at(t0, 150)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 9)));

        let resumed = app.handle_key(Key::Pause, at(t0, 200));
        assert!(resumed.redraw);
        assert_eq!(app.game().state(), State::Playing);
        assert_deadline(&app, at(t0, 200), 150);

        assert!(!app.on_tick(at(t0, 300)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 9)));

        let active = at(t0, 350);
        assert!(app.on_tick(active));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));
        assert_deadline(&app, active, 150);
    }

    #[test]
    fn restart_invalidates_pending_tick() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        app.handle_key(Key::Up, t0);
        assert!(app.on_tick(at(t0, 150)));
        assert_deadline(&app, at(t0, 150), 150);

        let restarted = app.handle_key(Key::Restart, at(t0, 160));
        assert!(restarted.redraw);
        assert!(!restarted.quit);
        assert_eq!(app.game().state(), State::Ready);
        assert_eq!(app.poll_timeout(at(t0, 160)), None);

        // The earlier deadline is gone.
        assert!(!app.on_tick(at(t0, 300)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 9)));

        app.handle_key(Key::Up, at(t0, 200));
        assert_deadline(&app, at(t0, 200), 150);
        assert!(app.on_tick(at(t0, 350)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));
    }

    #[test]
    fn game_over_stops_scheduling() {
        let t0 = Instant::now();
        let mut app = new_test_app(5, 3);
        app.handle_key(Key::Up, t0);
        assert_deadline(&app, t0, 150);

        assert!(app.on_tick(at(t0, 150)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(2, 0)));
        assert_deadline(&app, at(t0, 150), 150);

        let t2 = at(t0, 300);
        assert!(app.on_tick(t2));
        assert_eq!(app.game().state(), State::Lost);
        assert_eq!(app.poll_timeout(t2), None);

        assert!(!app.on_tick(at(t0, 1000)));
        assert_no_outcome(app.handle_key(Key::Up, at(t0, 1000)));
    }

    #[test]
    fn eating_keeps_speed_until_speedup_and_win_stops() {
        let t0 = Instant::now();
        let mut app = new_test_app(5, 1);
        app.handle_key(Key::Right, t0);
        assert_deadline(&app, t0, 150);

        let t1 = at(t0, 150);
        assert!(app.on_tick(t1));
        assert_eq!(app.game().score(), 1);
        assert_eq!(app.game().state(), State::Playing);
        assert_eq!(app.game().food(), Some(Point::new(4, 0)));
        assert_deadline(&app, t1, 150);

        let t2 = at(t0, 300);
        assert!(app.on_tick(t2));
        assert_eq!(app.game().state(), State::Won);
        assert_eq!(app.game().score(), 2);
        assert_eq!(app.poll_timeout(t2), None);
        assert!(!app.on_tick(at(t0, 1000)));

        let restarted = app.handle_key(Key::Restart, at(t0, 400));
        assert!(restarted.redraw);
        assert!(!restarted.quit);
        assert_eq!(app.game().state(), State::Ready);
        assert_eq!(app.game().score(), 0);
        assert_eq!(app.poll_timeout(at(t0, 400)), None);
    }

    #[test]
    fn speed_change_in_ready_applies_to_next_game() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        assert_eq!(app.game().speed(), Speed::Medium);

        let changed = app.handle_key(Key::Speed, t0);
        assert!(changed.redraw);
        assert!(!changed.quit);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_eq!(app.poll_timeout(t0), None);

        app.handle_key(Key::Up, at(t0, 10));
        assert_eq!(app.game().state(), State::Playing);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_deadline(&app, at(t0, 10), 100);
    }

    #[test]
    fn speed_change_while_playing_reschedules_deadline() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        app.handle_key(Key::Up, t0);
        assert_deadline(&app, t0, 150);

        let changed = app.handle_key(Key::Speed, at(t0, 20));
        assert!(changed.redraw);
        assert!(!changed.quit);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_deadline(&app, at(t0, 20), 100);

        // The old 150 ms deadline no longer applies.
        assert!(!app.on_tick(at(t0, 119)));
        let fast_tick = at(t0, 120);
        assert!(app.on_tick(fast_tick));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));
        assert_deadline(&app, fast_tick, 100);

        // Cycling to slow reschedules again with the longer interval.
        let slower = app.handle_key(Key::Speed, at(t0, 130)); // fast -> slow
        assert!(slower.redraw);
        assert_deadline(&app, at(t0, 130), 200);

        // The fast deadline at 220 ms was replaced.
        assert!(!app.on_tick(at(t0, 220)));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));

        let slow_tick = at(t0, 330);
        assert!(app.on_tick(slow_tick));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 7)));
        assert_deadline(&app, slow_tick, 200);
    }

    #[test]
    fn speed_change_while_paused_uses_new_speed_on_resume() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);
        app.handle_key(Key::Up, t0);

        let paused = app.handle_key(Key::Pause, at(t0, 10));
        assert!(paused.redraw);
        assert_eq!(app.poll_timeout(at(t0, 10)), None);

        let changed = app.handle_key(Key::Speed, at(t0, 20));
        assert!(changed.redraw);
        assert!(!changed.quit);
        assert_eq!(app.game().state(), State::Paused);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_eq!(app.poll_timeout(at(t0, 20)), None);

        let resumed = app.handle_key(Key::Pause, at(t0, 30));
        assert!(resumed.redraw);
        assert_deadline(&app, at(t0, 30), 100);

        assert!(!app.on_tick(at(t0, 129)));
        let active = at(t0, 130);
        assert!(app.on_tick(active));
        assert_eq!(app.game().snake().front(), Some(&Point::new(15, 8)));
        assert_deadline(&app, active, 100);
    }

    #[test]
    fn speed_change_after_game_over_survives_restart() {
        let t0 = Instant::now();
        let mut app = new_test_app(5, 3);
        app.handle_key(Key::Up, t0);
        assert!(app.on_tick(at(t0, 150)));
        assert!(app.on_tick(at(t0, 300)));
        assert_eq!(app.game().state(), State::Lost);

        let changed = app.handle_key(Key::Speed, at(t0, 400));
        assert!(changed.redraw);
        assert!(!changed.quit);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_eq!(app.poll_timeout(at(t0, 400)), None);

        let restarted = app.handle_key(Key::Restart, at(t0, 410));
        assert!(restarted.redraw);
        assert_eq!(app.game().speed(), Speed::Fast);
        assert_eq!(app.game().state(), State::Ready);
        assert_eq!(app.poll_timeout(at(t0, 410)), None);

        app.handle_key(Key::Up, at(t0, 420));
        assert_deadline(&app, at(t0, 420), 100);
    }

    #[test]
    fn quit_and_restart_in_ready() {
        let t0 = Instant::now();
        let mut app = new_test_app(30, 18);

        let quit = app.handle_key(Key::Quit, t0);
        assert!(quit.quit);
        assert!(!quit.redraw);

        // A restart in the ready state is harmless and still clears timers.
        let restarted = app.handle_key(Key::Restart, at(t0, 10));
        assert!(restarted.redraw);
        assert!(!restarted.quit);
        assert_eq!(app.poll_timeout(at(t0, 10)), None);

        app.handle_key(Key::Up, at(t0, 20));
        assert_deadline(&app, at(t0, 20), 150);
    }
}
