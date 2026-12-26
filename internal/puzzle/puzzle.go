// Package puzzle tem os cofres que guardam o hash: o merge conflict (empurrar blocos
// até os marcadores) e os testes quebrados (cada teste que você conserta inverte os vizinhos).
package puzzle

import (
	"slices"

	"github.com/nogaretti/detached-head/internal/world"
)

type Kind int

const (
	Conflict Kind = iota
	Tests
)

type state struct {
	player world.Pos
	boxes  []world.Pos
	lit    []bool
}

type Puzzle struct {
	Kind  Kind
	Map   *world.Map
	Start world.Pos // onde o jogador aparece
	Exit  world.Pos // alçapão de saída
	Hash  world.Pos // a moeda, atrás do portão
	Gate  []world.Pos

	Goals  []world.Pos
	Boxes  []world.Pos
	Plates []world.Pos
	Lit    []bool // Lit[i] é se o teste Plates[i] tá passando

	Solved bool
	Pushes int

	initial state
	undo    []state
}

var dirs4 = []world.Pos{world.Up, world.Down, world.Left, world.Right}

func (p *Puzzle) save(player world.Pos) {
	p.undo = append(p.undo, p.snapshot(player))
}

func (p *Puzzle) snapshot(player world.Pos) state {
	return state{player, slices.Clone(p.Boxes), slices.Clone(p.Lit)}
}

func (p *Puzzle) restore(s state) world.Pos {
	p.Boxes, p.Lit = slices.Clone(s.boxes), slices.Clone(s.lit)
	return s.player
}

func (p *Puzzle) BoxAt(q world.Pos) int   { return slices.Index(p.Boxes, q) }
func (p *Puzzle) PlateAt(q world.Pos) int { return slices.Index(p.Plates, q) }
func (p *Puzzle) GoalAt(q world.Pos) bool { return slices.Contains(p.Goals, q) }

// Blocked diz se o jogador não pode pisar em q (parede, portão fechado ou bloco).
func (p *Puzzle) Blocked(q world.Pos) bool {
	return !p.Map.Walkable(q) || p.BoxAt(q) >= 0
}

// Step anda o jogador uma casa (só reto). Se tem bloco na frente, empurra se der.
// Devolve a posição nova e se ele andou.
func (p *Puzzle) Step(player, d world.Pos) (world.Pos, bool) {
	if d.X != 0 && d.Y != 0 {
		return player, false
	}
	next := player.Add(d)
	if !p.Map.Walkable(next) {
		return player, false
	}
	if i := p.BoxAt(next); i >= 0 {
		beyond := next.Add(d)
		if p.Solved || p.Blocked(beyond) || p.Map.At(beyond) != world.Floor {
			return player, false
		}
		p.save(player)
		p.Boxes[i] = beyond
		p.Pushes++
		p.check()
	}
	return next, true
}

// Press aperta o teste embaixo do jogador: ele e os vizinhos de cruz invertem.
func (p *Puzzle) Press(player world.Pos) bool {
	i := p.PlateAt(player)
	if i < 0 || p.Solved {
		return false
	}
	p.save(player)
	p.toggle(player)
	p.Pushes++
	p.check()
	return true
}

func (p *Puzzle) toggle(at world.Pos) {
	for _, d := range append([]world.Pos{{}}, dirs4...) {
		if j := p.PlateAt(at.Add(d)); j >= 0 {
			p.Lit[j] = !p.Lit[j]
		}
	}
}

// Undo desfaz o último empurrão (ou teste apertado) e devolve onde o jogador tava.
func (p *Puzzle) Undo() (world.Pos, bool) {
	if len(p.undo) == 0 || p.Solved {
		return world.Pos{}, false
	}
	s := p.undo[len(p.undo)-1]
	p.undo = p.undo[:len(p.undo)-1]
	p.Pushes--
	return p.restore(s), true
}

// Reset volta tudo pro começo e devolve onde o jogador aparece.
func (p *Puzzle) Reset() world.Pos {
	if p.Solved {
		return p.Start
	}
	p.undo = nil
	p.Pushes = 0
	return p.restore(p.initial)
}

func (p *Puzzle) done() bool {
	if p.Kind == Tests {
		return !slices.Contains(p.Lit, false)
	}
	for _, b := range p.Boxes {
		if !p.GoalAt(b) {
			return false
		}
	}
	return true
}

func (p *Puzzle) check() {
	if !p.done() {
		return
	}
	p.Solved = true
	for _, g := range p.Gate {
		p.Map.Set(g, world.Floor)
	}
}

// Stuck diz se algum bloco ficou preso num canto fora do marcador (aí só desfazendo).
func (p *Puzzle) Stuck() bool {
	if p.Kind != Conflict || p.Solved {
		return false
	}
	wall := func(q world.Pos) bool { return p.Map.At(q) != world.Floor }
	for _, b := range p.Boxes {
		if p.GoalAt(b) {
			continue
		}
		if (wall(b.Add(world.Up)) || wall(b.Add(world.Down))) && (wall(b.Add(world.Left)) || wall(b.Add(world.Right))) {
			return true
		}
	}
	return false
}
