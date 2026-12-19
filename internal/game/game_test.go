package game

import (
	"reflect"
	"testing"
	"time"
)

func zeroIntN(int) int { return 0 }

func newSmallGame(width, height int) *Game {
	return New(width, height, zeroIntN)
}

func assertPoints(t *testing.T, got, want []Point) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("snake = %v, want %v", got, want)
	}
}

func TestNewGameDefaults(t *testing.T) {
	calls := 0
	gotN := -1
	g := New(30, 18, func(n int) int {
		calls++
		gotN = n
		return 0
	})

	if g.Width() != 30 || g.Height() != 18 {
		t.Fatalf("size = %dx%d, want 30x18", g.Width(), g.Height())
	}
	if g.State() != StateReady {
		t.Fatalf("state = %v, want ready", g.State())
	}
	if g.Score() != 0 || g.Win() {
		t.Fatalf("score = %d, win = %v; want 0, false", g.Score(), g.Win())
	}
	if g.Direction() != Right {
		t.Fatalf("direction = %v, want right", g.Direction())
	}
	if g.Speed() != SpeedMedium {
		t.Fatalf("speed = %v, want medium", g.Speed())
	}
	assertPoints(t, g.Snake(), []Point{{X: 15, Y: 9}, {X: 14, Y: 9}, {X: 13, Y: 9}})

	food, ok := g.Food()
	if !ok || food != (Point{X: 0, Y: 0}) {
		t.Fatalf("food = %v, %v; want {0 0}, true", food, ok)
	}
	if calls != 1 || gotN != 30*18-3 {
		t.Fatalf("random calls = %d, last n = %d; want 1, %d", calls, gotN, 30*18-3)
	}
	if got := g.TickInterval(); got != 150*time.Millisecond {
		t.Fatalf("tick interval = %v, want 150ms", got)
	}
}

func TestNewRejectsBoardsTooSmallForStartingSnake(t *testing.T) {
	cases := []struct {
		width, height int
	}{
		{3, 5},
		{0, 5},
		{10, 0},
	}
	for _, tc := range cases {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%d, %d) did not panic", tc.width, tc.height)
				}
			}()
			New(tc.width, tc.height, zeroIntN)
		}()
	}
}

func TestTurnStartsFromReady(t *testing.T) {
	g := newSmallGame(10, 10)
	if g.Turn(Left) {
		t.Fatal("moving left from the initial right-facing snake should be rejected")
	}
	if g.State() != StateReady {
		t.Fatalf("state after rejected turn = %v, want ready", g.State())
	}
	if g.Turn(Direction(99)) {
		t.Fatal("invalid direction was accepted")
	}
	if !g.Turn(Right) {
		t.Fatal("moving right should start the game")
	}
	if g.State() != StatePlaying || g.Direction() != Right {
		t.Fatalf("state = %v, direction = %v; want playing, right", g.State(), g.Direction())
	}

	g.Reset()
	if !g.Turn(Up) {
		t.Fatal("turning up should start the game")
	}
	if g.State() != StatePlaying || g.Direction() != Up {
		t.Fatalf("state = %v, direction = %v; want playing, up", g.State(), g.Direction())
	}
}

func TestTurnQueueRejectsReversalsDuplicatesAndOverflow(t *testing.T) {
	g := newSmallGame(10, 10)
	if !g.Turn(Up) {
		t.Fatal("failed to start")
	}
	if g.Turn(Down) {
		t.Fatal("reversal of current direction was accepted")
	}
	if !g.Turn(Right) {
		t.Fatal("first queued turn was rejected")
	}
	if g.Turn(Left) {
		t.Fatal("reversal of queued direction was accepted")
	}
	if g.Turn(Right) {
		t.Fatal("duplicate queued direction was accepted")
	}
	if !g.Turn(Down) {
		t.Fatal("second queued turn was rejected")
	}
	if g.Turn(Left) {
		t.Fatal("turn beyond the two-slot queue was accepted")
	}
	if len(g.queue) != 2 {
		t.Fatalf("queue length = %d, want 2", len(g.queue))
	}

	// Queued turns replace the starting direction before the first move.
	g.Step()
	if g.Direction() != Right {
		t.Fatalf("direction after first step = %v, want right", g.Direction())
	}
	if head := g.Snake()[0]; head != (Point{X: 6, Y: 5}) {
		t.Fatalf("head after first step = %v, want {6 5}", head)
	}

	g.Step()
	if g.Direction() != Down {
		t.Fatalf("direction after second step = %v, want down", g.Direction())
	}
	if head := g.Snake()[0]; head != (Point{X: 6, Y: 6}) {
		t.Fatalf("head after second step = %v, want {6 6}", head)
	}
	if len(g.queue) != 0 {
		t.Fatalf("queue length after draining = %d, want 0", len(g.queue))
	}

	g.Step()
	if head := g.Snake()[0]; head != (Point{X: 6, Y: 7}) {
		t.Fatalf("head after third step = %v, want {6 7}", head)
	}
}

