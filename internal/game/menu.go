package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type menuItem struct {
	label string
	hint  string // aparece do lado quando o item tá selecionado
}

type menu struct {
	items []menuItem
	cur   int
}

func confirmPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace)
}

func backPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyQ)
}

// update devolve o índice escolhido, ou -1 se nada foi escolhido nesse frame
func (m *menu) update() int {
	switch {
	case pressed(ebiten.KeyArrowUp) || pressed(ebiten.KeyK) || pressed(ebiten.KeyW):
		m.cur = (m.cur + len(m.items) - 1) % len(m.items)
	case pressed(ebiten.KeyArrowDown) || pressed(ebiten.KeyJ) || pressed(ebiten.KeyS):
		m.cur = (m.cur + 1) % len(m.items)
	case confirmPressed():
		return m.cur
	}
	return -1
}

// draw desenha o menu centralizado a partir da linha y (em pixels)
func (g *Game) drawMenu(dst *ebiten.Image, m *menu, y float64) {
	sw := float64(dst.Bounds().Dx())
	widest := 0.0
	for _, it := range m.items {
		widest = max(widest, text.Advance("> "+it.label, g.face))
	}
	x := (sw - widest) / 2

	for i, it := range m.items {
		if i == m.cur {
			g.print(dst, x, y, "> "+it.label, colPlayer)
			if it.hint != "" {
				g.print(dst, x+widest+g.cellW*2, y, it.hint, colHUD)
			}
		} else {
			g.print(dst, x, y, "  "+it.label, colHUD)
		}
		y += g.cellH * 1.3
	}
}
