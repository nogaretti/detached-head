package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const cardFrames = 150

// letreiro que aparece quando o jogador chega numa era nova
func (g *Game) updateCard() {
	if g.cardLeft > 0 {
		g.cardLeft--
	}
	// no reflog a era já mudou, mas o letreiro espera ele sair de lá
	if g.run.InReflog() {
		return
	}
	if g.run.Era != g.cardEra {
		g.cardEra = g.run.Era
		g.cardLeft = cardFrames
	}
}

func (g *Game) drawCard(dst *ebiten.Image) {
	if g.cardLeft == 0 || g.run.InReflog() {
		return
	}
	r := g.run
	era := r.Levels[r.Era].Era
	title := fmt.Sprintf("ERA %d", r.Era)
	switch r.Era {
	case len(r.Levels) - 1:
		title = "HEAD"
	case 0:
		title = "GÊNESE · o primeiro commit"
	}
	msg := era.Message
	if len(msg) > 60 {
		msg = msg[:60] + "…"
	}
	short := era.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	// entra e sai com fade
	alpha := float32(1)
	if t := cardFrames - g.cardLeft; t < 20 {
		alpha = float32(t) / 20
	} else if g.cardLeft < 40 {
		alpha = float32(g.cardLeft) / 40
	}

	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	y := sh * 0.28
	g.box(dst, 0, y-g.cellH*0.8, sw, g.cellH*6.2, colBackground, 0.95*alpha)
	fade := func(c ebitenColor) ebitenColor { return scaleAlpha(c, alpha) }

	op := &text.DrawOptions{}
	op.GeoM.Translate((sw-text.Advance(title, g.midFace))/2, y)
	op.ColorScale.ScaleWithColor(fade(colOrigin))
	text.Draw(dst, title, g.midFace, op)

	y += g.cellH * 2.4
	g.centered(dst, y, fmt.Sprintf("%s · %s", short, era.When.Format("02/01/2006")), fade(colHUD))
	g.centered(dst, y+g.cellH*1.2, fmt.Sprintf("%q", msg), fade(colHUDAccent))
}
