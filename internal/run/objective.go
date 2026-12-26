package run

import (
	"fmt"

	"github.com/nogaretti/detached-head/internal/world"
)

// Objective é o que o jogador tem que fazer agora, pra mostrar no painel.
type Objective struct {
	Goal      string
	Steps     []string
	Target    world.Pos
	HasTarget bool
	Symbol    rune // o que tá no alvo (◊, Ω)
}

func (r *Run) Objective() Objective {
	switch {
	case r.reflog != nil:
		return Objective{
			Goal:   "escape do reflog",
			Steps:  []string{"ache o portal Ω", "aqui o tempo nao corre: sem viagem"},
			Target: r.reflogExit, HasTarget: true, Symbol: 'Ω',
		}
	case r.Era == 0:
		step := "pise na origem ◊"
		if r.mirrorAlive() {
			step = "derrote o reflexo @ que guarda a origem"
		}
		return Objective{
			Goal:   "voce chegou na genese",
			Steps:  []string{step},
			Target: r.Origin, HasTarget: true, Symbol: '◊',
		}
	}

	steps := []string{fmt.Sprintf("era %d -> 0 · aperte , pra voltar", r.Era)}
	if r.Charges == 0 {
		steps = append(steps, "sem carga ●: ande pra recarregar")
	}
	return Objective{Goal: "volte ao primeiro commit", Steps: steps}
}

func (r *Run) mirrorAlive() bool {
	for _, m := range r.monsters[0] {
		if m.ID == mirrorID {
			return true
		}
	}
	return false
}
