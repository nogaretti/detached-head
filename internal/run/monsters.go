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

// Monster é o bug que mora num arquivo. Glitch são os monstros que nascem dos paradoxos.
type Monster struct {
	ID     string // caminho do arquivo, ou "paradoxo#N"
	Name   string
	Glyph  rune
	HP     int
	MaxHP  int
	Atk    int
	Pos    world.Pos
	Glitch bool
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

func newBug(f dungeon.Room) *Monster {
	name := path.Base(f.Path)
	return &Monster{
		ID:    f.Path,
		Name:  name,
		Glyph: glyphFor(name, f.Lines),
		HP:    min(2+f.Lines/30, 30),
		MaxHP: min(2+f.Lines/30, 30),
		Atk:   min(1+f.Lines/250, 6),
		Pos:   f.Rect.Center(),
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

// Monsters são os monstros da era atual. No reflog não tem.
func (r *Run) Monsters() []*Monster {
	if r.reflog != nil {
		return nil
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

// ensureEra cria os monstros de uma era na primeira visita e põe os glitches dos paradoxos novos.
func (r *Run) ensureEra(e int) {
	lvl := &r.Levels[e]
	if _, ok := r.monsters[e]; !ok {
		var list []*Monster
		for _, room := range lvl.Rooms {
			if room.Dir || !hasBug(room) || (e == 0 && room.Rect.Center() == r.Origin) {
				continue
			}
			if at, dead := r.killedAt[room.Path]; dead && at <= e {
				continue
			}
			list = append(list, newBug(room))
		}
		if e == 0 {
			list = append(list, mirror(r.Origin))
		}
		r.monsters[e] = list
	}

	// cada paradoxo criado antes dessa era vira um glitch nela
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
		if p != r.World.Player && r.monsterAt(p) == nil && lvl.Map.Walkable(p) {
			return p, true
		}
	}
	return world.Pos{}, false
}

func (r *Run) roll(atk int) int {
	return max(1, atk+r.rng.IntN(3)-1)
}

func (r *Run) attack(m *Monster) {
	dmg := r.roll(playerAtk)
	m.HP -= dmg
	if m.HP > 0 {
		r.say("voce acertou %s (-%d)", m.Name, dmg)
		return
	}
	r.kill(m)
}

func (r *Run) kill(m *Monster) {
	r.Kills++
	r.removeFrom(r.Era, m)

	if m.Glitch {
		r.say("o paradoxo se desfez.")
		return
	}
	if m.ID == mirrorID {
		r.Paradox++
		r.say("o reflexo se desfez. a origem ta livre.")
		return
	}

	// matar no passado apaga o bug dessa era em diante
	if at, ok := r.killedAt[m.ID]; !ok || r.Era < at {
		r.killedAt[m.ID] = r.Era
	}
	for e := r.Era + 1; e < len(r.Levels); e++ {
		for _, other := range r.monsters[e] {
			if other.ID == m.ID {
				r.removeFrom(e, other)
				break
			}
		}
	}

	if r.Era == len(r.Levels)-1 {
		r.say("voce corrigiu o bug de %s.", m.Name)
		return
	}
	r.Paradox++
	r.paradoxes = append(r.paradoxes, r.Era)
	r.say("PARADOXO: %s nunca teve esse bug. o futuro mudou.", m.Name)
}

func (r *Run) removeFrom(e int, m *Monster) {
	list := r.monsters[e]
	for i, x := range list {
		if x == m {
			r.monsters[e] = append(list[:i], list[i+1:]...)
			return
		}
	}
}

// cada monstro acordado anda na direção do jogador ou ataca se tiver do lado
func (r *Run) enemyTurn() {
	p := r.World.Player
	for _, m := range r.Monsters() {
		dx, dy := p.X-m.Pos.X, p.Y-m.Pos.Y
		dist := max(abs(dx), abs(dy))
		switch {
		case dist > wakeRadius:
			continue
		case dist == 1:
			dmg := r.roll(m.Atk)
			r.HP -= dmg
			r.say("%s te acertou (-%d)", m.Name, dmg)
			if r.HP <= 0 {
				r.HP = 0
				r.Dead = true
				r.say("Segmentation fault (core dumped). aperte r pra tentar de novo.")
				return
			}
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
		if r.World.Map.Walkable(next) && next != r.World.Player && r.monsterAt(next) == nil {
			m.Pos = next
			return
		}
	}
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
