package dungeon

import (
	"math/rand/v2"

	"github.com/nogaretti/detached-head/internal/world"
)

const reflogW, reflogH = 72, 30

// Note é um texto solto no chão, tipo os ecos dos arquivos perdidos no reflog.
type Note struct {
	Pos  world.Pos
	Text string
}

// Reflog gera o limbo entre as eras: uma caverna com ecos de arquivos apagados e um portal de saída.
// O mesmo seed sempre gera a mesma caverna.
func Reflog(seed uint64, lost []string) Level {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	cave := make([][]bool, reflogH) // true = chão

	for y := range cave {
		cave[y] = make([]bool, reflogW)
		for x := range cave[y] {
			cave[y][x] = rng.Float64() > 0.45
		}
	}

	// autômato celular: cada célula vira o que a maioria dos vizinhos é
	for range 4 {
		next := make([][]bool, reflogH)
		for y := range cave {
			next[y] = make([]bool, reflogW)
			for x := range cave[y] {
				next[y][x] = wallsAround(cave, x, y) < 5
			}
		}
		cave = next
	}

	// túnel tortuoso da entrada até a saída, garante que dá pra escapar
	start := world.Pos{X: 3, Y: reflogH / 2}
	exit := world.Pos{X: reflogW - 4, Y: 2 + rng.IntN(reflogH-4)}
	for p := start; p != exit; {
		cave[p.Y][p.X] = true
		switch {
		case rng.IntN(3) == 0:
			p.Y += rng.IntN(3) - 1
		case p.X != exit.X:
			p.X += sign(exit.X - p.X)
		default:
			p.Y += sign(exit.Y - p.Y)
		}
		p.Y = min(max(p.Y, 1), reflogH-2)
	}

	m := world.NewMap(reflogW, reflogH)
	for _, p := range reachable(cave, start) {
		m.Set(p, world.Floor)
	}
	addWalls(m)
	m.Set(exit, world.Portal)

	lvl := Level{Map: m, Start: start}

	floors := reachable(cave, start)
	for _, name := range lost {
		p := floors[rng.IntN(len(floors))]
		lvl.Notes = append(lvl.Notes, Note{Pos: p, Text: name})
	}
	return lvl
}

// fora da borda conta como parede
func wallsAround(cave [][]bool, x, y int) int {
	n := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if ny < 1 || ny >= reflogH-1 || nx < 1 || nx >= reflogW-1 || !cave[ny][nx] {
				n++
			}
		}
	}
	return n
}

// flood fill a partir de start; o que não conecta é descartado
func reachable(cave [][]bool, start world.Pos) []world.Pos {
	seen := map[world.Pos]bool{start: true}
	queue := []world.Pos{start}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, d := range []world.Pos{world.Up, world.Down, world.Left, world.Right} {
			n := p.Add(d)
			if n.X < 1 || n.Y < 1 || n.X >= reflogW-1 || n.Y >= reflogH-1 {
				continue
			}
			if cave[n.Y][n.X] && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return queue
}
