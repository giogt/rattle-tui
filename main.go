//go:build linux || darwin

package main

import (
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/giogt/rattle-tui/internal/game"
	"github.com/giogt/rattle-tui/internal/ui"
)

func main() {
	g := game.New(game.DefaultWidth, game.DefaultHeight, rand.IntN)
	model := ui.NewModel(g)

	if err := ui.Run(model, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "snake:", err)
		os.Exit(1)
	}
}
