mod app;
mod game;
mod input;
mod ui;

use std::io::{self, IsTerminal};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;
use std::time::{Duration, Instant};

use crossterm::event::{self, Event};
use ratatui::DefaultTerminal;

use app::App;
use game::{Game, DEFAULT_HEIGHT, DEFAULT_WIDTH};
use input::Key;

/// Upper bound on how long the poll loop sleeps, so termination signals are
/// noticed promptly even when no tick is scheduled.
const SIGNAL_POLL_INTERVAL: Duration = Duration::from_millis(100);

fn main() {
    if let Err(err) = run() {
        eprintln!("rattle-tui: {err}");
        std::process::exit(1);
    }
}

fn run() -> io::Result<()> {
    if !io::stdin().is_terminal() {
        return Err(io::Error::other("stdin is not a terminal"));
    }
    if !io::stdout().is_terminal() {
        return Err(io::Error::other("stdout is not a terminal"));
    }

    let quit_requested = install_signal_handlers()?;

    let mut terminal = match ratatui::try_init() {
        Ok(terminal) => terminal,
        Err(err) => {
            let _ = ratatui::try_restore();
            return Err(err);
        }
    };

    let result = event_loop(&mut terminal, &quit_requested);
    drop(terminal);
    let restore_result = ratatui::try_restore();

    match (result, restore_result) {
        (Err(err), _) => Err(err),
        (Ok(()), Err(err)) => Err(err),
        (Ok(()), Ok(())) => Ok(()),
    }
}

fn event_loop(terminal: &mut DefaultTerminal, quit_requested: &AtomicBool) -> io::Result<()> {
    let mut app = App::new(Game::new(DEFAULT_WIDTH, DEFAULT_HEIGHT));
    let mut dirty = true;

    loop {
        if dirty {
            terminal.draw(|frame| ui::draw(frame, app.game()))?;
            dirty = false;
        }

        if quit_requested.load(Ordering::Relaxed) {
            return Ok(());
        }

        let now = Instant::now();
        if app.on_tick(now) {
            dirty = true;
            continue;
        }

        let timeout = app
            .poll_timeout(now)
            .map_or(SIGNAL_POLL_INTERVAL, |remaining| {
                remaining.min(SIGNAL_POLL_INTERVAL)
            });

        match event::poll(timeout) {
            Ok(true) => {
                let event = event::read()?;
                match event {
                    Event::Key(key) => {
                        if let Some(key) = Key::from_event(key) {
                            let outcome = app.handle_key(key, Instant::now());
                            if outcome.quit {
                                return Ok(());
                            }
                            dirty |= outcome.redraw;
                        }
                    }
                    Event::Resize(_, _) => dirty = true,
                    _ => {}
                }
            }
            Ok(false) => {}
            Err(err) if err.kind() == io::ErrorKind::Interrupted => {}
            Err(err) => return Err(err),
        }
    }
}

#[cfg(unix)]
fn install_signal_handlers() -> io::Result<Arc<AtomicBool>> {
    use signal_hook::consts::signal::{SIGHUP, SIGINT, SIGTERM};

    let quit_requested = Arc::new(AtomicBool::new(false));
    for signal in [SIGINT, SIGTERM, SIGHUP] {
        signal_hook::flag::register(signal, Arc::clone(&quit_requested))
            .map_err(io::Error::other)?;
    }
    Ok(quit_requested)
}

#[cfg(not(unix))]
fn install_signal_handlers() -> io::Result<Arc<AtomicBool>> {
    Ok(Arc::new(AtomicBool::new(false)))
}
