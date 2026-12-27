package game

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

const stepFrames = 5

// mover é o lado visual de quem anda: a lógica pula de tile em tile, o desenho desliza
// entre eles e escolhe pra que lado o boneco olha.
type mover struct {
	at     world.Pos
	fx, fy float64 // onde tava desenhado quando começou o passo
	left   int
	m      *world.Map
	view   int
	flip   bool
	steps  int
}

// track devolve true quando começou um passo novo
func (mv *mover) track(p world.Pos, m *world.Map) bool {
	if mv.m == m && mv.at == p {
		return false
	}
	dx, dy := p.X-mv.at.X, p.Y-mv.at.Y
	if mv.m != m || max(iabs(dx), iabs(dy)) != 1 {
		*mv = mover{at: p, m: m, view: mv.view, flip: mv.flip}
		return false
	}
	mv.fx, mv.fy = mv.pos()
	mv.at = p
	mv.left = stepFrames
	mv.steps++
	switch {
	case dx != 0:
		mv.view, mv.flip = art.ViewSide, dx < 0
	case dy < 0:
		mv.view, mv.flip = art.ViewUp, false
	default:
		mv.view, mv.flip = art.ViewDown, false
	}
	return true
}

func (mv *mover) update() {
	if mv.left > 0 {
		mv.left--
	}
}

// pos é onde desenhar, em tiles
func (mv *mover) pos() (float64, float64) {
	if mv.left == 0 {
		return float64(mv.at.X), float64(mv.at.Y)
	}
	p := 1 - float64(mv.left)/stepFrames
	p = 1 - (1-p)*(1-p)
	return mv.fx + (float64(mv.at.X)-mv.fx)*p, mv.fy + (float64(mv.at.Y)-mv.fy)*p
}

func (mv *mover) moving() bool { return mv.left > 0 }

func (mv *mover) frame() int {
	switch {
	case !mv.moving():
		return art.FrameIdle
	case mv.steps%2 == 0:
		return art.FrameStepA
	}
	return art.FrameStepB
}

// pulinho de um pixel no meio do passo
func (mv *mover) hop() float64 {
	if mv.left > 1 && mv.left < stepFrames {
		return -1
	}
	return 0
}

// olha pra um ponto (o reflexo olhando pro jogador, por exemplo)
func (mv *mover) face(p world.Pos) {
	dx, dy := p.X-mv.at.X, p.Y-mv.at.Y
	if iabs(dx) >= iabs(dy) && dx != 0 {
		mv.view, mv.flip = art.ViewSide, dx < 0
	} else if dy < 0 {
		mv.view = art.ViewUp
	} else {
		mv.view = art.ViewDown
	}
}

func iabs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// trackMovers acompanha o jogador e os monstros depois de cada frame de lógica
func (g *Game) trackMovers() {
	m := g.run.World.Map
	if g.pl.track(g.run.World.Player, m) {
		g.dust(g.pl.fx, g.pl.fy)
	}
	g.pl.update()

	if g.monsMap != m {
		g.mons, g.monsMap = map[*run.Monster]*mover{}, m
	}
	alive := map[*run.Monster]bool{}
	for _, mo := range g.run.Monsters() {
		alive[mo] = true
		mv := g.mons[mo]
		if mv == nil {
			mv = &mover{at: mo.Pos, m: m}
			mv.face(g.run.World.Player)
			g.mons[mo] = mv
		}
		mv.track(mo.Pos, m)
		if mo.Boss() && !g.storySeen["boss"] {
			mv.view, mv.flip = art.ViewUp, false // de costas até o encontro
		}
		mv.update()
	}
	for mo := range g.mons {
		if !alive[mo] {
			delete(g.mons, mo)
		}
	}
	g.trackBoxes()
	g.updateParticles()
}

func (g *Game) moverOf(mo *run.Monster) *mover {
	if mv := g.mons[mo]; mv != nil {
		return mv
	}
	return &mover{at: mo.Pos}
}

// partículas em coordenadas de pixel do mapa (tile * 16)
type particle struct {
	x, y, vx, vy float64
	life, max    int
	c            color.RGBA
}

func (g *Game) burst(x, y float64, n int, c color.RGBA, speed float64, life int) {
	for range n {
		a := rand.Float64() * 2 * math.Pi
		v := speed * (0.4 + rand.Float64()*0.6)
		g.parts = append(g.parts, particle{x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a)*v - speed*0.5,
			life: life, max: life, c: c})
	}
}

// poeirinha no pé de quem saiu do tile (x, y)
func (g *Game) dust(x, y float64) {
	px, py := x*art.TileSize+8, y*art.TileSize+14
	for range 3 {
		g.parts = append(g.parts, particle{x: px + rand.Float64()*6 - 3, y: py, vx: rand.Float64()*0.6 - 0.3,
			vy: -0.15 - rand.Float64()*0.2, life: 12, max: 12, c: art.Palette['4']})
	}
}

func (g *Game) updateParticles() {
	keep := g.parts[:0]
	for _, p := range g.parts {
		p.life--
		if p.life <= 0 {
			continue
		}
		p.x += p.vx
		p.y += p.vy
		p.vy += 0.02
		keep = append(keep, p)
	}
	g.parts = keep
}

func (g *Game) drawParticles(dst *ebiten.Image, ox, oy float64) {
	for _, p := range g.parts {
		a := float32(p.life) / float32(p.max)
		x := ox + math.Floor(p.x)*g.zoom
		y := oy + math.Floor(p.y)*g.zoom
		g.box(dst, x, y, g.zoom, g.zoom, p.c, a)
	}
}
