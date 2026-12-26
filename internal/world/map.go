package world

import (
	"errors"
	"strings"
)

type Tile uint8

const (
	Void Tile = iota
	Floor
	Wall
	Portal
	StairsDown // entra num arquivo
	StairsUp   // sai do arquivo
	Gate       // portão do cofre, abre quando o puzzle é resolvido
	VaultDoor  // porta do cofre dentro do arquivo
)

type Pos struct{ X, Y int }

func (p Pos) Add(o Pos) Pos { return Pos{p.X + o.X, p.Y + o.Y} }

type Map struct {
	W, H  int
	tiles []Tile
}

func NewMap(w, h int) *Map {
	return &Map{W: w, H: h, tiles: make([]Tile, w*h)}
}

func (m *Map) In(p Pos) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < m.W && p.Y < m.H
}

// fora do mapa é sempre Void
func (m *Map) At(p Pos) Tile {
	if !m.In(p) {
		return Void
	}
	return m.tiles[p.Y*m.W+p.X]
}

func (m *Map) Set(p Pos, t Tile) {
	if m.In(p) {
		m.tiles[p.Y*m.W+p.X] = t
	}
}

func (m *Map) Walkable(p Pos) bool {
	t := m.At(p)
	return t == Floor || t == Portal || t == StairsDown || t == StairsUp || t == VaultDoor
}

// Nearest acha o tile andável mais perto de p, procurando em anéis até o raio maxR.
func (m *Map) Nearest(p Pos, maxR int) (Pos, bool) {
	for r := 0; r <= maxR; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				if q := p.Add(Pos{dx, dy}); m.Walkable(q) {
					return q, true
				}
			}
		}
	}
	return p, false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Parse lê um mapa em ASCII: '#' parede, '.' chão, '@' jogador, espaço é vazio.
func Parse(s string) (*Map, Pos, error) {
	lines := strings.Split(strings.Trim(s, "\n"), "\n")
	w := 0
	for _, l := range lines {
		w = max(w, len(l))
	}

	m := NewMap(w, len(lines))
	player := Pos{-1, -1}
	for y, l := range lines {
		for x, c := range l {
			p := Pos{x, y}
			switch c {
			case '#':
				m.Set(p, Wall)
			case '.':
				m.Set(p, Floor)
			case '@':
				m.Set(p, Floor)
				player = p
			}
		}
	}

	if player.X < 0 {
		return nil, player, errors.New("mapa sem '@'")
	}
	return m, player, nil
}
