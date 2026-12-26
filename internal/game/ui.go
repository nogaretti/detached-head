package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	colPanel      = hex(0x12131b)
	colPanelEdge  = hex(0x07080c)
	colPanelLight = hex(0x2a2d40)
)

// panel é a moldura padrão da interface: borda escura, fundo, uma linha de destaque em cima
// e os cantos "comidos", pra ficar com cara de pixel art.
func (g *Game) panel(dst *ebiten.Image, x, y, w, h float64, accent color.RGBA) {
	u := g.ui
	g.box(dst, x+u, y, w-2*u, h, colPanelEdge, 1)
	g.box(dst, x, y+u, w, h-2*u, colPanelEdge, 1)
	g.box(dst, x+u, y+u, w-2*u, h-2*u, colPanel, 0.97)
	g.box(dst, x+2*u, y+u, w-4*u, u, accent, 1)
	g.box(dst, x+u, y+2*u, u, h-4*u, colPanelLight, 1)
}

// keycap desenha uma tecla, tipo [ENTER], e devolve a largura
func (g *Game) keycap(dst *ebiten.Image, x, y float64, label string) float64 {
	u := g.ui
	w := g.adv(label) + 4*u
	h := g.cellH
	g.box(dst, x, y+u, w, h-u, colPanelEdge, 1)
	g.box(dst, x+u, y, w-2*u, h-2*u, hex(0xd8dbe6), 1)
	g.box(dst, x+u, y+h-3*u, w-2*u, u*2, hex(0x8a90a8), 1)
	g.print(dst, x+2*u, y-u, label, colPanelEdge)
	return w
}

// meter é a barra de vida em pixel: borda escura, fundo e o preenchido
func (g *Game) meter(dst *ebiten.Image, x, y, w float64, cur, total int, c color.RGBA) {
	u := g.ui
	h := g.cellH * 0.55
	y += (g.cellH - h) / 2
	g.box(dst, x, y, w, h, colPanelEdge, 1)
	g.box(dst, x+u, y+u, w-2*u, h-2*u, hex(0x22253a), 1)
	if total > 0 && cur > 0 {
		fill := (w - 2*u) * float64(min(cur, total)) / float64(total)
		g.box(dst, x+u, y+u, fill, h-2*u, c, 1)
		g.box(dst, x+u, y+u, fill, u, hex(0xffffff), 0.25) // brilho em cima
	}
}

// icon desenha um ícone 8x8 alinhado com uma linha de texto
func (g *Game) icon(dst *ebiten.Image, img *ebiten.Image, x, y float64) float64 {
	s := g.ui
	size := 8 * s
	g.drawSprite(dst, img, x, y+(g.cellH-size)/2, s, nil)
	return size
}

// iconBig desenha um sprite 16x16 do tamanho de uma linha de texto
func (g *Game) iconBig(dst *ebiten.Image, img *ebiten.Image, x, y float64) float64 {
	s := g.cellH / 16
	g.drawSprite(dst, img, x, y, s, nil)
	return 16 * s
}
