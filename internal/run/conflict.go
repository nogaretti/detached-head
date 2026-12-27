package run

import "fmt"

// Quem fez merge sobe com duas histórias na cabeça, e em algumas eras elas não batem: o conflito
// segura a era como um buraco. Ele alterna de lado: no seu, apanha e bate normal; no dele, o golpe
// comum pega pela metade e a pancada vem forte. Quem foi guardado no stash lembra dos dois lados.

const (
	conflictHP     = 24
	conflictStep   = 4 // cada um é um pouco pior que o anterior
	conflictAtk    = 4
	conflictHeavy  = 2
	conflictRepeat = 25 // % de ficar no mesmo lado
)

// placeConflicts espalha os conflitos pelas eras sem buraco: quem apagou bug já tem o que resolver nas dele
func (r *Run) placeConflicts() {
	head := len(r.Levels) - 1
	var free []int
	for e := 1; e < head; e++ {
		if len(r.monsters[e]) == 0 {
			free = append(free, e)
		}
	}
	n := min(3, head/2, len(free))
	for i := range n {
		era := free[(i*2+1)*len(free)/(n*2)]
		pos, ok := r.freeFloor(era, r.Levels[era].Start)
		if !ok {
			continue
		}
		hp := conflictHP + conflictStep*i
		r.monsters[era] = append(r.monsters[era], &Monster{
			ID: fmt.Sprintf("conflito#%d", era), Name: "conflito", Glyph: 'X',
			HP: hp, MaxHP: hp, Atk: conflictAtk, Pos: pos, Glitch: true, Hole: true, Conflict: true,
		})
		r.Conflicts++
	}
}

func (r *Run) conflictIntent() Intent {
	b := r.battle
	theirs := b != nil && b.round > 0 && b.Intent.Kind != IntentTheirs
	if b != nil && b.round > 0 && r.rng.IntN(100) < conflictRepeat {
		theirs = !theirs
	}
	if theirs {
		return Intent{IntentTheirs, ">>> puxa pro lado DELE (golpe comum pega metade)"}
	}
	return Intent{IntentAttack, "<<< puxa pro SEU lado"}
}

// blocked diz se o golpe comum tá pegando só a metade
func (b *Battle) blocked() bool { return b.Intent.Kind == IntentTheirs }

// ConflictHere diz se o que segura a era é um conflito (e não um buraco).
func (r *Run) ConflictHere() bool {
	return r.Holes() > 0 && r.monsters[r.Era][0].Conflict
}
