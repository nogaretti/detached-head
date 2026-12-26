package puzzle

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/nogaretti/detached-head/internal/world"
)

// parse lê um cofre desenhado em texto:
// # parede  . chão  < saída  @ jogador  B bloco  o marcador  * bloco no marcador  = portão  $ hash
func parse(rows []string) *Puzzle {
	w := 0
	for _, r := range rows {
		w = max(w, len(r))
	}
	p := &Puzzle{Kind: Conflict, Map: world.NewMap(w, len(rows))}
	for y, row := range rows {
		for x, c := range row {
			q := world.Pos{X: x, Y: y}
			t := world.Floor
			switch c {
			case '#', ' ':
				t = world.Wall
			case '<':
				t, p.Exit = world.StairsUp, q
			case '@':
				p.Start = q
			case 'B':
				p.Boxes = append(p.Boxes, q)
			case 'o':
				p.Goals = append(p.Goals, q)
			case '*':
				p.Boxes = append(p.Boxes, q)
				p.Goals = append(p.Goals, q)
			case '=':
				t = world.Gate
				p.Gate = append(p.Gate, q)
			case '$':
				p.Hash = q
			}
			p.Map.Set(q, t)
		}
	}
	p.initial = p.snapshot(p.Start)
	return p
}

func mirror(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		b := []rune(r)
		slices.Reverse(b)
		out[i] = string(b)
	}
	return out
}

func flip(rows []string) []string {
	out := slices.Clone(rows)
	slices.Reverse(out)
	return out
}

// NewConflict escolhe um dos merge conflicts. depth vai de 0 (perto do HEAD) pra cima e puxa os mais difíceis;
// negativo é sempre o primeiro (o do treino).
func NewConflict(seed uint64, depth int) *Puzzle {
	rng := rand.New(rand.NewPCG(seed, seed^0x5eed))
	hi := min(len(conflicts), 3+depth*2)
	lo := max(0, hi-4)
	rows := conflicts[lo+rng.IntN(hi-lo)]
	if rng.IntN(2) == 0 {
		rows = mirror(rows)
	}
	if rng.IntN(2) == 0 {
		rows = flip(rows)
	}
	return parse(rows)
}

// NewTests monta uma sala com uma grade de testes; alguns começam quebrados.
// O estado inicial sai de apertar testes a partir do tudo verde, então sempre tem solução,
// e a solução mais curta tem exatamente 2 ou 3 apertos (o primeiro nunca é difícil).
func NewTests(seed uint64, depth int) *Puzzle {
	rng := rand.New(rand.NewPCG(seed, seed^0x7e57))
	cols, rows := 3, 3
	target := 2
	if depth >= 2 {
		cols, target = 4, 3
	}
	w, h := cols+6, rows+7
	var b strings.Builder
	for y := range h {
		for x := range w {
			c := '.'
			switch {
			case x == 0 || y == 0 || x == w-1 || y == h-1:
				c = '#'
			case y == 1 && x == w/2:
				c = '$'
			case y == 1:
				c = '#'
			case y == 2 && x == w/2:
				c = '='
			case y == 2:
				c = '#'
			case y == h-2 && x == 1:
				c = '<'
			case y == h-2 && x == 2:
				c = '@'
			}
			b.WriteRune(c)
		}
		b.WriteByte('\n')
	}
	p := parse(strings.Split(strings.TrimSpace(b.String()), "\n"))
	p.Kind = Tests
	ox, oy := (w-cols)/2, 4
	for y := range rows {
		for x := range cols {
			p.Plates = append(p.Plates, world.Pos{X: ox + x, Y: oy + y})
		}
	}
	for {
		p.Lit = slices.Repeat([]bool{true}, len(p.Plates))
		for _, i := range rng.Perm(len(p.Plates))[:target] {
			p.toggle(p.Plates[i])
		}
		if sol, ok := p.SolveTests(); ok && len(sol) == target {
			p.par = target
			break
		}
	}
	p.initial = p.snapshot(p.Start)
	return p
}
