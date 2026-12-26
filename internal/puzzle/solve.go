package puzzle

import (
	"slices"

	"github.com/nogaretti/detached-head/internal/world"
)

// Path é o caminho reto (sem diagonal) até to sem passar por bloco nem parede.
func (p *Puzzle) Path(from, to world.Pos) []world.Pos {
	prev := map[world.Pos]world.Pos{from: from}
	queue := []world.Pos{from}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		if c == to {
			break
		}
		for _, d := range dirs4 {
			n := c.Add(d)
			if _, seen := prev[n]; !seen && !p.Blocked(n) {
				prev[n] = c
				queue = append(queue, n)
			}
		}
	}
	if _, ok := prev[to]; !ok {
		return nil
	}
	var out []world.Pos
	for c := to; c != from; c = prev[c] {
		out = append(out, c)
	}
	slices.Reverse(out)
	return out
}

func key(player world.Pos, boxes []world.Pos) string {
	s := slices.Clone(boxes)
	slices.SortFunc(s, func(a, b world.Pos) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	})
	b := []byte{byte(player.X), byte(player.Y)}
	for _, q := range s {
		b = append(b, byte(q.X), byte(q.Y))
	}
	return string(b)
}

// SolveConflict acha a menor sequência de passos (direções) que resolve o merge conflict
// a partir do estado atual. limit corta a busca.
func (p *Puzzle) SolveConflict(player world.Pos, limit int) ([]world.Pos, bool) {
	type node struct {
		player world.Pos
		boxes  []world.Pos
		parent int
		dir    world.Pos
	}
	nodes := []node{{player, slices.Clone(p.Boxes), -1, world.Pos{}}}
	seen := map[string]bool{key(player, p.Boxes): true}
	floor := func(q world.Pos) bool { return p.Map.At(q) == world.Floor }
	for i := 0; i < len(nodes) && len(nodes) < limit; i++ {
		n := nodes[i]
		solved := true
		for _, b := range n.boxes {
			if !p.GoalAt(b) {
				solved = false
				break
			}
		}
		if solved {
			var moves []world.Pos
			for j := i; nodes[j].parent >= 0; j = nodes[j].parent {
				moves = append(moves, nodes[j].dir)
			}
			slices.Reverse(moves)
			return moves, true
		}
		for _, d := range dirs4 {
			next := n.player.Add(d)
			if !p.Map.Walkable(next) {
				continue
			}
			boxes := n.boxes
			if bi := slices.Index(boxes, next); bi >= 0 {
				beyond := next.Add(d)
				if !floor(beyond) || slices.Contains(boxes, beyond) {
					continue
				}
				boxes = slices.Clone(boxes)
				boxes[bi] = beyond
			}
			k := key(next, boxes)
			if seen[k] {
				continue
			}
			seen[k] = true
			nodes = append(nodes, node{next, boxes, i, d})
		}
	}
	return nil, false
}

// SolveTests acha o menor conjunto de testes pra apertar (a ordem não importa no lights out).
func (p *Puzzle) SolveTests() ([]world.Pos, bool) {
	n := len(p.Plates)
	best := -1
	for mask := 0; mask < 1<<n; mask++ {
		lit := slices.Clone(p.Lit)
		for i := range n {
			if mask&(1<<i) == 0 {
				continue
			}
			for j, q := range p.Plates {
				d := world.Pos{X: q.X - p.Plates[i].X, Y: q.Y - p.Plates[i].Y}
				if iabs(d.X)+iabs(d.Y) <= 1 {
					lit[j] = !lit[j]
				}
			}
		}
		if !slices.Contains(lit, false) && (best < 0 || popcount(mask) < popcount(best)) {
			best = mask
		}
	}
	if best < 0 {
		return nil, false
	}
	var out []world.Pos
	for i := range n {
		if best&(1<<i) != 0 {
			out = append(out, p.Plates[i])
		}
	}
	return out, true
}

func popcount(n int) int {
	c := 0
	for ; n > 0; n &= n - 1 {
		c++
	}
	return c
}

func iabs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
