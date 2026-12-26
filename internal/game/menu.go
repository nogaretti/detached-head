package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type menuItem struct {
	id    string
	label string
	hint  string // aparece do lado quando o item tá selecionado
}

// CanQuit é false no navegador, onde "sair" só deixaria a tela preta
var CanQuit = true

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

// update devolve o id do item escolhido, ou "" se nada foi escolhido nesse frame
func (m *menu) update() string {
	switch {
	case pressed(ebiten.KeyArrowUp) || pressed(ebiten.KeyK) || pressed(ebiten.KeyW):
		m.cur = (m.cur + len(m.items) - 1) % len(m.items)
	case pressed(ebiten.KeyArrowDown) || pressed(ebiten.KeyJ) || pressed(ebiten.KeyS):
		m.cur = (m.cur + 1) % len(m.items)
	case confirmPressed():
		return m.items[m.cur].id
	}
	return ""
}

func (m *menu) item(id string) *menuItem {
	for i := range m.items {
		if m.items[i].id == id {
			return &m.items[i]
		}
	}
	return nil
}

func withQuit(items []menuItem) []menuItem {
	if CanQuit {
		items = append(items, menuItem{"sair", "sair", ""})
	}
	return items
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
