package ui

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/giogt/rattle-tui/internal/game"
)

var sgrPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func stripANSI(s string) string {
	return sgrPattern.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	return utf8.RuneCountInString(stripANSI(s))
}

func newRenderGame(width, height int) *game.Game {
	return game.New(width, height, func(int) int { return 0 })
}

func TestRenderReadyLayoutIsCenteredOnScreen(t *testing.T) {
	g := newRenderGame(game.DefaultWidth, game.DefaultHeight)
	const screenWidth, screenHeight = 100, 30
	lines := RenderLines(g, screenWidth, screenHeight)

	if len(lines) != screenHeight {
		t.Fatalf("line count = %d, want %d", len(lines), screenHeight)
	}

	top := (screenHeight - MinTerminalHeight) / 2
	left := (screenWidth - MinTerminalWidth) / 2
	if top != 4 || left != 19 {
		t.Fatalf("centering offsets = top %d, left %d; test expects 4 and 19", top, left)
	}

	for i, line := range lines {
		if visibleWidth(line) > screenWidth {
			t.Fatalf("line %d is %d columns wide, exceeds %d: %q", i, visibleWidth(line), screenWidth, stripANSI(line))
		}
		if i < top || i >= top+MinTerminalHeight {
			if line != "" {
				t.Fatalf("padding line %d is not empty: %q", i, line)
			}
			continue
		}
		plain := stripANSI(line)
		if !strings.HasPrefix(plain, strings.Repeat(" ", left)) {
			t.Fatalf("content line %d lacks %d-column left pad: %q", i, left, plain)
		}
		if got := len([]rune(plain)) - left; got != MinTerminalWidth {
			t.Fatalf("content line %d width = %d, want %d", i, got, MinTerminalWidth)
		}
	}

	header := stripANSI(lines[top])
	if !strings.Contains(header, " SNAKE") || !strings.Contains(header, "Speed: Medium") || !strings.HasSuffix(header, "Score: 0 ") {
		t.Fatalf("unexpected header: %q", header)
	}
	if !strings.Contains(lines[top], "\x1b[") {
		t.Fatal("header has no styling")
	}

	boardTop := stripANSI(strings.TrimPrefix(lines[top+1], strings.Repeat(" ", left)))
	if boardTop != "╭"+strings.Repeat("─", BoardWidth*2)+"╮" {
		t.Fatalf("unexpected top border: %q", boardTop)
	}

	footer := stripANSI(lines[top+MinTerminalHeight-1])
	if !strings.Contains(footer, "Arrows / WASD to start") || !strings.Contains(footer, "Tab: speed") || !strings.Contains(footer, "q: quit") {
		t.Fatalf("unexpected ready footer: %q", footer)
	}
}

func TestRenderFitsExactMinimumTerminal(t *testing.T) {
	g := newRenderGame(game.DefaultWidth, game.DefaultHeight)
	lines := RenderLines(g, MinTerminalWidth, MinTerminalHeight)

	if len(lines) != MinTerminalHeight {
		t.Fatalf("line count = %d, want %d", len(lines), MinTerminalHeight)
	}
	for i, line := range lines {
		if got := visibleWidth(line); got != MinTerminalWidth {
			t.Fatalf("line %d width = %d, want %d", i, got, MinTerminalWidth)
		}
	}
	if plain := stripANSI(lines[0]); !strings.HasPrefix(plain, " SNAKE") {
		t.Fatalf("header = %q, want no vertical or horizontal clipping", plain)
	}
	if plain := stripANSI(lines[1]); !strings.HasPrefix(plain, "╭") {
		t.Fatalf("top border = %q, want board immediately below header", plain)
	}
	if plain := stripANSI(lines[len(lines)-1]); !strings.Contains(plain, "Arrows / WASD to start") {
		t.Fatalf("footer = %q, want start hint", plain)
	}
}

func TestRenderShowsSelectedSpeed(t *testing.T) {
	m := newTestModel(30, 18)
	for _, want := range []string{"Fast", "Slow", "Medium"} {
		out := m.HandleKey(KeySpeed)
		if !out.Redraw {
			t.Fatal("speed key did not request a redraw")
		}
		lines := RenderLines(m.Game(), MinTerminalWidth, MinTerminalHeight)
		got := stripANSI(strings.Join(lines, "\n"))
		if !strings.Contains(got, "Speed: "+want) {
			t.Fatalf("header does not show Speed: %s:\n%s", want, got)
		}
		for i, line := range lines {
			if visibleWidth(line) > MinTerminalWidth {
				t.Fatalf("speed view line %d overflows: %q", i, stripANSI(line))
			}
		}
	}
}

