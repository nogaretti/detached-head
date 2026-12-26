package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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

func (g *Game) drawObjective(dst *ebiten.Image) {
	o := g.run.Objective()
	lines := []textLine{{strings.ToUpper(o.Goal), colOrigin}}
	for _, s := range o.Steps {
		lines = append(lines, textLine{"· " + s, colHUDAccent})
	}
	if o.HasTarget {
		p := g.run.World.Player
		dir := compass(o.Target.X-p.X, o.Target.Y-p.Y)
		lines = append(lines, textLine{fmt.Sprintf("%c  %s", o.Symbol, dir), colPortal})
	}

	pad := g.cellW
	w := 0.0
	for _, l := range lines {
		w = max(w, text.Advance(l.s, g.face))
	}
	x, y := pad, g.cellH*0.5
	g.box(dst, x-pad/2, y-g.cellH*0.2, w+pad, float64(len(lines))*g.cellH+g.cellH*0.4, colBackground, 0.94)
	for _, l := range lines {
		g.print(dst, x, y, l.s, l.c)
		y += g.cellH
	}
}
