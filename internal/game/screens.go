package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type textLine struct {
	s string
	c color.Color
}

func (g *Game) stats() string {
	r := g.run
	return fmt.Sprintf("%s · %d bugs eliminados · %d paradoxos · %d turnos", r.Rank(), r.Kills, r.Paradox, r.World.Turn)
}

func (g *Game) drawDeath(dst *ebiten.Image) {
	r := g.run
	g.drawScreen(dst, 0.85, 6, []textLine{
		{"Segmentation fault (core dumped)", colMonster},
		{"", nil},
		{fmt.Sprintf("voce chegou ate a era %d de %d", r.Era, len(r.Levels)-1), colHUDAccent},
		{g.stats(), colHUD},
		{"", nil},
		{"r tentar de novo · esc menu", colHUD},
	})
}

func (g *Game) drawEnding(dst *ebiten.Image) {
	r := g.run
	first := r.Levels[0].Era
	short := first.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	cracks := []string{"voce quase nao tocou no passado.", "mas alguem precisava ter escrito o primeiro bug."}
	if r.Paradox > 1 {
		cracks = []string{fmt.Sprintf("%d paradoxos.", r.Paradox), "cada viagem deixou uma rachadura no tempo."}
	}

	g.drawScreen(dst, 0.9, 50, []textLine{
		{fmt.Sprintf("commit inicial  %s  %q", short, first.Message), colOrigin},
		{"", nil},
		{"voce encontrou a origem do repositorio.", colHUDAccent},
		{"e nela, o primeiro bug.", colHUDAccent},
		{"", nil},
		{"git blame aponta pra voce.", colMonster},
		{"", nil},
		{cracks[0], colHUD},
		{cracks[1], colHUD},
		{"os glitches que voce cacou nasceram das suas viagens.", colHUD},
		{"o bug que corrompeu esse historico sempre foi voce.", colGlitch},
		{"", nil},
		{g.stats(), colHUD},
		{"r jogar de novo · esc menu", colHUD},
	})
}

// escurece a tela e mostra as linhas no centro, uma de cada vez (every = frames por linha)
func (g *Game) drawScreen(dst *ebiten.Image, dark float32, every int, lines []textLine) {
	g.tint(dst, colBackground, min(dark, float32(g.overFrames)/40*dark))

	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	y := sh/2 - float64(len(lines))*g.cellH/2
	shown := g.overFrames / every
	for i, l := range lines {
		if i > shown {
			break
		}
		if l.s != "" {
			g.print(dst, (sw-text.Advance(l.s, g.face))/2, y, l.s, l.c)
		}
		y += g.cellH
	}
}
