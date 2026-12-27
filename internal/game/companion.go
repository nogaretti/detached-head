package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/world"
)

// O ORIG anda com você pelo mapa, flutuando um pouco atrás. Na gênese ele para
// e fica esperando: daquele ponto em diante você vai sozinho.
type companion struct {
	x, y float64 // em tiles
	m    *world.Map
	stay bool
}

func (g *Game) updateCompanion() {
	c := &g.orig
	r := g.run
	m := r.World.Map
	if r.Era == 0 && g.storySeen["gênese"] && !r.InFile() {
		c.stay = true
	}
	if r.Era > 0 {
		c.stay = false
	}
	if c.stay {
		return
	}
	fx, fy := g.pl.pos()
	side := -0.9
	if g.pl.flip {
		side = 0.9
	}
	tx, ty := fx+side, fy-0.55
	if c.m != m || math.Abs(tx-c.x)+math.Abs(ty-c.y) > 8 {
		c.x, c.y, c.m = tx, ty, m
		return
	}
	c.x += (tx - c.x) * 0.07
	c.y += (ty - c.y) * 0.07
}

func (g *Game) companionHere() bool {
	return g.orig.m == g.run.World.Map && !(g.run.Won && g.run.Merged && g.outroDone)
}

// desenha o ORIG no mapa e guarda onde ele ficou na tela, pro balão de fala
func (g *Game) drawCompanion(dst *ebiten.Image, ox, oy float64) {
	if !g.companionHere() {
		return
	}
	t := g.tile()
	x := ox + g.orig.x*t
	y := oy + g.orig.y*t + math.Sin(float64(g.tick)/16)*g.zoom*1.5
	g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], x, y, g.zoom, &[4]float32{0.92, 0.92, 0.92, 0.92})
	g.origSX, g.origSY = x+8*g.zoom, y
}

// conversa é o ORIG falando sozinho num balão, sem parar o jogo
type talk struct {
	lines []string
	i     int
	chars float64
	hold  int
}

// chat começa uma conversa (uma vez por partida cada id). Devolve false se não deu pra falar agora.
func (g *Game) chat(id string, lines ...string) bool {
	if g.tut != nil || g.talkSeen[id] || g.talk != nil || len(lines) == 0 {
		return false
	}
	g.talkSeen[id] = true
	g.talk = &talk{lines: lines}
	return true
}

func (g *Game) updateTalk() {
	t := g.talk
	if t == nil {
		return
	}
	text := []rune(t.lines[t.i])
	if int(t.chars) < len(text) {
		before := int(t.chars)
		t.chars += 0.7
		if int(t.chars)/4 != before/4 && text[min(before, len(text)-1)] != ' ' {
			g.sfx.play(sfxBlip)
		}
		return
	}
	t.hold++
	if t.hold < 100+len(text)*2 {
		return
	}
	t.i, t.chars, t.hold = t.i+1, 0, 0
	if t.i >= len(t.lines) {
		g.talk = nil
	}
}

func (g *Game) drawTalk(dst *ebiten.Image) {
	t := g.talk
	if t == nil || !g.companionHere() || g.run.Battle() != nil || g.run.Over() {
		return
	}
	text := []rune(t.lines[t.i])
	shown := string(text[:min(len(text), int(t.chars))])
	maxW := g.cellW * 40
	full := g.wrap(string(text), maxW)
	w := 0.0
	for _, l := range full {
		w = max(w, g.adv(trim(l)))
	}
	pad := g.cellW
	bw, bh := w+pad*2, float64(len(full))*g.cellH+g.ui*6
	sw := float64(dst.Bounds().Dx())
	x := min(max(g.cellW, g.origSX-bw/2), sw-bw-g.cellW)
	y := max(g.cellH*0.5, g.origSY-bh-g.cellH*0.4)
	g.panel(dst, x, y, bw, bh, hex(0xc58fdb))
	// rabinho do balão apontando pro ORIG
	tx := min(max(x+pad, g.origSX), x+bw-pad*2)
	for i := range 3 {
		k := float64(3 - i)
		g.box(dst, tx-k*g.ui, y+bh+float64(i)*g.ui, k*2*g.ui, g.ui, colPanel, 1)
	}
	ly := y + g.ui*3
	for _, l := range g.wrap(shown, maxW) {
		g.print(dst, x+pad, ly, trim(l), colHUDAccent)
		ly += g.cellH
	}
}

func trim(s string) string {
	for len(s) > 0 && s[0] == ' ' {
		s = s[1:]
	}
	return s
}
