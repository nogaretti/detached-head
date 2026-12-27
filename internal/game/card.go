package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/run"
)

const (
	cardFrames = 150
	ruleFrames = 90
)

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
		if g.run.Trait() != run.TraitNone {
			g.cardLeft += ruleFrames // tempo de ler a regra
		}
		g.cardLen = g.cardLeft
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
	msg := []rune(era.Message)
	if len(msg) > 60 {
		msg = append(msg[:60], '…')
	}

	// entra e sai com fade
	alpha := float32(1)
	if t := g.cardLen - g.cardLeft; t < 20 {
		alpha = float32(t) / 20
	} else if g.cardLeft < 40 {
		alpha = float32(g.cardLeft) / 40
	}

	// faixa no lugar da linha do objetivo: não cobre o jogador
	sw := float64(dst.Bounds().Dx())
	h := g.cellH*2 + g.ui*8
	rule := r.Trait()
	if rule != run.TraitNone {
		h += g.cellH
	}
	if alpha > 0.9 {
		g.panel(dst, -g.ui, -g.ui, sw+2*g.ui, h, colOrigin)
	} else {
		g.box(dst, 0, 0, sw, h, colBackground, 0.95*alpha)
	}
	fade := func(c ebitenColor) ebitenColor { return scaleAlpha(c, alpha) }

	g.centered(dst, g.ui*2, title+" · "+era.When.Format("02/01/2006"), fade(colOrigin))
	g.centered(dst, g.ui*2+g.cellH, fmt.Sprintf("%q", string(msg)), fade(colHUDAccent))
	if rule != run.TraitNone {
		g.centered(dst, g.ui*2+g.cellH*2, fit(g, rule.Name()+": "+rule.Rule(), sw-g.cellW*4), fade(colPortal))
	}
}
