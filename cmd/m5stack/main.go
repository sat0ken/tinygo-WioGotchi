//go:build m5stack

// Command m5stack is the firmware for the M5Stack Basic and Gray.
//
//	make flash-m5stack PORT=/dev/ttyUSB0
package main

import (
	"wiogotchi/gopher"
	"wiogotchi/internal/m5stack"
)

var (
	board m5stack.Board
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
