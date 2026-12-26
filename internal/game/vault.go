package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/world"
)

// acompanha os blocos do cofre pra eles deslizarem quando empurrados
func (g *Game) trackBoxes() {
	v := g.run.Vault()
	if v == nil {
		g.boxes, g.boxMap = nil, nil
		return
	}
	if g.boxMap != v.Map || len(g.boxes) != len(v.Boxes) {
		g.boxes, g.boxMap = make([]mover, len(v.Boxes)), v.Map
		for i, b := range v.Boxes {
			g.boxes[i] = mover{at: b, m: v.Map}
		}
		g.wasSolved = v.Solved
	}
	for i, b := range v.Boxes {
		if g.boxes[i].track(b, v.Map) {
			g.dust(g.boxes[i].fx, g.boxes[i].fy)
		}
		g.boxes[i].update()
	}
	if v.Solved && !g.wasSolved {
		g.flash = flashFrames / 2
		for _, p := range v.Gate {
			g.burst(float64(p.X*art.TileSize+8), float64(p.Y*art.TileSize+8), 14, art.Palette['t'], 1.2, 30)
		}
	}
	g.wasSolved = v.Solved
}

// marcadores e testes ficam no chão, os blocos por cima
func (g *Game) drawVault(dst *ebiten.Image, ox, oy float64) {
	v := g.run.Vault()
	if v == nil {
		return
	}
	t := g.tile()
	at := func(p world.Pos) (float64, float64) { return ox + float64(p.X)*t, oy + float64(p.Y)*t }
	for _, p := range v.Goals {
		x, y := at(p)
		g.drawSprite(dst, g.art.Mark, x, y, g.zoom, nil)
	}
	for i, p := range v.Plates {
		x, y := at(p)
		img := g.art.TestFail
		if v.Lit[i] {
			img = g.art.TestPass
		}
		g.drawSprite(dst, img, x, y, g.zoom, nil)
	}
	for i := range v.Boxes {
		mv := &g.boxes[i]
		fx, fy := mv.pos()
		img := g.art.Block
		if v.GoalAt(v.Boxes[i]) {
			img = g.art.BlockDone
		}
		g.drawSprite(dst, img, ox+fx*t, oy+fy*t, g.zoom, nil)
	}
}
