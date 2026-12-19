package ui

import (
	"testing"
	"time"

	"github.com/giogt/rattle-tui/internal/game"
)

func newTestModel(width, height int) *Model {
	return NewModel(game.New(width, height, func(int) int { return 0 }))
}

func assertNoOutcome(t *testing.T, out Outcome) {
	t.Helper()
	if out.Redraw || out.Quit || out.Tick != nil {
		t.Fatalf("outcome = %+v, want no action", out)
	}
}

func requireTick(t *testing.T, out Outcome, generation int, delay time.Duration) {
	t.Helper()
	if !out.Redraw {
		t.Fatal("outcome did not request a redraw")
	}
	if out.Tick == nil {
		t.Fatal("outcome did not schedule a tick")
	}
	if out.Tick.Generation != generation {
		t.Fatalf("tick generation = %d, want %d", out.Tick.Generation, generation)
	}
	if out.Tick.Delay != delay {
		t.Fatalf("tick delay = %v, want %v", out.Tick.Delay, delay)
	}
}

func TestModelFirstDirectionStartsAndSchedulesTick(t *testing.T) {
	m := newTestModel(30, 18)
	assertNoOutcome(t, m.HandleKey(KeyLeft))
	if m.Game().State() != game.StateReady {
		t.Fatalf("state after rejected turn = %v, want ready", m.Game().State())
	}
	assertNoOutcome(t, m.HandleKey(KeyPause))

	out := m.HandleKey(KeyUp)
	requireTick(t, out, 1, 150*time.Millisecond)
	if m.Game().State() != game.StatePlaying || m.Game().Direction() != game.Up {
		t.Fatalf("state = %v, direction = %v; want playing, up", m.Game().State(), m.Game().Direction())
	}

	// Further turns update the queue without scheduling another timer.
	out = m.HandleKey(KeyRight)
	if !out.Redraw || out.Tick != nil || out.Quit {
		t.Fatalf("turn outcome = %+v, want redraw only", out)
	}
}

func TestModelTickMovesSnakeAndRejectsStaleGeneration(t *testing.T) {
	m := newTestModel(30, 18)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)

	out := m.HandleTick(1)
	requireTick(t, out, 2, 150*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after tick = %v, want {15 8}", head)
	}

	// Replaying the timer that already fired must not move the snake.
	assertNoOutcome(t, m.HandleTick(1))
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after stale tick = %v, want {15 8}", head)
	}

	out = m.HandleTick(2)
	requireTick(t, out, 3, 150*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 7}) {
		t.Fatalf("head after second tick = %v, want {15 7}", head)
	}
}

func TestModelPauseAndResumeInvalidateInFlightTick(t *testing.T) {
	m := newTestModel(30, 18)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)

	paused := m.HandleKey(KeyPause)
	if !paused.Redraw || paused.Tick != nil || paused.Quit {
		t.Fatalf("pause outcome = %+v, want redraw only", paused)
	}
	if m.Game().State() != game.StatePaused {
		t.Fatalf("state after pause = %v, want paused", m.Game().State())
	}

	// The tick that was scheduled before pausing is now stale.
	assertNoOutcome(t, m.HandleTick(1))
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 9}) {
		t.Fatalf("head after paused tick = %v, want starting cell {15 9}", head)
	}

	resumed := m.HandleKey(KeyPause)
	requireTick(t, resumed, 3, 150*time.Millisecond) // pause bumped to 2, resume to 3
	if m.Game().State() != game.StatePlaying {
		t.Fatalf("state after resume = %v, want playing", m.Game().State())
	}

	assertNoOutcome(t, m.HandleTick(1))
	assertNoOutcome(t, m.HandleTick(2))
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 9}) {
		t.Fatalf("head after old tick = %v, want starting cell {15 9}", head)
	}

	active := m.HandleTick(3)
	requireTick(t, active, 4, 150*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after active tick = %v, want {15 8}", head)
	}
}

