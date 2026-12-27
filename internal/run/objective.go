package run

import (
	"fmt"
	"path"

	"github.com/nogaretti/detached-head/internal/puzzle"
	"github.com/nogaretti/detached-head/internal/world"
)

// Objective é o que o jogador tem que fazer agora, pra mostrar no painel.
type Objective struct {
	Goal      string
	Short     string // o mesmo em poucas palavras, pra linha que fica sempre na tela
	Steps     []string
	Target    world.Pos
	HasTarget bool
	Symbol    rune // o que tá no alvo (◊, Ω)
}

func (r *Run) Objective() Objective {
	o := r.objective()
	if o.Short == "" {
		o.Short = o.Goal
	}
	return o
}

func (r *Run) objective() Objective {
	switch {
	case r.reflog != nil:
		return Objective{
			Goal:   "escape do reflog",
			Short:  "ache o portal",
			Steps:  []string{"ache o portal", "aqui o tempo não corre: sem viagem"},
			Target: r.reflogExit, HasTarget: true, Symbol: 'Ω',
		}

	case r.Returning:
		return r.climbObjective()

	case r.OriginVisible():
		short := "pise no cristal da origem"
		step := short
		if r.mirrorAlive() {
			short, step = "tem alguém parado na origem", "chegue perto"
		}
		return Objective{
			Short:  short,
			Goal:   "a origem do repositório",
			Steps:  []string{step},
			Target: r.Origin, HasTarget: true, Symbol: '◊',
		}

	case r.inVault:
		return r.vaultObjective()

	case r.inside != nil:
		if door, ok := r.VaultDoor(); ok && r.inside.vaultHash {
			return Objective{
				Goal:   "dentro de " + r.inside.file,
				Short:  "abra o cofre do hash",
				Steps:  []string{"o hash tá trancado num cofre", "pise na porta do cofre e aperte enter"},
				Target: door, HasTarget: true, Symbol: '#',
			}
		}
		if key, ok := r.KeyPos(); ok {
			return Objective{
				Goal:   "dentro de " + r.inside.file,
				Short:  "pegue a moeda do hash",
				Steps:  []string{"o hash do commit anterior tá aqui! pegue a moeda"},
				Target: key, HasTarget: true, Symbol: '¤',
			}
		}
		if bug := r.fileBug(); bug != nil {
			short := "bug: " + bug.Name
			if r.Era > 0 && r.HasKey() {
				short += " · ou , pra voltar no tempo"
			}
			return Objective{
				Short:  short,
				Goal:   "dentro de " + r.inside.file,
				Steps:  []string{"o bug do arquivo: " + bug.Name},
				Target: bug.Pos, HasTarget: true, Symbol: bug.Glyph,
			}
		}
		step := "nada mais aqui. saia pela escada < (enter)"
		switch {
		case r.Era > 0 && r.HasKey():
			return Objective{
				Goal:  "dentro de " + r.inside.file,
				Short: "aperte , pra voltar no tempo",
				Steps: []string{"você tem o hash: aperte , pra voltar no tempo daqui mesmo"},
			}
		case r.Era > 0:
			step = "o hash não tá nesse arquivo. saia e tente outro"
		}
		return Objective{
			Goal:   "dentro de " + r.inside.file,
			Short:  "nada aqui: saia do arquivo",
			Steps:  []string{step},
			Target: r.inside.level.Stairs, HasTarget: true, Symbol: '<',
		}

	case r.Era == 0:
		door, _ := r.OriginDoor()
		return Objective{
			Goal:   "você chegou na gênese",
			Short:  "entre em " + r.OriginFile,
			Steps:  []string{"a origem tá dentro de " + r.OriginFile, "pise na porta e aperte enter"},
			Target: door, HasTarget: true, Symbol: '>',
		}
	}

	if r.HasKey() {
		return Objective{
			Goal:  "volte ao primeiro commit",
			Short: "aperte , pra voltar no tempo",
			Steps: []string{fmt.Sprintf("você tem o hash. aperte , pra ir pra era %d", r.Era-1)},
		}
	}
	if room, ok := r.fileIn(r.Era, r.found[r.Era]); ok {
		return Objective{
			Goal:   "ache o hash do commit anterior",
			Short:  "volte pro hash em " + path.Base(room.Path),
			Steps:  []string{"ele ficou em " + room.Path},
			Target: room.Rect.Center(), HasTarget: true, Symbol: '>',
		}
	}
	left := 0
	for _, f := range r.Changed() {
		if !r.Checked(f) {
			left++
		}
	}
	where, files := fmt.Sprintf("ele tá num dos %d arquivos de placa amarela", left), fmt.Sprintf("%d arquivos amarelos", left)
	if left == 1 {
		where, files = "ele tá no arquivo de placa amarela", "1 arquivo amarelo"
	}
	o := Objective{Goal: "ache o hash do commit anterior", Short: "ache o hash · " + files, Steps: []string{where}}
	// aponta pro suspeito mais perto ainda não vasculhado e mantém ele até ser vasculhado,
	// senão com dois suspeitos na mesma distância a bússola fica trocando e o jogador anda em zigue-zague
	target := r.chasing[r.Era]
	if target == "" || r.Checked(target) {
		target = ""
		best := -1
		for _, f := range r.Changed() {
			room, ok := r.fileIn(r.Era, f)
			if !ok || r.Checked(f) {
				continue
			}
			c := room.Rect.Center()
			if d := max(abs(c.X-r.World.Player.X), abs(c.Y-r.World.Player.Y)); best < 0 || d < best {
				best, target = d, f
			}
		}
		r.chasing[r.Era] = target
	}
	if room, ok := r.fileIn(r.Era, target); ok {
		o.Target, o.HasTarget, o.Symbol = room.Rect.Center(), true, '>'
	}
	return o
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

const vaultKeys = "abra o portão · backspace desfaz · r recomeça"

func (r *Run) vaultObjective() Objective {
	v := r.inside.vault
	if key, ok := r.KeyPos(); ok && v.Solved {
		return Objective{Goal: "cofre aberto", Short: "pegue a moeda do hash", Steps: []string{"pegue a moeda do hash"}, Target: key, HasTarget: true, Symbol: '¤'}
	}
	if v.Solved {
		return Objective{
			Goal:   "cofre aberto",
			Short:  "aperte , pra voltar no tempo",
			Steps:  []string{"aperte , pra voltar no tempo (dá daqui mesmo)", "ou saia pelo alçapão"},
			Target: v.Exit, HasTarget: true, Symbol: '<',
		}
	}
	if v.Kind == puzzle.Conflict {
		return Objective{Goal: "cofre: merge conflict", Short: vaultKeys, Steps: []string{
			"empurre os blocos de conflito até os marcadores",
			"backspace desfaz · r recomeça",
		}}
	}
	steps := []string{
		"enter em cima de um teste conserta ele...",
		"...mas inverte os vizinhos em cruz. deixe todos verdes",
		"backspace desfaz · r recomeça",
	}
	if q, ok := v.Hint(r.World.Player); ok && v.NeedsHelp() {
		return Objective{Goal: "cofre: testes quebrados", Short: "o ORIG marcou um teste", Steps: append(steps[:2], "o ORIG marcou um teste pra você"),
			Target: q, HasTarget: true, Symbol: '?'}
	}
	return Objective{Goal: "cofre: testes quebrados", Short: vaultKeys, Steps: steps}
}
