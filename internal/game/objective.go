package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// box desenha um retângulo semi-transparente
func (g *Game) box(dst *ebiten.Image, x, y, w, h float64, c color.RGBA, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorScale.Scale(float32(c.R)/255*alpha, float32(c.G)/255*alpha, float32(c.B)/255*alpha, alpha)
	dst.DrawImage(g.pixel, op)
}

// compass diz pra que lado fica o alvo, tipo "12↑ 30→"
func compass(dx, dy int) string {
	var parts []string
	if dy < 0 {
		parts = append(parts, fmt.Sprintf("%d↑", -dy))
	} else if dy > 0 {
		parts = append(parts, fmt.Sprintf("%d↓", dy))
	}
	if dx < 0 {
		parts = append(parts, fmt.Sprintf("%d←", -dx))
	} else if dx > 0 {
		parts = append(parts, fmt.Sprintf("%d→", dx))
	}
	if len(parts) == 0 {
		return "aqui!"
	}
	return strings.Join(parts, " ")
}

// sprite do que a bússola tá apontando
func (g *Game) targetSprite(sym rune) *ebiten.Image {
	switch sym {
	case '¤':
		return g.art.Hash
	case '◊':
		return g.art.Origin
	case 'Ω':
		return g.art.Portal[0]
	case '>':
		return g.art.StairsDown
	case '<':
		return g.art.StairsUp
	case '#':
		return g.art.VaultDoor
	case '?':
		return g.art.Orig[0]
	}
	return g.art.Bug(g.run.File(), false, false)
}

func (g *Game) drawObjective(dst *ebiten.Image) {
	o := g.run.Objective()
	lines := []textLine{{strings.ToUpper(o.Goal), colOrigin}}
	for _, s := range o.Steps {
		lines = append(lines, textLine{"· " + s, colHUDAccent})
	}
	if o.HasTarget {
		p := g.run.World.Player
		lines = append(lines, textLine{"   " + compass(o.Target.X-p.X, o.Target.Y-p.Y), colPortal})
	}

	pad := g.cellW
	w := 0.0
	for _, l := range lines {
		w = max(w, g.adv(l.s))
	}
	x, y := pad, g.cellH*0.5
	h := float64(len(lines))*g.cellH + g.ui*6
	g.panel(dst, x-pad/2, y-g.ui*3, w+pad*1.5, h, colOrigin)
	for i, l := range lines {
		g.print(dst, x, y, l.s, l.c)
		if o.HasTarget && i == len(lines)-1 {
			g.iconBig(dst, g.targetSprite(o.Symbol), x, y)
		}
		y += g.cellH
	}
}
