package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

// A tela de exploração mostra o mínimo: uma linha em cima (o que fazer e pra que lado) e uma
// embaixo (era e vida). O resto aparece quando muda e some sozinho; na pausa tem tudo.

const (
	toastFrames  = 60 * 4
	detailFrames = 60 * 5
	changeFrames = 60 * 4
	toastRush    = 80
	maxToasts    = 3
)

type toast struct {
	text string
	left int
}

type hud struct {
	said        int // quantas mensagens da partida já viraram aviso
	toasts      []toast
	goal        string // último objetivo mostrado por extenso
	detailLeft  int
	paradox     int
	paradoxLeft int
}

func (g *Game) updateHUD() {
	h, r := &g.hud, g.run
	if r.Battle() != nil {
		return // os avisos esperam a luta acabar
	}
	// uma mensagem por vez; com outra na fila a da frente sai mais cedo
	if len(h.toasts) > 0 {
		if h.toasts[0].left--; len(h.toasts) > 1 {
			h.toasts[0].left = min(h.toasts[0].left, toastRush)
		}
		if h.toasts[0].left <= 0 {
			h.toasts = h.toasts[1:]
		}
	}
	if n := r.Said - h.said; n > 0 {
		for _, msg := range lastN(r.Log, min(n, maxToasts)) {
			h.toasts = append(h.toasts, toast{msg, toastFrames})
		}
		h.toasts = h.toasts[max(0, len(h.toasts)-maxToasts):]
		h.said = r.Said
	}

	o := r.Objective()
	key := o.Goal + fmt.Sprint(o.Steps)
	if key != h.goal {
		h.goal, h.detailLeft = key, detailFrames
	}
	// o detalhe espera a vez dele: não conta enquanto o letreiro ou uma dica tá na frente
	if h.detailLeft > 0 && g.cardLeft == 0 && !g.hinting() {
		h.detailLeft--
	}

	if r.Paradox != h.paradox {
		h.paradox, h.paradoxLeft = r.Paradox, changeFrames
	}
	if h.paradoxLeft > 0 {
		h.paradoxLeft--
	}
}

func (g *Game) hudHeight() float64 { return g.cellH + g.ui*6 }

func (g *Game) drawHUD(dst *ebiten.Image) {
	r := g.run
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	top := sh - g.hudHeight()
	g.panel(dst, 0, top, sw, sh-top, colPortal)
	x, y := g.cellW*1.5, top+g.ui*3
	gap := g.cellW * 2

	tag := g.eraTag()
	if r.InReflog() {
		tag = "REFLOG"
	}
	g.print(dst, x, y, tag, colHUDAccent)
	x += g.adv(tag) + gap

	hpColor := colHP
	if r.HP*3 < r.MaxHP() {
		hpColor = colMonster
	}
	x += g.icon(dst, g.art.Heart, x, y) + g.ui*2
	barW := g.cellW * 10
	g.meter(dst, x, y, barW, r.HP, r.MaxHP(), hpColor)
	x += barW + g.ui*3
	hp := fmt.Sprintf("%d/%d", r.HP, r.MaxHP())
	g.print(dst, x, y, hp, hpColor)
	x += g.adv(hp) + gap

	if g.tut == nil {
		x += g.iconBig(dst, g.art.Mug(), x, y) + g.ui*2
		cups, c := fmt.Sprint(r.Coffee), colHUDAccent
		if r.Coffee == 0 {
			c = colMonster
		}
		g.print(dst, x, y, cups, c)
		x += g.adv(cups) + gap
	}

	if r.Era > 0 && !r.InReflog() && !r.Returning && r.HasKey() {
		x += g.iconBig(dst, g.art.Hash, x, y) + g.ui*2
		g.print(dst, x, y, "hash", colOrigin)
		x += g.adv("hash") + gap
	}
	if g.hud.paradoxLeft > 0 && r.Paradox > 0 {
		x += g.iconBig(dst, g.art.Glitch, x, y) + g.ui*2
		label := plural(r.Paradox, "paradoxo", "paradoxos")
		g.print(dst, x, y, label, colGlitch)
		x += g.adv(label) + gap
	}

	// o que acabou de acontecer, no canto direito da barra
	if len(g.hud.toasts) > 0 {
		t := g.hud.toasts[0]
		msg := fit(g, t.text, sw-x-g.cellW*3)
		g.print(dst, sw-g.cellW*1.5-g.adv(msg), y, msg, scaleAlpha(colHUDAccent, float32(min(1, float64(t.left)/20))))
	}
}

