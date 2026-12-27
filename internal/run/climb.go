package run

import (
	"fmt"
	"path"

	"github.com/nogaretti/detached-head/internal/world"
)

// A subida: depois da origem o jogador volta até o HEAD, e cada paradoxo que ele criou na descida
// tá esperando como um buraco, uma era acima de onde o bug morreu. Quem tem buraco aberto não passa.
// Os bugs que ele guardou no stash voltam pra ajudar.

const (
	holeHP      = 18
	holeAtk     = 4
	maxHoles    = 3 // por era; mais que isso vira um buraco só, mais forte
	extraHoleHP = 4
	popDamage   = 12
)

// scar é onde o jogador apagou alguém do passado
type scar struct {
	era  int
	file string
	name string
}

func (r *Run) startClimb() {
	r.Returning = true
	r.HP = r.MaxHP()
	r.monsters = map[int][]*Monster{} // na subida só tem os buracos
	for _, s := range r.scars {
		r.openHole(s)
	}
	if r.Merged {
		r.placeConflicts()
	}
	r.say("a origem te curou. agora é subir: aperte . pra avançar no tempo.")
}

func (r *Run) openHole(s scar) {
	era := s.era + 1
	if era >= len(r.Levels) {
		return
	}
	if here := r.monsters[era]; len(here) >= maxHoles {
		here[len(here)-1].HP += extraHoleHP
		here[len(here)-1].MaxHP += extraHoleHP
		return
	}
	lvl := &r.Levels[era]
	near := lvl.Start
	if room, ok := r.fileIn(era, s.file); ok {
		near = room.Rect.Center()
	}
	pos, ok := r.freeFloor(era, near)
	if !ok {
		return
	}
	r.monsters[era] = append(r.monsters[era], &Monster{
		ID: fmt.Sprintf("buraco#%d#%d", era, len(r.monsters[era])), Name: "buraco de " + s.name,
		Glyph: 'Ж', HP: holeHP, MaxHP: holeHP, Atk: holeAtk, Pos: pos, Glitch: true, Hole: true,
	})
}

// o chão livre mais perto de p no mapa de uma era
func (r *Run) freeFloor(era int, p world.Pos) (world.Pos, bool) {
	m := r.Levels[era].Map
	for radius := 1; radius < 40; radius++ {
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				q := p.Add(world.Pos{X: dx, Y: dy})
				if max(abs(dx), abs(dy)) != radius || m.At(q) != world.Floor {
					continue
				}
				taken := false
				for _, o := range r.monsters[era] {
					taken = taken || o.Pos == q
				}
				if !taken {
					return q, true
				}
			}
		}
	}
	return world.Pos{}, false
}

// Holes é quantos buracos ainda seguram a era atual.
func (r *Run) Holes() int {
	if !r.Returning {
		return 0
	}
	return len(r.monsters[r.Era])
}

// climb é a viagem no tempo durante a subida: só pra frente, e só com a era fechada
func (r *Run) climb(dir int) bool {
	switch {
	case dir < 0:
		r.say("lá embaixo já tá resolvido. agora é só pra cima.")
		return false
	case r.Era == len(r.Levels)-1:
		r.say("você já tá no HEAD. volte pro lugar de onde saiu.")
		return false
	case r.Holes() > 0:
		if r.ConflictHere() {
			r.say("essa era tem conflito. resolva antes de subir.")
		} else {
			r.say("essa era ainda tem buraco aberto. feche antes de subir.")
		}
		return false
	}
	from := r.World.Player
	if r.inside != nil {
		from = r.door
		r.inside, r.inVault = nil, false
	}
	r.Era++
	lvl := &r.Levels[r.Era]
	r.World.Map = lvl.Map
	// na subida ninguém cai no reflog: vai pro chão mais perto
	if p, ok := lvl.Map.Nearest(from, 40); ok {
		r.World.Player = p
	} else {
		r.World.Player = lvl.Start
	}
	r.landSafely()
	r.say("futuro: %q", lvl.Era.Message)
	r.World.Turn++
	r.tick()
	r.arrive()
	return true
}

