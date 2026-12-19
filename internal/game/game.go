// Package game contains the rules and state transitions for Snake.
// It has no terminal or UI dependencies.
package game

import (
	"math/rand/v2"
	"time"
)

const (
	// DefaultWidth and DefaultHeight are the dimensions of the standard board.
	DefaultWidth  = 30
	DefaultHeight = 18

	initialLength = 3

	// The snake speeds up once for every foodsPerSpeedup items eaten.
	foodsPerSpeedup = 10
)

// Speed is a difficulty level that controls how quickly the snake moves.
type Speed int

const (
	SpeedSlow Speed = iota
	SpeedMedium
	SpeedFast
)

// String returns the display name of the speed level.
func (s Speed) String() string {
	switch s {
	case SpeedSlow:
		return "Slow"
	case SpeedMedium:
		return "Medium"
	case SpeedFast:
		return "Fast"
	default:
		return "Medium"
	}
}

// Next returns the next speed in the cycle Slow -> Medium -> Fast -> Slow.
func (s Speed) Next() Speed {
	switch s {
	case SpeedSlow:
		return SpeedMedium
	case SpeedMedium:
		return SpeedFast
	case SpeedFast:
		return SpeedSlow
	default:
		return SpeedMedium
	}
}

type speedProfile struct {
	start time.Duration
	step  time.Duration
}

var speedProfiles = [...]speedProfile{
	SpeedSlow: {
		start: 200 * time.Millisecond,
		step:  5 * time.Millisecond,
	},
	SpeedMedium: {
		start: 150 * time.Millisecond,
		step:  5 * time.Millisecond,
	},
	SpeedFast: {
		start: 100 * time.Millisecond,
		step:  5 * time.Millisecond,
	},
}

func (s Speed) profile() speedProfile {
	if s < SpeedSlow || s > SpeedFast {
		s = SpeedMedium
	}
	return speedProfiles[s]
}

// State is the current phase of a game.
type State int

const (
	StateReady State = iota
	StatePlaying
	StatePaused
	StateGameOver
)

// String returns a human-readable state name.
func (s State) String() string {
	switch s {
	case StateReady:
		return "ready"
	case StatePlaying:
		return "playing"
	case StatePaused:
		return "paused"
	case StateGameOver:
		return "game over"
	default:
		return "unknown"
	}
}

// Direction is a cardinal direction on the board.
type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

// Opposite returns the direction opposite d.
func (d Direction) Opposite() Direction {
	switch d {
	case Up:
		return Down
	case Down:
		return Up
	case Left:
		return Right
	case Right:
		return Left
	default:
		return d
	}
}

// Point is a cell coordinate. X grows to the right and Y grows downward.
type Point struct {
	X int
	Y int
}

func (p Point) add(d Direction) Point {
	switch d {
	case Up:
		return Point{X: p.X, Y: p.Y - 1}
	case Down:
		return Point{X: p.X, Y: p.Y + 1}
	case Left:
		return Point{X: p.X - 1, Y: p.Y}
	case Right:
		return Point{X: p.X + 1, Y: p.Y}
	default:
		return p
	}
}

// IntN returns a random integer in [0, n). The game uses it to place food,
// allowing tests to inject a deterministic source.
type IntN func(n int) int

// Game holds all state for one game of Snake.
type Game struct {
	width  int
	height int
	intN   IntN

	snake   []Point // head first, tail last
	dir     Direction
	queue   []Direction
	food    Point
	hasFood bool
	score   int
	speed   Speed
	state   State
	win     bool
}

// New creates a game on a width by height board. Width must be at least 4
// and height at least 1 so the starting snake fits. If intN is nil, the
// default random source is used.
func New(width, height int, intN IntN) *Game {
	if width < initialLength+1 {
		panic("game: board width must be at least 4")
	}
	if height < 1 {
		panic("game: board height must be at least 1")
	}
	if intN == nil {
		intN = rand.IntN
	}
	g := &Game{
		width:  width,
		height: height,
		intN:   intN,
		speed:  SpeedMedium,
	}
	g.Reset()
	return g
}

// Reset starts a fresh game in the ready state using the same board and
// random source.
func (g *Game) Reset() {
	y := g.height / 2
	headX := g.width / 2
	g.snake = make([]Point, initialLength)
	for i := range g.snake {
		g.snake[i] = Point{X: headX - i, Y: y}
	}
	g.dir = Right
	g.queue = g.queue[:0]
	g.score = 0
	g.state = StateReady
	g.win = false
	g.placeFood()
}

// Width returns the board width.
func (g *Game) Width() int { return g.width }

