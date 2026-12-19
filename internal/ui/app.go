//go:build linux || darwin

package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/giogt/rattle-tui/internal/term"
)

const (
	enterTerminal = "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H" // alternate screen, hide cursor, clear
	leaveTerminal = "\x1b[0m\x1b[?25h\x1b[?1049l"       // reset style, show cursor, main screen
)

type inputEvent struct {
	data []byte
	err  error
}

// Run drives the game on a terminal until the user quits, an error occurs,
// or a termination signal arrives. The terminal is restored on every exit.
func Run(model *Model, in, out *os.File) (err error) {
	inFD := int(in.Fd())
	outFD := int(out.Fd())
	if !term.IsTerminal(inFD) {
		return errors.New("stdin is not a terminal")
	}
	if !term.IsTerminal(outFD) {
		return errors.New("stdout is not a terminal")
	}

	signals := make(chan os.Signal, 8)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGWINCH)
	defer signal.Stop(signals)

	raw, err := term.MakeRaw(inFD)
	if err != nil {
		return err
	}
	defer func() {
		cleanupErr := restoreTerminal(inFD, out, raw)
		if err == nil && cleanupErr != nil {
			err = cleanupErr
		}
	}()

	if _, err := io.WriteString(out, enterTerminal); err != nil {
		return fmt.Errorf("initialize screen: %w", err)
	}

	width, height := terminalSize(outFD)
	model.Resize(width, height)
	if err := writeFrame(out, RenderLines(model.Game(), width, height)); err != nil {
		return err
	}

	done := make(chan struct{})
	defer close(done)

	inputCh := make(chan inputEvent)
	go readInput(in, inputCh, done)

	// Unbuffered: a timer waits to hand its tick to the event loop, and
	// exits through done when the loop shuts down.
	tickCh := make(chan TickRequest)
	scheduleTick := func(req *TickRequest) {
		if req == nil {
			return
		}
		timer := req
		time.AfterFunc(timer.Delay, func() {
			select {
			case tickCh <- *timer:
			case <-done:
			}
		})
	}

	parser := &Parser{}
	for {
		redraw := false

		select {
		case ev := <-inputCh:
			for _, key := range parser.Feed(ev.data) {
				outcome := model.HandleKey(key)
				scheduleTick(outcome.Tick)
				if outcome.Quit {
					return nil
				}
				redraw = redraw || outcome.Redraw
			}
			if ev.err != nil {
				if errors.Is(ev.err, io.EOF) {
					return nil
				}
				return fmt.Errorf("read input: %w", ev.err)
			}

		case req := <-tickCh:
			outcome := model.HandleTick(req.Generation)
			scheduleTick(outcome.Tick)
			redraw = redraw || outcome.Redraw

		case sig := <-signals:
			if sig != syscall.SIGWINCH {
				return nil
			}
			width, height = terminalSize(outFD)
			model.Resize(width, height)
			redraw = true
		}

		if redraw {
			if err := writeFrame(out, RenderLines(model.Game(), model.Width(), model.Height())); err != nil {
				return err
			}
		}
	}
}

func readInput(in *os.File, ch chan<- inputEvent, done <-chan struct{}) {
	buf := make([]byte, 128)
	for {
		n, err := in.Read(buf)
		if n == 0 && err == nil {
			continue
		}

		ev := inputEvent{err: err}
		if n > 0 {
			ev.data = append([]byte(nil), buf[:n]...)
		}
		select {
		case ch <- ev:
		case <-done:
			return
		}
		if err != nil {
			return
		}
	}
}

func terminalSize(fd int) (width, height int) {
	width, height, err := term.GetSize(fd)
	if err != nil || width <= 0 || height <= 0 {
		return 80, 24
	}
	return width, height
}

func writeFrame(out io.Writer, lines []string) error {
	var b strings.Builder
	b.Grow(64 + len(lines)*160)
	b.WriteString(ansiCursorHome)
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(ansiEraseLine)
		b.WriteString(line)
	}
	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("draw screen: %w", err)
	}
	return nil
}

func restoreTerminal(inFD int, out io.Writer, raw *term.State) error {
	_, writeErr := io.WriteString(out, leaveTerminal)
	restoreErr := term.Restore(inFD, raw)
	if restoreErr != nil {
		return restoreErr
	}
	if writeErr != nil {
		return fmt.Errorf("restore screen: %w", writeErr)
	}
	return nil
}
