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
	return fmt.Sprintf("%s · %s · %d no stash · %s · %d turnos", r.Rank(), plural(r.Kills, "bug eliminado", "bugs eliminados"),
		r.Stashes, plural(r.Paradox, "paradoxo", "paradoxos"), r.World.Turn)
}

func (g *Game) drawDeath(dst *ebiten.Image) {
	r := g.run
	g.drawScreen(dst, 0.85, 6, []textLine{
		{"Segmentation fault (core dumped)", colMonster},
		{"", nil},
		{fmt.Sprintf("você chegou até a era %d de %d", r.Era, len(r.Levels)-1), colHUDAccent},
		{g.stats(), colHUD},
		{"", nil},
		{"ORIG_HEAD: levanta. eu guardei onde você tava.", hex(0xc58fdb)},
		{"r tentar de novo · esc menu", colHUD},
	}, g.art.Mirror[art.ViewDown][art.FrameIdle], colMonster)
}

func (g *Game) drawEnding(dst *ebiten.Image) {
	r := g.run
	if !g.outroDone {
		g.drawScreen(dst, 0.7, 1000, []textLine{{"git blame aponta pra você.", colMonster}}, g.art.Glitch, colGlitch)
		return
	}
	first := r.Levels[0].Era
	short := first.Hash
	if len(short) > 7 {
		short = short[:7]
	}
	origin := textLine{fmt.Sprintf("commit inicial  %s  %q", short, first.Message), colOrigin}

	switch {
	case r.Merged && r.Paradox == 0:
		g.drawScreen(dst, 0.9, 30, []textLine{
			{"HEAD REATADO", colPortal},
			{"", nil},
			origin,
			{"você foi até a origem e trouxe todo mundo de volta.", colHUDAccent},
			{"o loop quebrou. ORIG_HEAD não tem mais o que guardar.", colHUDAccent},
			{"", nil},
			{g.stats(), colHUD},
			{"r jogar de novo · esc menu", colHUD},
		}, g.art.Hero(), colPortal)
	case r.Merged:
		g.drawScreen(dst, 0.9, 30, []textLine{
			{"MERGE COM CONFLITOS", colOrigin},
			{"", nil},
			origin,
			{"você lembra de tudo. mas o histórico ficou com " + plural(r.Paradox, "paradoxo", "paradoxos") + ".", colHUDAccent},
			{plural(r.Closed, "buraco fechado", "buracos fechados") + " na subida. quem usa o git stash não abre nenhum.", colHUD},
			{"", nil},
			{g.stats(), colHUD},
			{"r jogar de novo · esc menu", colHUD},
		}, g.art.Hero(), colOrigin)
	default:
		g.drawScreen(dst, 0.9, 30, []textLine{
			{"O LOOP CONTINUA", colGlitch},
			{"", nil},
			origin,
			{plural(r.Paradox, "paradoxo", "paradoxos") + ", contando HEAD@{1}. o pager vai tocar de novo às 03:12.", colHUDAccent},
			{"ele pediu pra você não juntar os dois. pensa em por quê.", colHUD},
			{"", nil},
			{g.stats(), colHUD},
			{"r jogar de novo · esc menu", colHUD},
		}, g.art.Glitch, colGlitch)
	}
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
