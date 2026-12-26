package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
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
		{fmt.Sprintf("você chegou até a era %d de %d", r.Era, len(r.Levels)-1), colHUDAccent},
		{g.stats(), colHUD},
		{"", nil},
		{"r tentar de novo · esc menu", colHUD},
	}, g.art.Mirror[art.ViewDown][art.FrameIdle], colMonster)
}

func (g *Game) drawEnding(dst *ebiten.Image) {
	r := g.run
	first := r.Levels[0].Era
	short := first.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	cracks := []string{"você quase não tocou no passado.", "mas alguém precisava ter escrito o primeiro bug."}
	if r.Paradox > 1 {
		cracks = []string{fmt.Sprintf("%d paradoxos.", r.Paradox), "cada viagem deixou uma rachadura no tempo."}
	}

	g.drawScreen(dst, 0.9, 50, []textLine{
		{fmt.Sprintf("commit inicial  %s  %q", short, first.Message), colOrigin},
		{"", nil},
		{"você encontrou a origem do repositório.", colHUDAccent},
		{"e nela, o primeiro bug.", colHUDAccent},
		{"", nil},
		{"git blame aponta pra você.", colMonster},
		{"", nil},
		{cracks[0], colHUD},
		{cracks[1], colHUD},
		{"os glitches que você caçou nasceram das suas viagens.", colHUD},
		{"o bug que corrompeu esse histórico sempre foi você.", colGlitch},
		{"", nil},
		{g.stats(), colHUD},
		{"r jogar de novo · esc menu", colHUD},
	}, g.art.Glitch, colGlitch)
}

// escurece a tela e mostra as linhas no centro, uma de cada vez (every = frames por linha)
func (g *Game) drawScreen(dst *ebiten.Image, dark float32, every int, lines []textLine, hero *ebiten.Image, accent color.RGBA) {
	g.tint(dst, colBackground, min(dark, float32(g.overFrames)/40*dark))

	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	w := 0.0
	for _, l := range lines {
		w = max(w, g.adv(l.s))
	}
	w = min(sw-g.cellW*2, w+g.cellW*6)
	h := float64(len(lines))*g.cellH + g.cellH*2
	y := sh/2 - h/2 + g.cellH*2

	// personagem grande em cima do painel
	hs := math.Floor(g.cellH * 3 / 16)
	g.drawSprite(dst, hero, (sw-16*hs)/2, y-16*hs-g.cellH*0.5+g.bob(0)*hs/g.zoom, hs, nil)
	if g.overFrames > 10 {
		g.panel(dst, (sw-w)/2, y-g.cellH, w, h, accent)
	}
	shown := g.overFrames / every
	for i, l := range lines {
		if i > shown {
			break
		}
		if l.s != "" {
			g.print(dst, (sw-g.adv(l.s))/2, y, l.s, l.c)
		}
		y += g.cellH
	}
}
