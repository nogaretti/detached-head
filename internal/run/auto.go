package run

import "github.com/nogaretti/detached-head/internal/world"

const (
	maxRest   = 600
	dangerAt  = wakeRadius
	hotfixHP  = 12
	hotfixPct = 35 // chance de ter um hotfix dentro de um arquivo
)

var dirs8 = []world.Pos{world.Up, world.Down, world.Left, world.Right, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}}

// Danger diz se tem monstro perto o bastante pra acordar.
func (r *Run) Danger() bool {
	p := r.World.Player
	for _, m := range r.Monsters() {
		if max(abs(m.Pos.X-p.X), abs(m.Pos.Y-p.Y)) <= dangerAt {
			return true
		}
	}
	return false
}

// caminho mais curto (8 direções) até to; guarda o caminho pra não refazer a busca todo passo
func (r *Run) pathStep(to world.Pos) (world.Pos, bool) {
	p := r.World.Player
	if r.autoTarget != to || r.autoMap != r.World.Map || len(r.autoPath) == 0 || !r.World.Map.Walkable(r.autoPath[0]) || !adjacent(p, r.autoPath[0]) {
		r.autoPath = r.findPath(to)
		r.autoTarget, r.autoMap = to, r.World.Map
	}
	if len(r.autoPath) == 0 {
		return world.Pos{}, false
	}
	next := r.autoPath[0]
	r.autoPath = r.autoPath[1:]
	return world.Pos{X: next.X - p.X, Y: next.Y - p.Y}, true
}

func adjacent(a, b world.Pos) bool {
	return max(abs(a.X-b.X), abs(a.Y-b.Y)) == 1
}

func (r *Run) findPath(to world.Pos) []world.Pos {
	if v := r.Vault(); v != nil {
		return v.Path(r.World.Player, to)
	}
	from := r.World.Player
	prev := map[world.Pos]world.Pos{from: from}
	queue := []world.Pos{from}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		if p == to {
			break
		}
		for _, d := range dirs8 {
			n := p.Add(d)
			if _, seen := prev[n]; !seen && r.World.Map.Walkable(n) {
				prev[n] = p
				queue = append(queue, n)
			}
		}
	}
	if _, ok := prev[to]; !ok {
		return nil
	}
	var path []world.Pos
	for p := to; p != from; p = prev[p] {
		path = append(path, p)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// AutoStep anda um passo na direção do objetivo. Devolve false quando chegou,
// não tem caminho ou tem perigo por perto (aí o jogador decide). Com brave, anda mesmo com perigo.
func (r *Run) AutoStep(brave bool) bool {
	if r.busy() || (r.Danger() && !brave) {
		return false
	}
	o := r.Objective()
	if !o.HasTarget || o.Target == r.World.Player {
		return false
	}
	d, ok := r.pathStep(o.Target)
	if !ok {
		return false
	}
	r.Move(d)
	return true
}

// Rest espera até curar ou aparecer perigo. Devolve quantos turnos passaram.
func (r *Run) Rest() int {
	n := 0
	for ; n < maxRest && r.HP < r.MaxHP() && !r.Danger() && !r.busy(); n++ {
		r.Wait()
	}
	if n > 0 {
		r.say("você descansou %d turnos (♥ %d/%d).", n, r.HP, r.MaxHP())
	} else if r.Danger() {
		r.say("não dá pra descansar com bug por perto.")
	}
	return n
}

// Hotfixes são os itens de cura do lugar atual.
func (r *Run) Hotfixes() []world.Pos {
	if r.inside != nil && !r.inVault {
		return r.inside.hotfixes
	}
	return nil
}

func (r *Run) pickHotfix() {
	if r.inside == nil || r.inVault {
		return
	}
	for i, h := range r.inside.hotfixes {
		if h == r.World.Player {
			r.inside.hotfixes = append(r.inside.hotfixes[:i], r.inside.hotfixes[i+1:]...)
			heal := min(hotfixHP, r.MaxHP()-r.HP)
			r.HP += heal
			r.say("hotfix aplicado: +%d de vida.", heal)
			return
		}
	}
}
