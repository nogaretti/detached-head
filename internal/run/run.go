// Package run guarda o estado de uma partida: em que era o jogador tá, vida, monstros, paradoxos, reflog.
package run

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"sort"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	MaxCharges    = 3
	RechargeEvery = 20 // turnos pra recuperar uma carga
	MaxHP         = 30
	regenEvery    = 8
	playerAtk     = 4
	maxLog        = 50
	maxEchoes     = 10
)

type Run struct {
	Levels  []dungeon.Level
	Era     int
	World   *world.World
	Charges int
	HP      int
	Dead    bool
	Won     bool
	Origin  world.Pos // onde fica a origem na era 0
	Paradox int
	Kills   int
	Log     []string

	reflog     *dungeon.Level // != nil quando o jogador tá no reflog
	reflogExit world.Pos
	back       world.Pos // onde ele caiu, pra voltar perto quando sair

	monsters  map[int][]*Monster
	killedAt  map[string]int // arquivo -> primeira era em que o bug dele morreu
	paradoxes []int          // era onde cada paradoxo foi criado
	glitches  map[int]int    // quantos paradoxos já viraram glitch em cada era
	rng       *rand.Rand
}

// New começa no HEAD (a última era).
func New(levels []dungeon.Level) *Run {
	era := len(levels) - 1
	l := levels[era]
	seed := hashOf(l.Era.Hash)
	r := &Run{
		Levels:   levels,
		Era:      era,
		World:    &world.World{Map: l.Map, Player: l.Start},
		Charges:  MaxCharges,
		HP:       MaxHP,
		monsters: map[int][]*Monster{},
		killedAt: map[string]int{},
		glitches: map[int]int{},
		rng:      rand.New(rand.NewPCG(seed, seed>>1)),
		Origin:   findOrigin(levels[0]),
	}
	r.ensureEra(era)
	r.say("detached HEAD. ache a origem no primeiro commit. , volta no tempo.")
	return r
}

// Level é o mapa onde o jogador tá agora (a era atual ou o reflog).
func (r *Run) Level() *dungeon.Level {
	if r.reflog != nil {
		return r.reflog
	}
	return &r.Levels[r.Era]
}

func (r *Run) InReflog() bool { return r.reflog != nil }

func (r *Run) say(format string, args ...any) {
	r.Log = append(r.Log, fmt.Sprintf(format, args...))
	if len(r.Log) > maxLog {
		r.Log = r.Log[len(r.Log)-maxLog:]
	}
}

// Move anda ou, se tiver um monstro no caminho, ataca ele.
func (r *Run) Over() bool { return r.Dead || r.Won }

func (r *Run) Move(d world.Pos) {
	if r.Over() {
		return
	}
	if m := r.monsterAt(r.World.Player.Add(d)); m != nil {
		r.attack(m)
		r.World.Turn++
		r.afterTurn()
		return
	}
	if !r.World.Move(d) {
		return
	}
	if r.reflog != nil && r.World.Map.At(r.World.Player) == world.Portal {
		r.leaveReflog()
	}
	r.checkOrigin()
	if r.Won {
		return
	}
	r.afterTurn()
}

// Wait passa o turno sem fazer nada.
func (r *Run) Wait() {
	if r.Over() {
		return
	}
	r.World.Turn++
	r.afterTurn()
}

// Travel viaja uma era pro passado (dir = -1) ou pro futuro (dir = +1).
func (r *Run) Travel(dir int) bool {
	target := r.Era + dir
	switch {
	case r.Over():
		return false
	case r.reflog != nil:
		r.say("o tempo nao corre no reflog. ache o portal.")
		return false
	case target < 0:
		r.say("nao existe nada antes do primeiro commit.")
		return false
	case target >= len(r.Levels):
		r.say("nao da pra ir alem do HEAD.")
		return false
	case r.Charges == 0:
		r.say("sem carga temporal. espere recarregar.")
		return false
	}

	r.Charges--
	r.Era = target
	r.ensureEra(target)
	lvl := &r.Levels[target]
	short := lvl.Era.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	if lvl.Map.Walkable(r.World.Player) {
		r.World.Map = lvl.Map
		r.landSafely()
		r.say("%s -> %s: %q", direction(dir), short, lvl.Era.Message)
	} else {
		r.enterReflog()
		r.say("esse lugar nao existia em %s. voce caiu no reflog.", short)
	}
	r.World.Turn++
	r.tick()
	return true
}

func direction(dir int) string {
	if dir < 0 {
		return "passado"
	}
	return "futuro"
}

// se chegou em cima de um monstro, vai pro chão livre mais perto
func (r *Run) landSafely() {
	if r.monsterAt(r.World.Player) == nil {
		return
	}
	p := r.World.Player
	for radius := 1; radius < 10; radius++ {
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				q := p.Add(world.Pos{X: dx, Y: dy})
				if r.World.Map.Walkable(q) && r.monsterAt(q) == nil {
					r.World.Player = q
					return
				}
			}
		}
	}
}

func (r *Run) enterReflog() {
	r.back = r.World.Player
	lvl := dungeon.Reflog(r.reflogSeed(), r.lostFiles())
	r.reflog = &lvl
	r.World.Map = lvl.Map
	r.World.Player = lvl.Start
	for y := range lvl.Map.H {
		for x := range lvl.Map.W {
			if p := (world.Pos{X: x, Y: y}); lvl.Map.At(p) == world.Portal {
				r.reflogExit = p
			}
		}
	}
}

func (r *Run) leaveReflog() {
	r.reflog = nil
	r.World.Map = r.Levels[r.Era].Map
	if p, ok := r.World.Map.Nearest(r.back, 40); ok {
		r.World.Player = p
	} else {
		r.World.Player = r.Levels[r.Era].Start
	}
	r.landSafely()
	r.say("voce escapou do reflog.")
}

// o reflog depende de onde e quando você caiu
func (r *Run) reflogSeed() uint64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s %d %d", r.Levels[r.Era].Era.Hash, r.back.X, r.back.Y)
	return h.Sum64()
}

// arquivos que existiram em alguma era mas não existem na era atual
func (r *Run) lostFiles() []string {
	here := map[string]bool{}
	for _, f := range r.Levels[r.Era].Era.Files {
		here[f.Path] = true
	}
	seen := map[string]bool{}
	var lost []string
	for _, l := range r.Levels {
		for _, f := range l.Era.Files {
			if !here[f.Path] && !seen[f.Path] && !dungeon.Ignored(f.Path) {
				seen[f.Path] = true
				lost = append(lost, f.Path)
			}
		}
	}
	sort.Strings(lost)
	if len(lost) > maxEchoes {
		lost = lost[:maxEchoes]
	}
	return lost
}

func (r *Run) afterTurn() {
	if r.reflog == nil {
		r.enemyTurn()
	}
	if !r.Dead {
		r.tick()
	}
}

// regenera vida e carga temporal com o passar dos turnos
func (r *Run) tick() {
	t := r.World.Turn
	if t%regenEvery == 0 && r.HP < MaxHP {
		r.HP++
	}
	if t%RechargeEvery == 0 && r.Charges < MaxCharges {
		r.Charges++
		r.say("+1 carga temporal.")
	}
}