func TestRenderMapsSnakeAndFoodToCells(t *testing.T) {
	g := newRenderGame(game.DefaultWidth, game.DefaultHeight)
	lines := RenderLines(g, 80, 24)
	top := (24 - MinTerminalHeight) / 2
	boardRows := lines[top+2 : top+2+BoardHeight]

	row0 := stripANSI(boardRows[0])
	if !strings.Contains(row0, "│* ") {
		t.Fatalf("food is not drawn in the first cell: %q", row0)
	}
	if strings.Contains(row0, "@") || strings.Contains(row0, "o") {
		t.Fatalf("unexpected snake glyph on food row: %q", row0)
	}

	// Head is at (15, 9), with body segments at x=14 and x=13.
	headRow := stripANSI(boardRows[9])
	want := "│" + strings.Repeat("  ", 13) + "o o @ "
	if !strings.Contains(headRow, want) {
		t.Fatalf("head row does not contain %q: %q", want, headRow)
	}
	if strings.Contains(headRow, "*") {
		t.Fatalf("food glyph drawn on snake row: %q", headRow)
	}
}

func TestRenderStateMessages(t *testing.T) {
	m := newTestModel(30, 18)
	render := func() string {
		return stripANSI(strings.Join(RenderLines(m.Game(), 80, 24), "\n"))
	}

	if got := render(); !strings.Contains(got, "Arrows / WASD to start") {
		t.Fatalf("ready view missing hint:\n%s", got)
	}

	start := m.HandleKey(KeyUp)
	if start.Tick == nil {
		t.Fatal("start did not schedule a tick")
	}
	if got := render(); !strings.Contains(got, "p: pause") || !strings.Contains(got, "r: restart") {
		t.Fatalf("playing view missing controls:\n%s", got)
	}

	pause := m.HandleKey(KeyPause)
	if !pause.Redraw {
		t.Fatal("pause did not request redraw")
	}
	if got := render(); !strings.Contains(got, "PAUSED - press p or space to resume") {
		t.Fatalf("paused view missing message:\n%s", got)
	}

	// Resume and drive up until the wall ends the game.
	m.HandleKey(KeyPause)
	gen := m.HandleTick(3).Tick
	if gen == nil {
		t.Fatal("resume/first tick did not schedule another tick")
	}
	var out Outcome
	for i := 0; i < 20 && m.Game().State() == game.StatePlaying; i++ {
		out = m.HandleTick(gen.Generation)
		gen = out.Tick
	}
	if m.Game().State() != game.StateGameOver || m.Game().Win() {
		t.Fatalf("state = %v, win = %v; want game over, false", m.Game().State(), m.Game().Win())
	}
	if gen != nil || out.Tick != nil {
		t.Fatal("game over still scheduled a tick")
	}
	if got := render(); !strings.Contains(got, "Game over! r: restart  Tab: speed  q: quit") {
		t.Fatalf("game-over view missing message:\n%s", got)
	}

	// Restarting shows the ready prompt again.
	m.HandleKey(KeyRestart)
	if got := render(); !strings.Contains(got, "Arrows / WASD to start") {
		t.Fatalf("view after restart missing hint:\n%s", got)
	}
}

func TestRenderWinMessage(t *testing.T) {
	m := newTestModel(4, 1)
	m.HandleKey(KeyRight)
	out := m.HandleTick(1)
	if out.Tick != nil || !m.Game().Win() {
		t.Fatalf("state = %v, win = %v; want game over win", m.Game().State(), m.Game().Win())
	}

	lines := RenderLines(m.Game(), 60, 10)
	if len(lines) != 10 {
		t.Fatalf("line count = %d, want 10", len(lines))
	}
	got := stripANSI(strings.Join(lines, "\n"))
	if !strings.Contains(got, "You win! r: restart  Tab: speed  q: quit") {
		t.Fatalf("win view missing win message:\n%s", got)
	}
	if strings.Contains(got, "Game over!") {
		t.Fatalf("win view shows game-over message:\n%s", got)
	}
	for i, line := range lines {
		if visibleWidth(line) > 60 {
			t.Fatalf("win view line %d exceeds 60 columns: %q", i, stripANSI(line))
		}
	}
}

