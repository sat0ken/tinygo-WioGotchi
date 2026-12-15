//go:build wioterminal

// Command wiogotchi is the Wio Terminal firmware.
//
//	tinygo flash -target=wioterminal ./cmd/wiogotchi
package main

import (
	"wiogotchi/gopher"
	"wiogotchi/internal/wio"
)

var (
	board wio.Board
	game  gopher.Game
)

func main() {
	board.Init()
	game.Setup(&board)
	for {
		board.Poll()
		game.Loop()
	}
}
