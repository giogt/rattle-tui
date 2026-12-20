//! Keyboard mapping from crossterm events to game keys.

use crossterm::event::{KeyCode, KeyEvent, KeyEventKind, KeyModifiers};

/// A game action decoded from a terminal key event.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Key {
    Up,
    Down,
    Left,
    Right,
    Speed,
    Pause,
    Restart,
    Quit,
}

impl Key {
    /// Maps a crossterm key event to a game key.
    ///
    /// Returns `None` for unrecognized keys, key releases, and combinations
    /// that do not correspond to a control. `Ctrl+C` is treated as quit.
    pub fn from_event(event: KeyEvent) -> Option<Self> {
        if !matches!(event.kind, KeyEventKind::Press | KeyEventKind::Repeat) {
            return None;
        }
        if event.modifiers.intersects(
            KeyModifiers::ALT | KeyModifiers::SUPER | KeyModifiers::HYPER | KeyModifiers::META,
        ) {
            return None;
        }

        let ctrl = event.modifiers.contains(KeyModifiers::CONTROL);

        match event.code {
            KeyCode::Up if !ctrl => Some(Self::Up),
            KeyCode::Down if !ctrl => Some(Self::Down),
            KeyCode::Left if !ctrl => Some(Self::Left),
            KeyCode::Right if !ctrl => Some(Self::Right),

            KeyCode::Tab if !ctrl => Some(Self::Speed),

            KeyCode::Char(' ') if !ctrl => Some(Self::Pause),
            KeyCode::Char('p' | 'P') if !ctrl => Some(Self::Pause),
            KeyCode::Char('w' | 'W') if !ctrl => Some(Self::Up),
            KeyCode::Char('s' | 'S') if !ctrl => Some(Self::Down),
            KeyCode::Char('a' | 'A') if !ctrl => Some(Self::Left),
            KeyCode::Char('d' | 'D') if !ctrl => Some(Self::Right),
            KeyCode::Char('r' | 'R') if !ctrl => Some(Self::Restart),
            KeyCode::Char('q' | 'Q') if !ctrl => Some(Self::Quit),
            KeyCode::Char('c' | 'C') if ctrl => Some(Self::Quit),
            KeyCode::Char('\u{3}') => Some(Self::Quit),

            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crossterm::event::KeyEventState;

    fn press(code: KeyCode) -> KeyEvent {
        KeyEvent::new(code, KeyModifiers::NONE)
    }

    fn modified(code: KeyCode, modifiers: KeyModifiers) -> KeyEvent {
        KeyEvent::new(code, modifiers)
    }

    fn mapped(event: KeyEvent) -> Option<Key> {
        Key::from_event(event)
    }

    #[test]
    fn character_keys() {
        let cases = [
            (KeyCode::Char('w'), Key::Up),
            (KeyCode::Char('W'), Key::Up),
            (KeyCode::Char('s'), Key::Down),
            (KeyCode::Char('S'), Key::Down),
            (KeyCode::Char('a'), Key::Left),
            (KeyCode::Char('A'), Key::Left),
            (KeyCode::Char('d'), Key::Right),
            (KeyCode::Char('D'), Key::Right),
            (KeyCode::Char('p'), Key::Pause),
            (KeyCode::Char('P'), Key::Pause),
            (KeyCode::Char(' '), Key::Pause),
            (KeyCode::Tab, Key::Speed),
            (KeyCode::Char('r'), Key::Restart),
            (KeyCode::Char('R'), Key::Restart),
            (KeyCode::Char('q'), Key::Quit),
            (KeyCode::Char('Q'), Key::Quit),
        ];

        for (code, want) in cases {
            assert_eq!(mapped(press(code)), Some(want), "key {code:?}");
        }

        let upper = modified(KeyCode::Char('W'), KeyModifiers::SHIFT);
        assert_eq!(mapped(upper), Some(Key::Up));
    }

    #[test]
    fn arrow_keys() {
        for (code, want) in [
            (KeyCode::Up, Key::Up),
            (KeyCode::Down, Key::Down),
            (KeyCode::Left, Key::Left),
            (KeyCode::Right, Key::Right),
        ] {
            assert_eq!(mapped(press(code)), Some(want), "key {code:?}");
        }
    }

    #[test]
    fn ctrl_c_quits() {
        let event = modified(KeyCode::Char('c'), KeyModifiers::CONTROL);
        assert_eq!(mapped(event), Some(Key::Quit));

        let upper = modified(
            KeyCode::Char('C'),
            KeyModifiers::CONTROL | KeyModifiers::SHIFT,
        );
        assert_eq!(mapped(upper), Some(Key::Quit));

        let raw = press(KeyCode::Char('\u{3}'));
        assert_eq!(mapped(raw), Some(Key::Quit));

        // Plain 'c' is not a control.
        assert_eq!(mapped(press(KeyCode::Char('c'))), None);
        assert_eq!(mapped(press(KeyCode::Char('C'))), None);
    }

    #[test]
    fn ignores_unmapped_and_modified_keys() {
        for code in [
            KeyCode::Char('x'),
            KeyCode::Char('y'),
            KeyCode::Char('z'),
            KeyCode::Char('1'),
            KeyCode::Char('2'),
            KeyCode::Char('3'),
            KeyCode::Enter,
            KeyCode::Esc,
            KeyCode::Backspace,
            KeyCode::BackTab,
            KeyCode::Delete,
            KeyCode::F(1),
            KeyCode::Char('é'),
        ] {
            assert_eq!(mapped(press(code)), None, "key {code:?}");
        }

        let ctrl_keys = [
            KeyCode::Char('w'),
            KeyCode::Char('s'),
            KeyCode::Char('a'),
            KeyCode::Char('d'),
            KeyCode::Char('p'),
            KeyCode::Char('r'),
            KeyCode::Char('q'),
            KeyCode::Tab,
            KeyCode::Char(' '),
            KeyCode::Up,
        ];
        for code in ctrl_keys {
            let event = modified(code, KeyModifiers::CONTROL);
            assert_eq!(mapped(event), None, "ctrl+{code:?}");
        }

        let alt_w = modified(KeyCode::Char('w'), KeyModifiers::ALT);
        assert_eq!(mapped(alt_w), None);

        let mut release = press(KeyCode::Char('w'));
        release.kind = KeyEventKind::Release;
        release.state = KeyEventState::NONE;
        assert_eq!(mapped(release), None);

        let mut repeat = press(KeyCode::Char('w'));
        repeat.kind = KeyEventKind::Repeat;
        assert_eq!(mapped(repeat), Some(Key::Up));
    }
}
