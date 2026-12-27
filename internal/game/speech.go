package game

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// O ORIG tem uma voz só: tudo que ele fala no mapa (dica ou conversa) sai no mesmo painel, uma
// coisa por vez, e quem começou termina. Andar, abrir porta ou viajar não corta a fala;
// luta, cutscene e minimapa só pausam.

const (
	speechGap  = 75 // respiro entre uma fala e outra
	speechFade = 20
	speechCols = 62
)

type speech struct {
	pages []string
	i     int
	chars float64
	hold  int
	hint  bool // dica do jogo, e não conversa
}

func (s *speech) page() []rune { return []rune(s.pages[s.i]) }

// quanto tempo a página fica depois de escrita, pelo tamanho do texto
func (s *speech) holdFor() int { return 100 + len(s.page())*2 }

func (g *Game) speak(hint bool, pages ...string) bool {
	if g.tut == nil && g.originSilence() {
		return false
	}
	if g.tut != nil || g.talk != nil || g.quiet > 0 || len(pages) == 0 {
		return false
	}
	g.talk = &speech{pages: pages, hint: hint}
	return true
}

// originSilence: na sala da origem, até o encontro se resolver, só se ouve o seu passo.
// O ORIG ficou do lado de fora.
func (g *Game) originSilence() bool {
	return g.run.OriginVisible() && g.boss() != nil
}

func (g *Game) updateSpeech() {
	if g.originSilence() {
		g.talk = nil
	}
	if g.quiet > 0 {
		g.quiet--
	}
	s := g.talk
	if s == nil || g.run.Battle() != nil || g.showMap {
		return
	}
	text := s.page()
	if before := int(s.chars); before < len(text) {
		s.chars += 0.9
		if int(s.chars)/4 != before/4 && text[before] != ' ' {
			g.sfx.play(sfxBlip)
		}
		return
	}
	if s.hold++; s.hold < s.holdFor() {
		return
	}
	s.i, s.chars, s.hold = s.i+1, 0, 0
	if s.i >= len(s.pages) {
		g.talk, g.quiet = nil, speechGap
	}
}

// speechBase é onde termina o painel de fala; embaixo dele cabe o aviso do enter
func (g *Game) speechBase(dst *ebiten.Image) float64 {
	return float64(dst.Bounds().Dy()) - g.hudHeight() - g.cellH*2
}

func (g *Game) drawSpeech(dst *ebiten.Image) {
	s := g.talk
	if s == nil {
		return
	}
	sw := float64(dst.Bounds().Dx())
	pad := g.cellW * 1.5
	face := math.Floor(g.cellH * 2 / 16)
	maxW := min(sw-g.cellW*4-16*face-pad*3, g.cellW*speechCols)
	lines := g.wrap(string(s.page()), maxW)
	// tamanho fixo de duas linhas: o painel não pula de lugar enquanto ele fala
	h := float64(max(2, len(lines)))*g.cellH + g.ui*8
	w := maxW + 16*face + pad*3
	x, y := (sw-w)/2, g.speechBase(dst)-h

	a := float32(1)
	if last := s.i == len(s.pages)-1; last {
		a = float32(min(1, float64(s.holdFor()-s.hold)/speechFade))
	}
	if a < 1 {
		g.box(dst, x, y, w, h, colPanel, 0.97*a)
	} else {
		g.panel(dst, x, y, w, h, colOrig)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], x+pad, y+(h-16*face)/2, face, nil)
	}
	left := int(s.chars)
	tx, ty := x+pad*2+16*face, y+(h-float64(len(lines))*g.cellH)/2
	for _, l := range lines {
		// quebra o texto inteiro e só depois corta, senão a palavra muda de linha no meio da escrita
		r := []rune(strings.TrimLeft(l, " "))
		n := min(max(left, 0), len(r))
		g.print(dst, tx, ty, string(r[:n]), scaleAlpha(colHUDAccent, a))
		left -= len(r) + 1
		ty += g.cellH
	}
}

// drawSpeaking é o "..." em cima do ORIG no mapa, pra ligar ele ao painel
func (g *Game) drawSpeaking(dst *ebiten.Image) {
	if g.talk == nil || !g.companionHere() {
		return
	}
	u := g.zoom
	w, h := 13*u, 6*u
	x, y := math.Round(g.origSX-w/2), math.Round(g.origSY-h-2*u)
	g.box(dst, x, y, w, h, colPanel, 0.95)
	g.box(dst, x+w/2-u, y+h, 2*u, u, colPanel, 0.95)
	for i := range 3 {
		c := colHUD
		if (g.tick/12)%3 == i {
			c = colOrig
		}
		g.box(dst, x+u*float64(2+i*4), y+2*u, 2*u, 2*u, c, 1)
	}
}