func TestStepWithoutTurnContinuesStraight(t *testing.T) {
	g := newSmallGame(10, 10)
	if !g.Turn(Up) {
		t.Fatal("failed to start")
	}
	g.Step()
	g.Step()
	assertPoints(t, g.Snake(), []Point{{X: 5, Y: 3}, {X: 5, Y: 4}, {X: 5, Y: 5}})
}

func TestEatingGrowsSnakeAndPlacesNewFood(t *testing.T) {
	g := newSmallGame(10, 6)
	g.state = StatePlaying
	g.dir = Right
	g.queue = nil
	g.snake = []Point{{X: 3, Y: 3}, {X: 2, Y: 3}, {X: 1, Y: 3}}
	g.food = Point{X: 4, Y: 3}
	g.hasFood = true
	g.score = 0

	g.Step()

	if g.State() != StatePlaying {
		t.Fatalf("state = %v, want playing", g.State())
	}
	if g.Score() != 1 {
		t.Fatalf("score = %d, want 1", g.Score())
	}
	assertPoints(t, g.Snake(), []Point{
		{X: 4, Y: 3},
		{X: 3, Y: 3},
		{X: 2, Y: 3},
		{X: 1, Y: 3},
	})
	food, ok := g.Food()
	if !ok {
		t.Fatal("no new food was placed")
	}
	if food != (Point{X: 0, Y: 0}) {
		t.Fatalf("new food = %v, want first free cell {0 0}", food)
	}
	for _, p := range g.Snake() {
		if p == food {
			t.Fatalf("new food %v overlaps the snake", food)
		}
	}
	if got := g.TickInterval(); got != 150*time.Millisecond {
		t.Fatalf("tick interval after one food = %v, want 150ms until the tenth food", got)
	}
}

func TestWallCollisionEndsGame(t *testing.T) {
	g := newSmallGame(5, 3)
	g.state = StatePlaying
	g.dir = Right
	g.snake = []Point{{X: 4, Y: 1}, {X: 3, Y: 1}, {X: 2, Y: 1}}
	g.food = Point{X: 0, Y: 0}
	g.hasFood = true

	g.Step()

	if g.State() != StateGameOver || g.Win() {
		t.Fatalf("state = %v, win = %v; want game over, false", g.State(), g.Win())
	}
	assertPoints(t, g.Snake(), []Point{{X: 4, Y: 1}, {X: 3, Y: 1}, {X: 2, Y: 1}})

	// Further turns and steps must not change a finished game.
	if g.Turn(Up) {
		t.Fatal("turn accepted after game over")
	}
	g.Step()
	assertPoints(t, g.Snake(), []Point{{X: 4, Y: 1}, {X: 3, Y: 1}, {X: 2, Y: 1}})
}

func TestSelfCollisionEndsGame(t *testing.T) {
	g := newSmallGame(6, 6)
	g.state = StatePlaying
	g.dir = Left
	g.snake = []Point{
		{X: 2, Y: 2},
		{X: 2, Y: 3},
		{X: 1, Y: 3},
		{X: 1, Y: 2},
		{X: 1, Y: 1},
		{X: 2, Y: 1},
	}
	g.food = Point{X: 5, Y: 5}
	g.hasFood = true

	g.Step()

	if g.State() != StateGameOver || g.Win() {
		t.Fatalf("state = %v, win = %v; want game over, false", g.State(), g.Win())
	}
	if head := g.Snake()[0]; head != (Point{X: 2, Y: 2}) {
		t.Fatalf("head moved to %v despite collision", head)
	}
}