// Height returns the board height.
func (g *Game) Height() int { return g.height }

// State returns the current game state.
func (g *Game) State() State { return g.state }

// Win reports whether the game ended by filling the board.
func (g *Game) Win() bool { return g.win }

// Score returns the number of food items eaten.
func (g *Game) Score() int { return g.score }

// Speed returns the selected difficulty level.
func (g *Game) Speed() Speed { return g.speed }

// CycleSpeed advances to the next speed level and returns the new selection.
func (g *Game) CycleSpeed() Speed {
	g.speed = g.speed.Next()
	return g.speed
}

// Direction returns the direction of the last move or, before the game
// starts, the starting direction.
func (g *Game) Direction() Direction { return g.dir }

// Snake returns a copy of the snake's segments, with the head first.
func (g *Game) Snake() []Point { return append([]Point(nil), g.snake...) }

// Food returns the current food position. The boolean is false once the
// board is full and the game has been won.
func (g *Game) Food() (Point, bool) { return g.food, g.hasFood }

// TickInterval returns how long to wait between moves at the current score
// and speed level. The interval drops by the profile's step once for every
// foodsPerSpeedup items eaten, down to half the initial move interval.
func (g *Game) TickInterval() time.Duration {
	profile := g.speed.profile()
	steps := g.score / foodsPerSpeedup
	delay := profile.start - time.Duration(steps)*profile.step
	minimum := profile.start / 2
	if delay < minimum {
		delay = minimum
	}
	return delay
}

// Turn requests a change of direction. In the ready state it starts the
// game. It returns true when the input was accepted. Reversals, duplicate
// directions, inputs beyond the two-slot turn queue, and inputs while paused
// or after game over are ignored.
func (g *Game) Turn(d Direction) bool {
	if d < Up || d > Right {
		return false
	}

	switch g.state {
	case StateReady:
		if d == g.dir.Opposite() {
			return false
		}
		g.dir = d
		g.queue = g.queue[:0]
		g.state = StatePlaying
		return true

	case StatePlaying:
		last := g.dir
		if len(g.queue) > 0 {
			last = g.queue[len(g.queue)-1]
		}
		if d == last || d == last.Opposite() || len(g.queue) >= 2 {
			return false
		}
		g.queue = append(g.queue, d)
		return true

	default:
		return false
	}
}

// Pause pauses a playing game. It returns true if the state changed.
func (g *Game) Pause() bool {
	if g.state != StatePlaying {
		return false
	}
	g.state = StatePaused
	return true
}

// Resume resumes a paused game. It returns true if the state changed.
func (g *Game) Resume() bool {
	if g.state != StatePaused {
		return false
	}
	g.state = StatePlaying
	return true
}

// Step advances the game by one move. It does nothing unless the game is
// playing.
func (g *Game) Step() {
	if g.state != StatePlaying {
		return
	}

	if len(g.queue) > 0 {
		g.dir = g.queue[0]
		g.queue = g.queue[1:]
	}

	next := g.snake[0].add(g.dir)
	if next.X < 0 || next.X >= g.width || next.Y < 0 || next.Y >= g.height {
		g.end(false)
		return
	}

	eating := g.hasFood && next == g.food

	// The tail vacates its cell during this step unless the snake is
	// growing, so moving into the current tail cell is legal.
	limit := len(g.snake)
	if !eating {
		limit--
	}
	for i := 0; i < limit; i++ {
		if g.snake[i] == next {
			g.end(false)
			return
		}
	}

	if eating {
		g.snake = append(g.snake, Point{})
		copy(g.snake[1:], g.snake[:len(g.snake)-1])
		g.snake[0] = next
		g.score++
		g.hasFood = false

		if len(g.snake) == g.width*g.height {
			g.end(true)
			return
		}
		g.placeFood()
		return
	}

	for i := len(g.snake) - 1; i > 0; i-- {
		g.snake[i] = g.snake[i-1]
	}
	g.snake[0] = next
}

func (g *Game) end(win bool) {
	g.state = StateGameOver
	g.win = win
}

// placeFood puts food on a uniformly chosen empty cell.
func (g *Game) placeFood() {
	g.hasFood = false
	free := g.width*g.height - len(g.snake)
	if free <= 0 {
		return
	}

	occupied := make(map[Point]bool, len(g.snake))
	for _, p := range g.snake {
		occupied[p] = true
	}

	target := g.intN(free)
	if target < 0 || target >= free {
		target = 0
	}
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			p := Point{X: x, Y: y}
			if occupied[p] {
				continue
			}
			if target == 0 {
				g.food = p
				g.hasFood = true
				return
			}
			target--
		}
	}
}