func TestModelRestartInvalidatesInFlightTick(t *testing.T) {
	m := newTestModel(30, 18)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)
	m.HandleTick(1)

	restarted := m.HandleKey(KeyRestart)
	if !restarted.Redraw || restarted.Tick != nil || restarted.Quit {
		t.Fatalf("restart outcome = %+v, want redraw only", restarted)
	}
	if m.Game().State() != game.StateReady {
		t.Fatalf("state after restart = %v, want ready", m.Game().State())
	}

	// Both earlier generations are invalid now.
	assertNoOutcome(t, m.HandleTick(1))
	assertNoOutcome(t, m.HandleTick(2))
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 9}) {
		t.Fatalf("head after stale tick following restart = %v, want {15 9}", head)
	}

	again := m.HandleKey(KeyUp)
	requireTick(t, again, 4, 150*time.Millisecond)
	out := m.HandleTick(4)
	requireTick(t, out, 5, 150*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after fresh tick = %v, want {15 8}", head)
	}
}

func TestModelGameOverStopsScheduling(t *testing.T) {
	m := newTestModel(5, 3)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)

	first := m.HandleTick(1)
	requireTick(t, first, 2, 150*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 2, Y: 0}) {
		t.Fatalf("head after first tick = %v, want {2 0}", head)
	}

	second := m.HandleTick(2)
	if !second.Redraw || second.Tick != nil || second.Quit {
		t.Fatalf("game-over outcome = %+v, want redraw only", second)
	}
	if m.Game().State() != game.StateGameOver || m.Game().Win() {
		t.Fatalf("state = %v, win = %v; want game over, false", m.Game().State(), m.Game().Win())
	}

	assertNoOutcome(t, m.HandleTick(2))
	assertNoOutcome(t, m.HandleKey(KeyUp))
}

func TestModelEatingKeepsSpeedUntilSpeedupAndWinStops(t *testing.T) {
	m := newTestModel(5, 1)
	start := m.HandleKey(KeyRight)
	requireTick(t, start, 1, 150*time.Millisecond)

	ate := m.HandleTick(1)
	requireTick(t, ate, 2, 150*time.Millisecond)
	if m.Game().Score() != 1 || m.Game().State() != game.StatePlaying {
		t.Fatalf("score = %d, state = %v; want 1, playing", m.Game().Score(), m.Game().State())
	}
	if food, ok := m.Game().Food(); !ok || food != (game.Point{X: 4, Y: 0}) {
		t.Fatalf("next food = %v, %v; want {4 0}, true", food, ok)
	}

	won := m.HandleTick(2)
	if !won.Redraw || won.Tick != nil || won.Quit {
		t.Fatalf("win outcome = %+v, want redraw only", won)
	}
	if m.Game().State() != game.StateGameOver || !m.Game().Win() || m.Game().Score() != 2 {
		t.Fatalf("state = %v, win = %v, score = %d; want game over, true, 2",
			m.Game().State(), m.Game().Win(), m.Game().Score())
	}
	assertNoOutcome(t, m.HandleTick(2))

	restarted := m.HandleKey(KeyRestart)
	if !restarted.Redraw || restarted.Tick != nil || restarted.Quit {
		t.Fatalf("restart after win = %+v, want redraw only", restarted)
	}
	if m.Game().State() != game.StateReady || m.Game().Score() != 0 || m.Game().Win() {
		t.Fatalf("state after restart = %v, score = %d, win = %v; want ready, 0, false",
			m.Game().State(), m.Game().Score(), m.Game().Win())
	}
}

func TestModelSpeedChangeInReadyStateAppliesToNextGame(t *testing.T) {
	m := newTestModel(30, 18)
	if m.Game().Speed() != game.SpeedMedium {
		t.Fatalf("default speed = %v, want medium", m.Game().Speed())
	}

	changed := m.HandleKey(KeySpeed)
	if !changed.Redraw || changed.Tick != nil || changed.Quit {
		t.Fatalf("speed change in ready state = %+v, want redraw only", changed)
	}
	if m.Game().Speed() != game.SpeedFast {
		t.Fatalf("speed = %v, want fast", m.Game().Speed())
	}

	start := m.HandleKey(KeyUp)
	requireTick(t, start, 2, 100*time.Millisecond)
	if m.Game().State() != game.StatePlaying || m.Game().Speed() != game.SpeedFast {
		t.Fatalf("state = %v, speed = %v; want playing, fast", m.Game().State(), m.Game().Speed())
	}
}

