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
	// ele só entra na sala da origem pra tentar impedir o merge, e daí sobe junto
	if r.Era > 0 || r.Returning || g.storySeen["boss-merge"] {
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

// chat começa uma conversa (uma vez por partida cada id). Devolve false se não deu pra falar agora.
func (g *Game) chat(id string, lines ...string) bool {
	if g.talkSeen[id] || !g.speak(false, lines...) {
		return false
	}
	g.talkSeen[id] = true
	return true
}
