package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/nogaretti/detached-head/internal/world"
)

// setas, wasd e hjkl (com yubn nas diagonais, igual roguelike clássico)
// numa lista, e não num map, pra duas teclas no mesmo frame darem sempre o mesmo resultado
var moveKeys = []struct {
	key ebiten.Key
	dir world.Pos
}{
	{ebiten.KeyArrowUp, world.Up},
	{ebiten.KeyW, world.Up},
	{ebiten.KeyK, world.Up},
	{ebiten.KeyArrowDown, world.Down},
	{ebiten.KeyS, world.Down},
	{ebiten.KeyJ, world.Down},
	{ebiten.KeyArrowLeft, world.Left},
	{ebiten.KeyA, world.Left},
	{ebiten.KeyH, world.Left},
	{ebiten.KeyArrowRight, world.Right},
	{ebiten.KeyD, world.Right},
	{ebiten.KeyL, world.Right},
	{ebiten.KeyY, world.Up.Add(world.Left)},
	{ebiten.KeyU, world.Up.Add(world.Right)},
	{ebiten.KeyB, world.Down.Add(world.Left)},
	{ebiten.KeyN, world.Down.Add(world.Right)},
}

const (
	repeatDelay = 12 // frames segurando até começar a repetir
	repeatEvery = 5
)

// pressed é true no frame em que a tecla desce e depois repete enquanto ela fica segurada
func pressed(k ebiten.Key) bool {
	if inpututil.IsKeyJustPressed(k) {
		return true
	}
	d := inpututil.KeyPressDuration(k)
	return d > repeatDelay && (d-repeatDelay)%repeatEvery == 0
}

func readMove() (world.Pos, bool) {
	for _, m := range moveKeys {
		if pressed(m.key) {
			return m.dir, true
		}
	}
	return world.Pos{}, false
}

// menuDir é a seta apertada nesse frame, pra andar num menu em tabela
func menuDir() (dx, dy int) {
	d, ok := readMove()
	if !ok || (d.X != 0 && d.Y != 0) {
		return 0, 0
	}
	return d.X, d.Y
}
