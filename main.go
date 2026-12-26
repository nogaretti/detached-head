package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/game"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func main() {
	n := flag.Int("eras", 8, "em quantas eras dividir o historico")
	demo := flag.Bool("demo", false, "usa o mapa fixo de teste")
	flag.Usage = func() {
		fmt.Println("uso: detached-head [flags] [caminho do repo]")
		flag.PrintDefaults()
	}
	flag.Parse()

	repo := "."
	if flag.NArg() > 0 {
		repo = flag.Arg(0)
	}

	levels, err := loadLevels(repo, *n, *demo)
	if err != nil {
		log.Fatal(err)
	}

	g, err := game.New(levels, len(levels)-1)
	if err != nil {
		log.Fatal(err)
	}

	title := "Detached HEAD"
	if !*demo {
		abs, _ := filepath.Abs(repo)
		title += " — " + filepath.Base(abs)
	}
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

func loadLevels(repo string, n int, demo bool) ([]dungeon.Level, error) {
	if demo {
		m, start, err := world.Parse(game.DemoMap)
		if err != nil {
			return nil, err
		}
		return []dungeon.Level{{Map: m, Start: start}}, nil
	}

	fmt.Println("lendo o historico de", repo, "...")
	eras, err := history.LoadEras(repo, n)
	if err != nil {
		return nil, err
	}
	return dungeon.Build(eras), nil
}
