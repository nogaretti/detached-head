package main

import (
	"errors"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/game"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/run"
)

// play é igual no desktop e no navegador: monta as masmorras e roda o jogo
func play(name string, eras []history.Era, src run.Source) error {
	eras = dungeon.Playable(eras)
	if len(eras) == 0 {
		return errors.New("esse repo não tem nenhum arquivo jogável")
	}
	g, err := game.New(dungeon.Build(eras), src, name)
	if err != nil {
		return err
	}
	ebiten.SetWindowTitle("Detached HEAD — " + name)
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(g)
}
