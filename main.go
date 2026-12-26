package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/game"
	"github.com/nogaretti/detached-head/internal/world"
)

func main() {
	m, start, err := world.Parse(game.DemoMap)
	if err != nil {
		log.Fatal(err)
	}

	g, err := game.New(&world.World{Map: m, Player: start})
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowTitle("Detached HEAD")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