func TestMovingIntoVacatedTailIsAllowed(t *testing.T) {
	g := newSmallGame(6, 6)
	g.state = StatePlaying
	g.dir = Left
	g.snake = []Point{
		{X: 2, Y: 2},
		{X: 2, Y: 3},
		{X: 1, Y: 3},
		{X: 1, Y: 2}, // tail; vacates during this step
	}
	g.food = Point{X: 5, Y: 5}
	g.hasFood = true

	g.Step()

	if g.State() != StatePlaying {
		t.Fatalf("state = %v, want playing", g.State())
	}
	assertPoints(t, g.Snake(), []Point{
		{X: 1, Y: 2},
		{X: 2, Y: 2},
		{X: 2, Y: 3},
		{X: 1, Y: 3},
	})
}

func TestFillingBoardWins(t *testing.T) {
	g := newSmallGame(4, 1)
	food, ok := g.Food()
	if !ok || food != (Point{X: 3, Y: 0}) {
		t.Fatalf("food = %v, %v; want {3 0}, true", food, ok)
	}
	if !g.Turn(Right) {
		t.Fatal("failed to start")
	}

	g.Step()

	if g.State() != StateGameOver || !g.Win() {
		t.Fatalf("state = %v, win = %v; want game over, true", g.State(), g.Win())
	}
	if g.Score() != 1 {
		t.Fatalf("score = %d, want 1", g.Score())
	}
	if len(g.Snake()) != 4 {
		t.Fatalf("snake length = %d, want 4", len(g.Snake()))
	}
	if _, ok := g.Food(); ok {
		t.Fatal("food should not exist after the board is filled")
	}
}

func TestFoodPlacementUsesRandomIndexAndSkipsSnake(t *testing.T) {
	gotN := -1
	g := New(5, 3, func(n int) int {
		gotN = n
		return n - 1
	})

	// Initial snake occupies (2,1), (1,1), (0,1). Row-major free cells end
	// at (4,2), so index free-1 must select it.
	if gotN != 5*3-3 {
		t.Fatalf("random range = %d, want %d", gotN, 5*3-3)
	}
	food, ok := g.Food()
	if !ok || food != (Point{X: 4, Y: 2}) {
		t.Fatalf("food = %v, %v; want {4 2}, true", food, ok)
	}
}

func TestPauseResumeAndIgnoredInputs(t *testing.T) {
	g := newSmallGame(10, 10)
	if g.Pause() || g.Resume() {
		t.Fatal("pause/resume should fail in ready state")
	}
	if !g.Turn(Up) {
		t.Fatal("failed to start")
	}
	if !g.Pause() || g.State() != StatePaused {
		t.Fatalf("state = %v, want paused", g.State())
	}
	if g.Pause() {
		t.Fatal("pausing an already paused game should fail")
	}

	before := g.Snake()
	g.Step() // paused: no-op
	if !reflect.DeepEqual(g.Snake(), before) {
		t.Fatal("paused game advanced on Step")
	}
	if g.Turn(Right) {
		t.Fatal("turn accepted while paused")
	}
	if len(g.queue) != 0 {
		t.Fatalf("queue length = %d while paused, want 0", len(g.queue))
	}

	if !g.Resume() || g.State() != StatePlaying {
		t.Fatalf("state = %v, want playing", g.State())
	}
	g.Step()
	if head := g.Snake()[0]; head != (Point{X: 5, Y: 4}) {
		t.Fatalf("head after resume and step = %v, want {5 4}", head)
	}

	g.state = StateGameOver
	if g.Pause() || g.Resume() || g.Turn(Left) {
		t.Fatal("state-changing input accepted after game over")
	}
}

func TestResetRestoresInitialState(t *testing.T) {
	g := newSmallGame(9, 7)
	g.Turn(Up)
	g.Step()
	g.Turn(Right)
	g.score = 4
	g.win = true
	g.state = StateGameOver

	g.Reset()

	if g.State() != StateReady || g.Win() || g.Score() != 0 {
		t.Fatalf("state = %v, win = %v, score = %d; want ready, false, 0", g.State(), g.Win(), g.Score())
	}
	if g.Direction() != Right || len(g.queue) != 0 {
		t.Fatalf("direction = %v, queue = %v; want right, empty", g.Direction(), g.queue)
	}
	assertPoints(t, g.Snake(), []Point{{X: 4, Y: 3}, {X: 3, Y: 3}, {X: 2, Y: 3}})
	food, ok := g.Food()
	if !ok || food != (Point{X: 0, Y: 0}) {
		t.Fatalf("food = %v, %v; want {0 0}, true", food, ok)
	}
	if got := g.TickInterval(); got != 150*time.Millisecond {
		t.Fatalf("tick interval after reset = %v, want 150ms", got)
	}
}

