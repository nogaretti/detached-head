package dungeon

import (
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

// praça de cada pasta
const hubW, hubH = 7, 3

type Rect struct{ X, Y, W, H int }

func (r Rect) Contains(p world.Pos) bool {
	return p.X >= r.X && p.Y >= r.Y && p.X < r.X+r.W && p.Y < r.Y+r.H
}

func (r Rect) Center() world.Pos {
	return world.Pos{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

type Room struct {
	Path  string // nas pastas, "" é a raiz
	Label string // nome da placa quando não é o nome do arquivo (câmaras do interior)
	Start int    // nas câmaras, a linha do arquivo onde a seção começa
	Lines int
	Dir   bool
	Rect  Rect
}

// Level é o mapa de uma era.
type Level struct {
	Era    history.Era
	Map    *world.Map
	Rooms  []Room
	Notes  []Note
	Start  world.Pos
	Stairs world.Pos // no interior, a escada de saída
}

func (l *Level) RoomAt(p world.Pos) *Room {
	for i := range l.Rooms {
		if l.Rooms[i].Rect.Contains(p) {
			return &l.Rooms[i]
		}
	}
	return nil
}

// Playable tira as eras do começo que não têm nenhum arquivo jogável (commit inicial vazio
// ou só com imagem): sem arquivo não tem onde pôr a origem e a partida não teria fim.
func Playable(eras []history.Era) []history.Era {
	for i, e := range eras {
		for _, f := range e.Files {
			if !Ignored(f.Path) {
				return eras[i:]
			}
		}
	}
	return nil
}

// Build gera um Level por era. Todos usam as mesmas coordenadas.
func Build(eras []history.Era) []Level {
	var all []string
	seen := map[string]bool{}
	for _, e := range eras {
		for _, f := range e.Files {
			if !seen[f.Path] && !Ignored(f.Path) {
				seen[f.Path] = true
				all = append(all, f.Path)
			}
		}
	}

	lay := newLayout(all)
	lo, hi := lay.bounds()
	g := grid{
		origin: lo,
		w:      (hi.X-lo.X+1)*slotW + 2,
		h:      (hi.Y-lo.Y+1)*slotH + 2,
	}

	levels := make([]Level, len(eras))
	for i, e := range eras {
		levels[i] = g.level(e, lay)
	}
	return levels
}

type grid struct {
	origin slot
	w, h   int
}

// rect de tamanho w x h dentro do slot. O hash escolhe o centro e a sala cresce em volta dele,
// então quando o arquivo muda de tamanho entre as eras o centro continua no mesmo lugar.
// O centro fica numa faixa onde até a maior sala cabe com 1 tile de parede.
func (g grid) rect(s slot, w, h int, seed uint64) Rect {
	ox := (s.X-g.origin.X)*slotW + 1
	oy := (s.Y-g.origin.Y)*slotH + 1

	loX, hiX := 1+MaxRoomW/2, slotW-1-(MaxRoomW-MaxRoomW/2)
	loY, hiY := 1+MaxRoomH/2, slotH-1-(MaxRoomH-MaxRoomH/2)
	cx := loX + int(seed%uint64(hiX-loX+1))
	cy := loY + int((seed>>32)%uint64(hiY-loY+1))

	return Rect{ox + cx - w/2, oy + cy - h/2, w, h}
}

func (g grid) level(e history.Era, lay *layout) Level {
	m := world.NewMap(g.w, g.h)
	lvl := Level{Era: e, Map: m}

	hubs := map[string]Rect{}
	var hub func(d string) Rect
	hub = func(d string) Rect {
		if r, ok := hubs[d]; ok {
			return r
		}
		r := g.rect(lay.dirs[d], hubW, hubH, hash(d+"/"))
		hubs[d] = r
		lvl.Rooms = append(lvl.Rooms, Room{Path: d, Dir: true, Rect: r})
		carve(m, r)
		if d != "" {
			corridor(m, r.Center(), hub(parentDir(d)).Center(), hash(d)%2 == 0)
		}
		return r
	}

	root := hub("")
	for _, f := range e.Files {
		if Ignored(f.Path) {
			continue
		}
		w, h := clampSize(RoomSize(f.Lines))
		r := g.rect(lay.files[f.Path], w, h, hash(f.Path))
		carve(m, r)
		lvl.Rooms = append(lvl.Rooms, Room{Path: f.Path, Lines: f.Lines, Rect: r})
		corridor(m, r.Center(), hub(parentDir(f.Path)).Center(), hash(f.Path)%2 == 0)
	}

	addWalls(m)
	for _, r := range lvl.Rooms {
		if !r.Dir {
			m.Set(r.Rect.Center(), world.StairsDown)
		}
	}
	lvl.Start = root.Center()
	return lvl
}

func carve(m *world.Map, r Rect) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			m.Set(world.Pos{X: x, Y: y}, world.Floor)
		}
	}
}

// corredor em L de a até b
func corridor(m *world.Map, a, b world.Pos, horizontalFirst bool) {
	corner := world.Pos{X: b.X, Y: a.Y}
	if !horizontalFirst {
		corner = world.Pos{X: a.X, Y: b.Y}
	}
	line(m, a, corner)
	line(m, corner, b)
}

func line(m *world.Map, a, b world.Pos) {
	dx, dy := sign(b.X-a.X), sign(b.Y-a.Y)
	for p := a; ; p = p.Add(world.Pos{X: dx, Y: dy}) {
		m.Set(p, world.Floor)
		if p == b {
			return
		}
	}
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

// todo vazio encostado em chão vira parede
func addWalls(m *world.Map) {
	for y := range m.H {
		for x := range m.W {
			p := world.Pos{X: x, Y: y}
			if m.At(p) != world.Void {
				continue
			}
			for _, d := range around {
				if m.At(p.Add(world.Pos{X: d.X, Y: d.Y})) == world.Floor {
					m.Set(p, world.Wall)
					break
				}
			}
		}
	}
}
