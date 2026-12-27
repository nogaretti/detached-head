package run

import (
	"fmt"

	"github.com/nogaretti/detached-head/internal/world"
)

const (
	startCoffee = 2
	maxCoffee   = 3
	restTurns   = 10
	strayDist   = 4
	hotfixHP    = 12
	hotfixPct   = 35 // chance de ter um hotfix dentro de um arquivo
)

var dirs8 = []world.Pos{world.Up, world.Down, world.Left, world.Right, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}}

// Danger diz se tem monstro perto o bastante pra acordar.
func (r *Run) Danger() bool {
	p := r.World.Player
	for _, m := range r.Monsters() {
		if max(abs(m.Pos.X-p.X), abs(m.Pos.Y-p.Y)) <= r.wake() {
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

// Rest toma um café: cura metade da vida na hora, mas as canecas são contadas (uma a mais por era nova).
// Sem café dá pra cochilar, que cura menos e atrai um glitch. Devolve false se não descansou.
func (r *Run) Rest() bool {
	switch {
	case r.busy():
		return false
	case r.HP >= r.MaxHP():
		r.say("você tá inteiro. guarda o café.")
		return false
	case r.Danger():
		r.say("não dá pra descansar com bug por perto.")
		return false
	case r.Coffee > 0:
		r.Coffee--
		heal := r.heal(r.MaxHP() / 2)
		r.say("café: +%d de vida. %s.", heal, r.coffeeLeft())
	case r.Returning:
		r.say("sem café. se você cair aqui, o ORIG te puxa.")
		return false
	case r.reflog != nil || r.inVault:
		r.say("sem café, e aqui não dá pra cochilar.")
		return false
	default:
		heal := r.heal(r.MaxHP() / 4)
		if r.spawnStray() {
			r.say("você cochilou sem café: +%d de vida. e um glitch sentiu.", heal)
		} else {
			r.say("você cochilou: +%d de vida.", heal)
		}
	}
	r.World.Turn += restTurns
	return true
}

func (r *Run) heal(n int) int {
	n = min(n, r.MaxHP()-r.HP)
	r.HP += n
	return n
}

func (r *Run) coffeeLeft() string {
	switch r.Coffee {
	case 0:
		return "foi o último"
	case 1:
		return "sobrou 1"
	}
	return fmt.Sprintf("sobraram %d", r.Coffee)
}

// chegar numa era pela primeira vez rende um café
func (r *Run) brew() {
	if r.Returning || r.Era >= r.deepest {
		return
	}
	r.deepest = r.Era
	r.Coffee = min(maxCoffee, r.Coffee+1)
}

// spawnStray põe um glitch perto, já acordado
func (r *Run) spawnStray() bool {
	p, ok := r.strayFloor()
	if !ok {
		return false
	}
	r.strays++
	hp := glitchHP + len(r.Levels) - 1 - r.Era
	m := &Monster{ID: fmt.Sprintf("cochilo#%d", r.strays), Name: "glitch do cochilo", Glyph: 'Ж',
		HP: hp, MaxHP: hp, Atk: glitchAtk, Pos: p, Glitch: true, Stray: true}
	if r.inside != nil {
		r.inside.monsters = append(r.inside.monsters, m)
	} else {
		r.monsters[r.Era] = append(r.monsters[r.Era], m)
	}
	return true
}

// o chão andável mais longe que ainda deixa ele te ver
func (r *Run) strayFloor() (world.Pos, bool) {
	from := r.World.Player
	dist := map[world.Pos]int{from: 0}
	best, found := from, false
	for queue := []world.Pos{from}; len(queue) > 0; queue = queue[1:] {
		p := queue[0]
		if dist[p] >= strayDist {
			break
		}
		for _, d := range dirs8 {
			q := p.Add(d)
			if _, seen := dist[q]; seen || r.World.Map.At(q) != world.Floor || r.monsterAt(q) != nil {
				continue
			}
			dist[q] = dist[p] + 1
			queue = append(queue, q)
			best, found = q, true
		}
	}
	return best, found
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
			r.say("hotfix aplicado: +%d de vida.", r.heal(hotfixHP))
			return
		}
	}
}