func TestTickIntervalSpeedsUpToMinimum(t *testing.T) {
	g := newSmallGame(10, 10)
	cases := []struct {
		speed Speed
		score int
		want  time.Duration
	}{
		{SpeedSlow, 0, 200 * time.Millisecond},
		{SpeedSlow, 9, 200 * time.Millisecond},
		{SpeedSlow, 10, 195 * time.Millisecond},
		{SpeedSlow, 19, 195 * time.Millisecond},
		{SpeedSlow, 20, 190 * time.Millisecond},
		{SpeedSlow, 199, 105 * time.Millisecond},
		{SpeedSlow, 200, 100 * time.Millisecond},
		{SpeedSlow, 500, 100 * time.Millisecond},

		{SpeedMedium, 0, 150 * time.Millisecond},
		{SpeedMedium, 9, 150 * time.Millisecond},
		{SpeedMedium, 10, 145 * time.Millisecond},
		{SpeedMedium, 20, 140 * time.Millisecond},
		{SpeedMedium, 149, 80 * time.Millisecond},
		{SpeedMedium, 150, 75 * time.Millisecond},
		{SpeedMedium, 500, 75 * time.Millisecond},

		{SpeedFast, 0, 100 * time.Millisecond},
		{SpeedFast, 9, 100 * time.Millisecond},
		{SpeedFast, 10, 95 * time.Millisecond},
		{SpeedFast, 50, 75 * time.Millisecond},
		{SpeedFast, 90, 55 * time.Millisecond},
		{SpeedFast, 99, 55 * time.Millisecond},
		{SpeedFast, 100, 50 * time.Millisecond},
		{SpeedFast, 500, 50 * time.Millisecond},
	}
	for _, tc := range cases {
		g.speed = tc.speed
		g.score = tc.score
		if got := g.TickInterval(); got != tc.want {
			t.Errorf("%v at score %d: tick interval = %v, want %v", tc.speed, tc.score, got, tc.want)
		}
	}
}

func TestSpeedCycleAndNames(t *testing.T) {
	g := newSmallGame(10, 10)
	if g.Speed() != SpeedMedium {
		t.Fatalf("default speed = %v, want medium", g.Speed())
	}
	cases := []struct {
		got  Speed
		want string
	}{
		{g.CycleSpeed(), "Fast"},
		{g.CycleSpeed(), "Slow"},
		{g.CycleSpeed(), "Medium"},
	}
	for _, tc := range cases {
		if got := tc.got.String(); got != tc.want {
			t.Errorf("speed %v name = %q, want %q", tc.got, got, tc.want)
		}
	}

	if got := Speed(99).String(); got != "Medium" {
		t.Errorf("invalid speed name = %q, want Medium", got)
	}
	if got := Speed(99).Next(); got != SpeedMedium {
		t.Errorf("invalid speed next = %v, want Medium", got)
	}
}

func TestResetPreservesSelectedSpeed(t *testing.T) {
	g := newSmallGame(10, 10)
	g.CycleSpeed() // medium -> fast
	if g.Speed() != SpeedFast {
		t.Fatalf("speed = %v, want fast", g.Speed())
	}

	g.Turn(Up)
	g.Step()
	g.score = 3
	g.Reset()

	if g.Speed() != SpeedFast {
		t.Fatalf("speed after reset = %v, want fast", g.Speed())
	}
	if got := g.TickInterval(); got != 100*time.Millisecond {
		t.Fatalf("tick interval after reset = %v, want 100ms for fast at score 0", got)
	}
}

func TestStateString(t *testing.T) {
	cases := map[State]string{
		StateReady:    "ready",
		StatePlaying:  "playing",
		StatePaused:   "paused",
		StateGameOver: "game over",
		State(99):     "unknown",
	}
	for state, want := range cases {
		if got := state.String(); got != want {
			t.Errorf("State(%d).String() = %q, want %q", state, got, want)
		}
	}
}