// closeHole roda quando um buraco é vencido
func (r *Run) closeHole(m *Monster) {
	if m.Conflict {
		r.Resolved++
		r.say("conflito resolvido. a subida tá livre.")
		return
	}
	r.Closed++
	if r.Holes() > 0 {
		r.say("o %s fechou. ainda tem mais nessa era.", m.Name)
		return
	}
	// com a era fechada, o que foi quebrado logo abaixo dela para de vazar pra cima
	kept := r.paradoxes[:0]
	for _, at := range r.paradoxes {
		if at >= r.Era {
			kept = append(kept, at)
		}
	}
	r.paradoxes = kept
	r.say("o %s fechou. essa era tá inteira de novo.", m.Name)
}

// checkHome acaba o jogo quando o jogador volta pro ponto de partida, no HEAD
func (r *Run) checkHome() {
	if !r.Returning || r.inside != nil || r.Era != len(r.Levels)-1 || r.Holes() > 0 || r.World.Player != r.Levels[r.Era].Start {
		return
	}
	r.Won = true
	r.say("o HEAD voltou pro lugar.")
}

// pullBack é cair na subida: o ORIG te puxa pro começo da era em vez de perder a partida toda
func (r *Run) pullBack(m *Monster) {
	b := r.battle
	r.HP = r.MaxHP()
	m.HP = m.MaxHP
	r.World.Player = r.Levels[r.Era].Start
	r.landSafely()
	b.Done, b.Lost = true, true
	b.Result = "git reset --hard ORIG_HEAD: o ORIG te puxou de volta."
	r.say("o ORIG te puxou pro começo da era. o %s continua lá.", m.Name)
}

// LastErased é o último bug do passado que o jogador apagou.
func (r *Run) LastErased() (name string, era int, ok bool) {
	if len(r.scars) == 0 {
		return "", 0, false
	}
	s := r.scars[len(r.scars)-1]
	return s.name, s.era, true
}

// Stashed são os bugs guardados que ainda podem ajudar.
func (r *Run) Stashed() []string { return r.stashed }

func (r *Run) popAction() ActionInfo {
	a := ActionInfo{Action: ActPop, Name: "stash pop", Why: "não tem ninguém no stash pra te ajudar."}
	if n := len(r.stashed); n > 0 {
		a.Enabled, a.Why = true, ""
		a.Desc = fmt.Sprintf("solta %s: ele dá %d de dano por você (%d no stash)", r.stashed[n-1], popDamage, n)
	}
	return a
}

func (r *Run) climbObjective() Objective {
	head := len(r.Levels) - 1
	switch {
	case r.Holes() > 0 && r.inside != nil:
		return Objective{Goal: "a subida", Short: "saia do arquivo", Steps: []string{"o que segura a era tá lá fora"},
			Target: r.inside.level.Stairs, HasTarget: true, Symbol: '<'}
	case r.Holes() > 0:
		p := r.World.Player
		var near *Monster
		best := 0
		for _, m := range r.monsters[r.Era] {
			if d := max(abs(m.Pos.X-p.X), abs(m.Pos.Y-p.Y)); near == nil || d < best {
				near, best = m, d
			}
		}
		if near.Conflict {
			return Objective{Goal: "a subida", Short: "resolva o conflito", Steps: []string{"as duas histórias não batem nessa era", "no lado DELE o golpe comum pega metade: revert ou stash pop"},
				Target: near.Pos, HasTarget: true, Symbol: 'X'}
		}
		return Objective{Goal: "a subida", Short: "feche o " + near.Name, Steps: []string{"o bug que você apagou deixou um buraco aqui", "a era só libera a subida depois de fechada"},
			Target: near.Pos, HasTarget: true, Symbol: 'Ж'}
	case r.Era < head:
		return Objective{Goal: "a subida", Short: fmt.Sprintf("aperte . pra subir · faltam %d", head-r.Era),
			Steps: []string{"volte até o HEAD, era por era"}}
	}
	if r.inside != nil {
		return Objective{Goal: "a subida", Short: "saia do arquivo", Target: r.inside.level.Stairs, HasTarget: true, Symbol: '<'}
	}
	return Objective{Goal: "a subida", Short: "volte pro ponto de partida", Steps: []string{"é onde o HEAD devia estar"},
		Target: r.Levels[head].Start, HasTarget: true, Symbol: '◊'}
}

func (r *Run) addScar(m *Monster) {
	s := scar{era: r.Era, file: m.ID, name: path.Base(m.ID)}
	if m.ID == mirrorID {
		s.file, s.name = r.OriginFile, BossName
	}
	r.scars = append(r.scars, s)
}