func TestFooterText(t *testing.T) {
	cases := []struct {
		state game.State
		win   bool
		want  string
	}{
		{game.StateReady, false, "Arrows / WASD to start  |  Tab: speed  |  q: quit"},
		{game.StatePlaying, false, "p: pause  r: restart  Tab: speed  |  q: quit"},
		{game.StatePaused, false, "PAUSED - press p or space to resume  |  Tab: speed"},
		{game.StateGameOver, false, "Game over! r: restart  Tab: speed  q: quit"},
		{game.StateGameOver, true, "You win! r: restart  Tab: speed  q: quit"},
	}
	for _, tc := range cases {
		got, style := footerText(tc.state, tc.win)
		if got != tc.want {
			t.Errorf("footerText(%v, %v) = %q, want %q", tc.state, tc.win, got, tc.want)
		}
		if style == "" {
			t.Errorf("footerText(%v, %v) returned an empty style", tc.state, tc.win)
		}
		if len(got) > MinTerminalWidth {
			t.Errorf("footerText(%v, %v) is %d columns, exceeds %d", tc.state, tc.win, len(got), MinTerminalWidth)
		}
	}
}

func TestRenderTooSmallNotice(t *testing.T) {
	g := newRenderGame(game.DefaultWidth, game.DefaultHeight)

	lines := RenderLines(g, 40, 10)
	if len(lines) != 10 {
		t.Fatalf("line count = %d, want 10", len(lines))
	}
	got := stripANSI(strings.Join(lines, "\n"))
	for _, want := range []string{
		"Terminal too small",
		"Need 62 x 22, have 40 x 10",
		"Resize, or press q to quit",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("small-terminal notice missing %q:\n%s", want, got)
		}
	}
	for i, line := range lines {
		if visibleWidth(line) > 40 {
			t.Errorf("notice line %d is %d columns wide, exceeds 40: %q", i, visibleWidth(line), stripANSI(line))
		}
	}

	for _, dim := range [][2]int{{61, 22}, {62, 21}, {20, 5}, {1, 1}} {
		small := RenderLines(g, dim[0], dim[1])
		if len(small) != dim[1] {
			t.Errorf("RenderLines(%d, %d) returned %d lines, want %d", dim[0], dim[1], len(small), dim[1])
		}
		for i, line := range small {
			if visibleWidth(line) > dim[0] {
				t.Errorf("RenderLines(%d, %d) line %d overflows: %q", dim[0], dim[1], i, stripANSI(line))
			}
		}
	}

	// At one column wide and two rows tall, text is clipped to fit.
	tiny := RenderLines(g, 12, 2)
	if len(tiny) != 2 || visibleWidth(tiny[0]) > 12 || visibleWidth(tiny[1]) > 12 {
		t.Fatalf("tiny notice does not fit: %#v", tiny)
	}
	if !strings.Contains(stripANSI(strings.Join(tiny, "\n")), "Terminal") {
		t.Fatalf("tiny notice lost its first message: %#v", tiny)
	}

	if got := RenderLines(g, 0, 5); len(got) != 5 {
		t.Fatalf("zero-width render returned %d lines, want 5", len(got))
	}
	if got := RenderLines(g, 80, 0); got != nil {
		t.Fatalf("zero-height render = %#v, want nil", got)
	}
}

func TestRenderWorksForOtherBoardSizes(t *testing.T) {
	g := newRenderGame(4, 1)
	reqWidth, reqHeight := requiredSize(g)
	if reqWidth != 49 || reqHeight != 5 {
		t.Fatalf("required size for 4x1 ready board = %dx%d, want 49x5", reqWidth, reqHeight)
	}

	lines := RenderLines(g, 60, 8)
	if len(lines) != 8 {
		t.Fatalf("line count = %d, want 8", len(lines))
	}
	// The 49x5 content block is centered at left 5, top 1.
	for i, line := range lines {
		if visibleWidth(line) > 60 {
			t.Fatalf("line %d overflows 60 columns: %q", i, stripANSI(line))
		}
		if i >= 1 && i <= 5 {
			if got := visibleWidth(line); got != 54 {
				t.Fatalf("content line %d width = %d, want 5 pad + 49", i, got)
			}
		} else if line != "" {
			t.Fatalf("padding line %d is not empty: %q", i, line)
		}
	}
	if plain := stripANSI(lines[1]); !strings.HasPrefix(plain, "      SNAKE") {
		t.Fatalf("small board header = %q", plain)
	}
	topBorder := stripANSI(lines[2])
	if !strings.Contains(topBorder, "╭") || !strings.Contains(topBorder, "╮") {
		t.Fatalf("small board top border = %q", topBorder)
	}
	if !strings.Contains(stripANSI(strings.Join(lines, "\n")), "@") {
		t.Fatal("small board did not draw snake head")
	}

	small := RenderLines(g, 48, 8)
	if got := stripANSI(strings.Join(small, "\n")); !strings.Contains(got, "Need 49 x 5, have 48 x 8") {
		t.Fatalf("expected too-small notice below required width:\n%s", got)
	}
}
