package ui

import (
	"time"

	"github.com/giogt/rattle-tui/internal/game"
)

// TickRequest asks the event loop to deliver a tick after Delay. Generation
// identifies which timer is allowed to advance the game; stale ticks carrying
// an older generation are ignored.
type TickRequest struct {
	Generation int
	Delay      time.Duration
}

// Outcome describes what the event loop should do after feeding the model
// an input or a tick.
type Outcome struct {
	Redraw bool
	Quit   bool
	Tick   *TickRequest
}

// Model adapts the game rules to keyboard input, ticks, and terminal size.
// It owns tick generations so pause, resume, and restart can never be
// advanced by a timer from an earlier state.
type Model struct {
	game           *game.Game
	width          int
	height         int
	tickGeneration int
}

// NewModel wraps a game in a UI model.
func NewModel(g *game.Game) *Model {
	return &Model{game: g}
}

// Game returns the underlying game.
func (m *Model) Game() *game.Game { return m.game }

// Width returns the last reported terminal width.
func (m *Model) Width() int { return m.width }

// Height returns the last reported terminal height.
func (m *Model) Height() int { return m.height }

// Resize records the current terminal size.
func (m *Model) Resize(width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	m.width = width
	m.height = height
}

// HandleKey applies a key press to the game.
func (m *Model) HandleKey(k Key) Outcome {
	switch k {
	case KeyQuit:
		return Outcome{Quit: true}

	case KeyRestart:
		m.game.Reset()
		m.tickGeneration++
		return Outcome{Redraw: true}

	case KeyPause:
		switch m.game.State() {
		case game.StatePlaying:
			m.game.Pause()
			m.tickGeneration++ // invalidate the timer already in flight
			return Outcome{Redraw: true}
		case game.StatePaused:
			m.game.Resume()
			return m.scheduleTick()
		default:
			return Outcome{}
		}

	case KeySpeed:
		m.game.CycleSpeed()
		if m.game.State() == game.StatePlaying {
			return m.scheduleTick()
		}
		m.tickGeneration++
		return Outcome{Redraw: true}

	case KeyUp:
		return m.turn(game.Up)
	case KeyDown:
		return m.turn(game.Down)
	case KeyLeft:
		return m.turn(game.Left)
	case KeyRight:
		return m.turn(game.Right)

	default:
		return Outcome{}
	}
}

func (m *Model) turn(d game.Direction) Outcome {
	wasReady := m.game.State() == game.StateReady
	if !m.game.Turn(d) {
		return Outcome{}
	}
	if wasReady && m.game.State() == game.StatePlaying {
		return m.scheduleTick()
	}
	return Outcome{Redraw: true}
}

func (m *Model) scheduleTick() Outcome {
	m.tickGeneration++
	return Outcome{
		Redraw: true,
		Tick: &TickRequest{
			Generation: m.tickGeneration,
			Delay:      m.game.TickInterval(),
		},
	}
}

// HandleTick advances the game when generation matches the timer that is
// currently allowed to run. Stale or paused ticks are ignored.
func (m *Model) HandleTick(generation int) Outcome {
	if generation != m.tickGeneration || m.game.State() != game.StatePlaying {
		return Outcome{}
	}

	m.game.Step()
	if m.game.State() == game.StatePlaying {
		return m.scheduleTick()
	}

	m.tickGeneration++
	return Outcome{Redraw: true}
}
