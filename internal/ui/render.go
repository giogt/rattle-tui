package ui

import (
	"fmt"
	"strings"

	"github.com/giogt/rattle-tui/internal/game"
)

const (
	// BoardWidth and BoardHeight are the playfield dimensions in cells.
	BoardWidth  = game.DefaultWidth
	BoardHeight = game.DefaultHeight

	// MinTerminalWidth and MinTerminalHeight are the smallest terminal that
	// can show the standard 30 x 18 board without clipping.
	MinTerminalWidth  = BoardWidth*2 + 2          // two columns per cell plus borders
	MinTerminalHeight = 1 + (BoardHeight + 2) + 1 // header, bordered board, footer
)

const (
	sgrReset       = "\x1b[0m"
	sgrTitle       = "\x1b[1;92m" // bold bright green
	sgrSpeed       = "\x1b[36m"   // cyan
	sgrScore       = "\x1b[1m"    // bold
	sgrBorder      = "\x1b[90m"   // bright black
	sgrHead        = "\x1b[1;92m" // bold bright green
	sgrBody        = "\x1b[32m"   // green
	sgrFood        = "\x1b[1;91m" // bold bright red
	sgrHint        = "\x1b[36m"   // cyan
	sgrControls    = "\x1b[90m"   // bright black
	sgrPaused      = "\x1b[1;93m" // bold bright yellow
	sgrWin         = "\x1b[1;92m" // bold bright green
	sgrGameOver    = "\x1b[1;91m" // bold bright red
	ansiEraseLine  = "\x1b[2K"
	ansiCursorHome = "\x1b[H"
)

// RenderLines returns exactly height lines representing the full screen for
// the current game and terminal size. When the terminal is too small for the
// game's board, it returns a centered resize notice instead of clipping.
func RenderLines(g *game.Game, width, height int) []string {
	if height <= 0 {
		return nil
	}
	if width <= 0 {
		return make([]string, height)
	}

	requiredWidth, requiredHeight := requiredSize(g)
	if width < requiredWidth || height < requiredHeight {
		return tooSmallLines(width, height, requiredWidth, requiredHeight)
	}

	content := contentLines(g, requiredWidth)
	lines := make([]string, height)
	top := (height - requiredHeight) / 2
	leftPad := strings.Repeat(" ", (width-requiredWidth)/2)
	for i, line := range content {
		lines[top+i] = leftPad + line
	}
	return lines
}

// requiredSize accounts for the board and the widest header or footer text.
// For the standard 30 x 18 board this is always MinTerminalWidth by
// MinTerminalHeight.
func requiredSize(g *game.Game) (width, height int) {
	width = g.Width()*2 + 2

	title, speed, score := headerText(g)
	headerWidth := len(title) + len(speed) + 1 + len(score)
	if headerWidth > width {
		width = headerWidth
	}
	footer, _ := footerText(g.State(), g.Win())
	if len(footer) > width {
		width = len(footer)
	}

	height = 1 + (g.Height() + 2) + 1
	return width, height
}

func tooSmallLines(width, height, requiredWidth, requiredHeight int) []string {
	lines := make([]string, height)
	if width <= 0 || height <= 0 {
		return lines
	}

	message := []string{
		"Terminal too small",
		fmt.Sprintf("Need %d x %d, have %d x %d", requiredWidth, requiredHeight, width, height),
		"Resize, or press q to quit",
	}

	top := (height - len(message)) / 2
	if top < 0 {
		top = 0
	}
	for i, text := range message {
		row := top + i
		if row >= height {
			break
		}
		if len(text) > width {
			text = text[:width]
		}
		pad := (width - len(text)) / 2
		lines[row] = strings.Repeat(" ", pad) + text
	}
	return lines
}

func contentLines(g *game.Game, width int) []string {
	lines := make([]string, 0, g.Height()+4)
	lines = append(lines, headerLine(g, width))
	lines = append(lines, boardLines(g, width)...)
	lines = append(lines, footerLine(g, width))
	return lines
}

func headerText(g *game.Game) (title, speed, score string) {
	title = " SNAKE"
	speed = "  Speed: " + g.Speed().String()
	score = fmt.Sprintf("Score: %d ", g.Score())
	return title, speed, score
}

func headerLine(g *game.Game, width int) string {
	title, speed, score := headerText(g)
	gap := width - len(title) - len(speed) - len(score)
	if gap < 1 {
		gap = 1
	}
	return sgrTitle + title + sgrReset +
		sgrSpeed + speed + sgrReset +
		strings.Repeat(" ", gap) +
		sgrScore + score + sgrReset
}

// centerLine centers text (which may contain ANSI styles) in width columns.
// visibleLen is the plain-text length of text.
func centerLine(text string, visibleLen, width int) string {
	if visibleLen >= width {
		return text
	}
	left := (width - visibleLen) / 2
	right := width - visibleLen - left
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

func boardLines(g *game.Game, width int) []string {
	contentWidth := g.Width() * 2
	borderWidth := contentWidth + 2
	lines := make([]string, 0, g.Height()+2)
	border := func(s string) string { return sgrBorder + s + sgrReset }

	lines = append(lines, centerLine(
		border("╭"+strings.Repeat("─", contentWidth)+"╮"),
		borderWidth,
		width,
	))

	snake := g.Snake()
	head := snake[0]
	body := make(map[game.Point]struct{}, len(snake)-1)
	for _, p := range snake[1:] {
		body[p] = struct{}{}
	}
	food, hasFood := g.Food()

	for y := 0; y < g.Height(); y++ {
		var row strings.Builder
		row.Grow(contentWidth + 64)
		for x := 0; x < g.Width(); x++ {
			p := game.Point{X: x, Y: y}
			switch {
			case p == head:
				row.WriteString(sgrHead + "@" + sgrReset + " ")
			case hasFood && p == food:
				row.WriteString(sgrFood + "*" + sgrReset + " ")
			default:
				if _, ok := body[p]; ok {
					row.WriteString(sgrBody + "o" + sgrReset + " ")
				} else {
					row.WriteString("  ")
				}
			}
		}
		lines = append(lines, centerLine(
			border("│")+row.String()+border("│"),
			borderWidth,
			width,
		))
	}

	lines = append(lines, centerLine(
		border("╰"+strings.Repeat("─", contentWidth)+"╯"),
		borderWidth,
		width,
	))
	return lines
}

func footerText(state game.State, win bool) (text, style string) {
	switch state {
	case game.StateReady:
		return "Arrows / WASD to start  |  Tab: speed  |  q: quit", sgrHint
	case game.StatePlaying:
		return "p: pause  r: restart  Tab: speed  |  q: quit", sgrControls
	case game.StatePaused:
		return "PAUSED - press p or space to resume  |  Tab: speed", sgrPaused
	case game.StateGameOver:
		if win {
			return "You win! r: restart  Tab: speed  q: quit", sgrWin
		}
		return "Game over! r: restart  Tab: speed  q: quit", sgrGameOver
	default:
		return "", sgrReset
	}
}

func footerLine(g *game.Game, width int) string {
	text, style := footerText(g.State(), g.Win())
	return centerLine(style+text+sgrReset, len(text), width)
}