func TestModelSpeedChangeWhilePlayingReschedulesTick(t *testing.T) {
	m := newTestModel(30, 18)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)

	changed := m.HandleKey(KeySpeed)
	requireTick(t, changed, 2, 100*time.Millisecond)
	if m.Game().Speed() != game.SpeedFast {
		t.Fatalf("speed = %v, want fast", m.Game().Speed())
	}

	// The timer scheduled at the old speed is stale.
	assertNoOutcome(t, m.HandleTick(1))
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 9}) {
		t.Fatalf("head after stale old-speed tick = %v, want {15 9}", head)
	}

	first := m.HandleTick(2)
	requireTick(t, first, 3, 100*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after fast tick = %v, want {15 8}", head)
	}

	// Cycling to slow reschedules again with the longer interval.
	slower := m.HandleKey(KeySpeed) // fast -> slow
	requireTick(t, slower, 4, 200*time.Millisecond)
	assertNoOutcome(t, m.HandleTick(3))
	second := m.HandleTick(4)
	requireTick(t, second, 5, 200*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 7}) {
		t.Fatalf("head after slow tick = %v, want {15 7}", head)
	}
}

func TestModelSpeedChangeWhilePausedUsesNewSpeedOnResume(t *testing.T) {
	m := newTestModel(30, 18)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)

	paused := m.HandleKey(KeyPause)
	if !paused.Redraw || paused.Tick != nil {
		t.Fatalf("pause outcome = %+v, want redraw only", paused)
	}

	changed := m.HandleKey(KeySpeed)
	if !changed.Redraw || changed.Tick != nil || changed.Quit {
		t.Fatalf("speed change while paused = %+v, want redraw only", changed)
	}
	if m.Game().State() != game.StatePaused || m.Game().Speed() != game.SpeedFast {
		t.Fatalf("state = %v, speed = %v; want paused, fast", m.Game().State(), m.Game().Speed())
	}

	resumed := m.HandleKey(KeyPause)
	requireTick(t, resumed, 4, 100*time.Millisecond)
	assertNoOutcome(t, m.HandleTick(1))
	assertNoOutcome(t, m.HandleTick(2))
	assertNoOutcome(t, m.HandleTick(3))

	active := m.HandleTick(4)
	requireTick(t, active, 5, 100*time.Millisecond)
	if head := m.Game().Snake()[0]; head != (game.Point{X: 15, Y: 8}) {
		t.Fatalf("head after resumed tick = %v, want {15 8}", head)
	}
}

func TestModelSpeedChangeAfterGameOverSurvivesRestart(t *testing.T) {
	m := newTestModel(5, 3)
	start := m.HandleKey(KeyUp)
	requireTick(t, start, 1, 150*time.Millisecond)
	first := m.HandleTick(1)
	requireTick(t, first, 2, 150*time.Millisecond)
	over := m.HandleTick(2)
	if !over.Redraw || over.Tick != nil {
		t.Fatalf("game-over outcome = %+v, want redraw only", over)
	}

	changed := m.HandleKey(KeySpeed)
	if !changed.Redraw || changed.Tick != nil || changed.Quit {
		t.Fatalf("speed change after game over = %+v, want redraw only", changed)
	}
	if m.Game().Speed() != game.SpeedFast {
		t.Fatalf("speed = %v, want fast", m.Game().Speed())
	}

	restarted := m.HandleKey(KeyRestart)
	if !restarted.Redraw || restarted.Tick != nil {
		t.Fatalf("restart outcome = %+v, want redraw only", restarted)
	}
	if m.Game().Speed() != game.SpeedFast {
		t.Fatalf("speed after restart = %v, want fast", m.Game().Speed())
	}

	again := m.HandleKey(KeyUp)
	requireTick(t, again, 6, 100*time.Millisecond)
}

func TestModelQuitRestartAndResize(t *testing.T) {
	m := newTestModel(30, 18)
	quit := m.HandleKey(KeyQuit)
	if !quit.Quit || quit.Tick != nil {
		t.Fatalf("quit outcome = %+v, want quit only", quit)
	}

	m.Resize(-10, 40)
	if m.Width() != 0 || m.Height() != 40 {
		t.Fatalf("resized to %dx%d, want 0x40 after clamping width", m.Width(), m.Height())
	}
	m.Resize(120, 50)
	if m.Width() != 120 || m.Height() != 50 {
		t.Fatalf("resized to %dx%d, want 120x50", m.Width(), m.Height())
	}

	// A restart in the ready state is harmless and still invalidates old timers.
	restarted := m.HandleKey(KeyRestart)
	if !restarted.Redraw || restarted.Tick != nil {
		t.Fatalf("restart in ready state = %+v, want redraw only", restarted)
	}
	next := m.HandleKey(KeyUp)
	requireTick(t, next, 2, 150*time.Millisecond)
}
