package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

// drawMenu desenha os itens como botões, com o personagem do lado do escolhido
func (g *Game) drawMenu(dst *ebiten.Image, m *menu, y float64) {
	sw := float64(dst.Bounds().Dx())
	widest := 0.0
	for _, it := range m.items {
		widest = max(widest, g.adv(it.label))
	}
	bw := widest + g.cellW*6
	bh := g.cellH + g.ui*8
	x := (sw - bw) / 2

	for i, it := range m.items {
		accent, fg := colPanelLight, colHUD
		if i == m.cur {
			accent, fg = colPlayer, colPlayer
		}
		g.panel(dst, x, y, bw, bh, accent)
		g.print(dst, x+(bw-g.adv(it.label))/2, y+g.ui*4, it.label, fg)
		if i == m.cur {
			s := g.cellH / 16
			bob := 0.0
			if (g.tick/20)%2 == 0 {
				bob = -s
			}
			g.drawSprite(dst, g.art.Hero(), x-g.cellH-g.cellW, y+g.ui*4+bob, s, nil)
			if it.hint != "" && x+bw+g.cellW+g.adv(it.hint) < sw {
				g.print(dst, x+bw+g.cellW, y+g.ui*4, it.hint, colHUD)
			}
		}
		y += bh + g.ui*4
	}
}
