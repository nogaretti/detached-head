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

	case r.OriginVisible():
		step := "pise na origem ◊"
		if r.mirrorAlive() {
			step = "derrote o reflexo @ que guarda a origem"
		}
		return Objective{
			Goal:   "a origem do repositorio",
			Steps:  []string{step},
			Target: r.Origin, HasTarget: true, Symbol: '◊',
		}

	case r.inside != nil:
		if bug := r.fileBug(); bug != nil {
			return Objective{
				Goal:   "dentro de " + r.inside.file,
				Steps:  []string{"o bug do arquivo: " + bug.Name},
				Target: bug.Pos, HasTarget: true, Symbol: bug.Glyph,
			}
		}
		return Objective{
			Goal:   "dentro de " + r.inside.file,
			Steps:  []string{"nenhum bug aqui. saia pela escada < (enter)"},
			Target: r.inside.level.Stairs, HasTarget: true, Symbol: '<',
		}

	case r.Era == 0:
		door, _ := r.OriginDoor()
		return Objective{
			Goal:   "voce chegou na genese",
			Steps:  []string{"a origem ta dentro de " + r.OriginFile, "pise no > e aperte enter"},
			Target: door, HasTarget: true, Symbol: '>',
		}
	}

	steps := []string{fmt.Sprintf("era %d -> 0 · aperte , pra voltar", r.Era)}
	if r.Charges == 0 {
		steps = append(steps, "sem carga ●: ande pra recarregar")
	}
	return Objective{Goal: "volte ao primeiro commit", Steps: steps}
}

// o bug principal do arquivo onde o jogador tá
func (r *Run) fileBug() *Monster {
	if r.inside == nil {
		return nil
	}
	for _, m := range r.inside.monsters {
		if m.ID == r.inside.file {
			return m
		}
	}
	return nil
}

func (r *Run) mirrorAlive() bool {
	if it, ok := r.interiors[interiorKey(0, r.OriginFile)]; ok {
		for _, m := range it.monsters {
			if m.ID == mirrorID {
				return true
			}
		}
	}
	return false
}