// hinting: o ORIG tá explicando alguma coisa, então o detalhe do objetivo espera
func (g *Game) hinting() bool { return g.talk != nil && g.talk.hint }

// a linha do objetivo; o texto inteiro só abre por uns segundos quando ele muda
func (g *Game) drawObjective(dst *ebiten.Image) {
	o := g.run.Objective()
	if g.tut != nil && (!o.HasTarget || g.run.Era == 0) {
		return
	}
	x, y, pad := g.cellW*1.5, g.ui*5, g.cellW
	dir := ""
	if o.HasTarget {
		p := g.run.World.Player
		dir = compass(o.Target.X-p.X, o.Target.Y-p.Y)
	}
	short := fit(g, o.Short, float64(dst.Bounds().Dx())-g.cellW*24)
	w := g.adv(short)
	if dir != "" {
		w += g.adv(dir) + g.cellW*2 + g.cellH
	}
	var steps []string
	if g.hud.detailLeft > 0 && g.tut == nil && !g.hinting() {
		steps = o.Steps
	}
	for _, s := range steps {
		w = max(w, g.adv("· "+s))
	}
	g.panel(dst, x-pad, y-g.ui*3, w+pad*2, float64(1+len(steps))*g.cellH+g.ui*6, colOrigin)
	cx := x
	if dir != "" {
		cx += g.iconBig(dst, g.targetSprite(o.Symbol), cx, y) + g.cellW
	}
	g.print(dst, cx, y, short, colOrigin)
	if dir != "" {
		g.print(dst, cx+g.adv(short)+g.cellW, y, dir, colPortal)
	}
	for _, s := range steps {
		y += g.cellH
		g.print(dst, x, y, "· "+s, colHUDAccent)
	}
}

// o que saiu da tela de jogo mora aqui
func (g *Game) drawPauseInfo(dst *ebiten.Image, y float64) {
	r := g.run
	o := r.Objective()
	goal := o.Goal
	if len(o.Steps) > 0 {
		goal += ": " + o.Steps[0]
	}
	maxW := float64(dst.Bounds().Dx()) - g.cellW*4
	where := g.whereAmI()
	if era := r.Levels[r.Era].Era; !r.InReflog() && len(era.Hash) >= 7 {
		where = g.eraTag() + " " + era.Hash[:7] + " · " + where
	}
	if r.Trait() != run.TraitNone {
		y -= g.cellH
	}
	g.centered(dst, y, fit(g, goal, maxW), colOrigin)
	g.centered(dst, y+g.cellH, fit(g, where, maxW), colHUDAccent)
	y += g.cellH * 2
	if t := r.Trait(); t != run.TraitNone {
		g.centered(dst, y, fit(g, t.Name()+": "+t.Rule(), maxW), colPortal)
		y += g.cellH
	}
	g.centered(dst, y, fit(g, g.stats(), maxW), colHUD)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// hotfixNear diz se tem um kit de vida à vista
func (g *Game) hotfixNear(radius int) bool {
	p := g.run.World.Player
	for _, h := range g.run.Hotfixes() {
		if d := (world.Pos{X: h.X - p.X, Y: h.Y - p.Y}); math.Max(float64(abs(d.X)), float64(abs(d.Y))) <= float64(radius) {
			return true
		}
	}
	return false
}
