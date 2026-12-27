package run

import (
	"fmt"
	"hash/fnv"
	"path"
	"strings"
	"unicode"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	wakeRadius   = 7
	glitchHP     = 8
	glitchAtk    = 3
	bigFileLines = 400
)

// Monster é o bug que mora num arquivo. Glitch são os que nascem dos paradoxos, Warning são os fracos.
type Monster struct {
	ID       string // caminho do arquivo, "paradoxo#N" ou "warn:arquivo#seção"
	Name     string
	Glyph    rune
	HP       int
	MaxHP    int
	Atk      int
	Pos      world.Pos
	Glitch   bool
	Warning  bool
	Stray    bool   // glitch que um cochilo atraiu
	Conflict bool   // as duas histórias que não batem, na subida de quem fez merge
	Hole     bool   // buraco de um paradoxo, segura a era na subida
	Where    string // função/seção onde ele mora
	Snippet  string // uma linha de código dessa função
}

func hashOf(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

// nem todo arquivo tem bug; arquivo grande tem mais chance
func hasBug(f dungeon.Room) bool {
	chance := 30 + min(f.Lines/40, 30)
	return int(hashOf("bug:"+f.Path)%100) < chance
}

// age é quantas eras pra trás do HEAD o bug tá: bug legado é mais teimoso
func newBug(f dungeon.Room, age int) *Monster {
	name := path.Base(f.Path)
	// aguenta uns três golpes, senão não dá tempo de enfraquecer pro stash
	hp := min(12+f.Lines/35, 24) + 2*age
	return &Monster{
		ID:    f.Path,
		Name:  name,
		Glyph: glyphFor(name, f.Lines),
		HP:    hp,
		MaxHP: hp,
		Atk:   min(1+f.Lines/400, 3) + age/3,
		Pos:   f.Rect.Center(),
	}
}

func newWarning(file string, sec dungeon.Room, age int) *Monster {
	hp := min(7+sec.Lines/20, 12) + age
	return &Monster{
		ID:      "warn:" + file + "#" + sec.Label,
		Name:    "warning em " + sec.Label,
		Glyph:   '~',
		HP:      hp,
		MaxHP:   hp,
		Atk:     1 + min(sec.Lines/60, 1),
		Pos:     sec.Rect.Center(),
		Warning: true,
	}
}

// letra da extensão, maiúscula se o arquivo for grande: g = .go, M = um .md enorme
func glyphFor(name string, lines int) rune {
	s := strings.TrimPrefix(path.Ext(name), ".")
	if s == "" {
		s = strings.TrimPrefix(name, ".")
	}
	if s == "" {
		return 'x'
	}
	r := unicode.ToLower([]rune(s)[0])
	if lines >= bigFileLines {
		r = unicode.ToUpper(r)
	}
	return r
}

// Monsters são os monstros do lugar atual. No reflog não tem.
func (r *Run) Monsters() []*Monster {
	switch {
	case r.reflog != nil || r.inVault:
		return nil
	case r.Returning && r.inside != nil:
		return nil // na subida os bugs se escondem: ninguém mais precisa morrer
	case r.inside != nil:
		return r.inside.monsters
	}
	return r.monsters[r.Era]
}

func (r *Run) monsterAt(p world.Pos) *Monster {
	for _, m := range r.Monsters() {
		if m.Pos == p {
			return m
		}
	}
	return nil
}

// ensureEra põe os glitches dos paradoxos novos no mapa da era.
// Os bugs de arquivo moram dentro dos arquivos (ver populate).
func (r *Run) ensureEra(e int) {
	if r.Returning {
		return
	}
	lvl := &r.Levels[e]
	need := 0
	for _, at := range r.paradoxes {
		if at < e {
			need++
		}
	}
	for r.glitches[e] < need {
		r.glitches[e]++
		if p, ok := r.randomFloor(lvl); ok {
			r.monsters[e] = append(r.monsters[e], &Monster{
				ID: fmt.Sprintf("paradoxo#%d", r.glitches[e]), Name: "paradoxo",
				Glyph: 'Ж', HP: glitchHP, MaxHP: glitchHP, Atk: glitchAtk, Pos: p, Glitch: true,
			})
		}
	}
}

func (r *Run) randomFloor(lvl *dungeon.Level) (world.Pos, bool) {
	for range 50 {
		room := lvl.Rooms[r.rng.IntN(len(lvl.Rooms))]
		p := world.Pos{X: room.Rect.X + r.rng.IntN(room.Rect.W), Y: room.Rect.Y + r.rng.IntN(room.Rect.H)}
		if p != r.World.Player && r.monsterAt(p) == nil && lvl.Map.At(p) == world.Floor {
			return p, true
		}
	}
	return world.Pos{}, false
}

func (r *Run) roll(atk int) int {
	return max(1, atk+r.rng.IntN(3)-1)
}

func remove(list []*Monster, m *Monster) []*Monster {
	for i, x := range list {
		if x == m {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

func (r *Run) kill(m *Monster) {
	r.Kills++
	if r.inside != nil {
		r.inside.monsters = remove(r.inside.monsters, m)
	} else {
		r.monsters[r.Era] = remove(r.monsters[r.Era], m)
	}

	switch {
	case m.Hole:
		r.closeHole(m)
		return
	case m.Stray:
		r.say("o glitch do cochilo se desfez.")
		return
	case m.Glitch:
		r.say("o glitch se desfez, mas o paradoxo continua lá embaixo.")
		return
	case m.Warning:
		r.say("%s resolvido.", m.Name)
		return
	case m.ID == mirrorID:
		r.Paradox++
		r.addScar(m)
		r.say("HEAD@{1} se desfez. apagar a si mesmo também é um paradoxo.")
		return
	}

	// matar no passado apaga o bug desse arquivo dessa era em diante
	if at, ok := r.killedAt[m.ID]; !ok || r.Era < at {
		r.killedAt[m.ID] = r.Era
	}
	for e := r.Era + 1; e < len(r.Levels); e++ {
		if it, ok := r.interiors[interiorKey(e, m.ID)]; ok {
			for _, other := range it.monsters {
				if other.ID == m.ID {
					it.monsters = remove(it.monsters, other)
					break
				}
			}
		}
	}

	if r.Era == len(r.Levels)-1 {
		r.say("você corrigiu o bug de %s.", m.Name)
		return
	}
	r.Paradox++
	r.paradoxes = append(r.paradoxes, r.Era)
	r.addScar(m)
	r.say("PARADOXO: %s nunca teve esse bug. o futuro mudou.", m.Name)
}

// cada monstro acordado anda na direção do jogador; se encostar, começa a batalha
func (r *Run) enemyTurn() {
	p := r.World.Player
	for _, m := range r.Monsters() {
		dx, dy := p.X-m.Pos.X, p.Y-m.Pos.Y
		dist := max(abs(dx), abs(dy))
		switch {
		case dist > r.wake():
			continue
		case dist == 1:
			r.startBattle(m)
			return
		case m.Boss():
			// ele não vem atrás: segura a origem e espera
		default:
			r.step(m, sign(dx), sign(dy))
		}
	}
}

func (r *Run) step(m *Monster, sx, sy int) {
	for _, d := range []world.Pos{{X: sx, Y: sy}, {X: sx}, {Y: sy}} {
		if d == (world.Pos{}) {
			continue
		}
		next := m.Pos.Add(d)
		if r.World.Map.At(next) == world.Floor && next != r.World.Player && r.monsterAt(next) == nil {
			m.Pos = next
			return
		}
	}
}

// BugParadoxes são só os paradoxos de bug, sem contar o de apagar o boss.
func (r *Run) BugParadoxes() int { return len(r.paradoxes) }

// Corruption é quantos paradoxos do passado afetam a era atual.
func (r *Run) Corruption() int {
	if r.reflog != nil {
		return 0
	}
	n := 0
	for _, at := range r.paradoxes {
		if at < r.Era {
			n++
		}
	}
	return n
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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
