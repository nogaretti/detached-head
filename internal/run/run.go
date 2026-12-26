// Package run guarda o estado de uma partida: em que era o jogador tá, cargas de tempo, reflog, mensagens.
package run

import (
	"fmt"
	"hash/fnv"
	"sort"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	MaxCharges    = 3
	RechargeEvery = 20 // turnos pra recuperar uma carga
	maxLog        = 50
	maxEchoes     = 10
)

type Run struct {
	Levels  []dungeon.Level
	Era     int
	World   *world.World
	Charges int
	Log     []string

	reflog *dungeon.Level // != nil quando o jogador tá no reflog
	back   world.Pos      // onde ele caiu, pra voltar perto quando sair
}

// New começa no HEAD (a última era).
func New(levels []dungeon.Level) *Run {
	era := len(levels) - 1
	l := levels[era]
	r := &Run{
		Levels:  levels,
		Era:     era,
		World:   &world.World{Map: l.Map, Player: l.Start},
		Charges: MaxCharges,
	}
	r.say("detached HEAD. o primeiro commit te espera no fundo do historico.")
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

func (r *Run) Move(d world.Pos) {
	if !r.World.Move(d) {
		return
	}
	if r.reflog != nil && r.World.Map.At(r.World.Player) == world.Portal {
		r.leaveReflog()
	}
	r.endTurn()
}

// Travel viaja uma era pro passado (dir = -1) ou pro futuro (dir = +1).
func (r *Run) Travel(dir int) bool {
	target := r.Era + dir
	switch {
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
	lvl := &r.Levels[target]
	short := lvl.Era.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	if lvl.Map.Walkable(r.World.Player) {
		r.World.Map = lvl.Map
		r.say("%s -> %s: %q", direction(dir), short, lvl.Era.Message)
	} else {
		r.enterReflog()
		r.say("esse lugar nao existia em %s. voce caiu no reflog.", short)
	}
	r.World.Turn++
	r.endTurn()
	return true
}

func direction(dir int) string {
	if dir < 0 {
		return "passado"
	}
	return "futuro"
}

func (r *Run) enterReflog() {
	r.back = r.World.Player
	lvl := dungeon.Reflog(r.reflogSeed(), r.lostFiles())
	r.reflog = &lvl
	r.World.Map = lvl.Map
	r.World.Player = lvl.Start
}

func (r *Run) leaveReflog() {
	r.reflog = nil
	r.World.Map = r.Levels[r.Era].Map
	if p, ok := r.World.Map.Nearest(r.back, 40); ok {
		r.World.Player = p
	} else {
		r.World.Player = r.Levels[r.Era].Start
	}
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

func (r *Run) endTurn() {
	if r.World.Turn%RechargeEvery == 0 && r.Charges < MaxCharges {
		r.Charges++
		r.say("+1 carga temporal.")
	}
}
