package run

import (
	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/puzzle"
	"github.com/nogaretti/detached-head/internal/world"
)

// Em boa parte das eras o hash não fica largado no chão: fica trancado num cofre
// dentro do arquivo, e o cofre só abre resolvendo um puzzle.

// o primeiro cofre (no HEAD) é garantido, pra todo mundo ver como funciona
func (r *Run) wantsVault(era int, file string) bool {
	switch r.traits[era] {
	case TraitMerge:
		return file == r.keyFile[era]
	case TraitSmall:
		return false
	case TraitTests:
		return true
	}
	return era == len(r.Levels)-1 || hashOf("cofre?"+r.Levels[era].Era.Hash)%3 != 0
}

func (r *Run) newVault(era int) *puzzle.Puzzle {
	depth := len(r.Levels) - 1 - era
	seed := hashOf("cofre:" + r.Levels[era].Era.Hash)
	if r.Tutorial {
		return puzzle.NewConflict(seed, -1)
	}
	switch r.traits[era] {
	case TraitMerge:
		return puzzle.NewConflict(seed, depth/2)
	case TraitTests:
		return puzzle.NewTests(seed, depth/2)
	}
	if depth%2 == 0 {
		return puzzle.NewConflict(seed, depth/2)
	}
	return puzzle.NewTests(seed, depth/2)
}

// Vault é o puzzle onde o jogador tá agora (nil se não tá num cofre).
func (r *Run) Vault() *puzzle.Puzzle {
	if r.inVault {
		return r.inside.vault
	}
	return nil
}

// VaultDoor é onde fica a porta do cofre no arquivo atual.
func (r *Run) VaultDoor() (world.Pos, bool) {
	if r.inside == nil || r.inside.vault == nil || r.inVault {
		return world.Pos{}, false
	}
	return r.inside.vaultDoor, true
}

func (r *Run) vaultLevel() *dungeon.Level {
	v := r.inside.vault
	return &dungeon.Level{Map: v.Map, Start: v.Start, Stairs: v.Exit}
}

func (r *Run) enterVault() bool {
	it := r.inside
	r.inVault = true
	r.World.Map = it.vault.Map
	r.World.Player = it.vault.Start
	// se um bloco ficou na entrada, não dá pra aparecer em cima dele
	for _, b := range it.vault.Boxes {
		if b != it.vault.Start {
			continue
		}
		if it.vault.Solved {
			r.World.Player = it.vault.Exit
		} else {
			r.World.Player = it.vault.Reset()
		}
		break
	}
	switch {
	case it.vault.Solved:
		r.say("o cofre já tá aberto.")
	case it.vault.Kind == puzzle.Conflict:
		r.say("o hash tá atrás de um merge conflict.")
	default:
		r.say("o portão só abre com todos os testes passando.")
	}
	return true
}

func (r *Run) leaveVault() {
	r.inVault = false
	r.World.Map = r.inside.level.Map
	r.World.Player = r.inside.vaultDoor
}

func (r *Run) moveInVault(d world.Pos) {
	v := r.inside.vault
	if d.X != 0 && d.Y != 0 {
		return // no cofre só anda reto, senão o puzzle perde a graça
	}
	was := v.Solved
	next, ok := v.Step(r.World.Player, d)
	if !ok {
		return
	}
	r.World.Player = next
	r.World.Turn++
	r.afterPuzzle(was)
	r.pickKey()
	r.tick()
}

func (r *Run) afterPuzzle(was bool) {
	v := r.inside.vault
	if v.Solved && !was {
		if v.Kind == puzzle.Conflict {
			r.say("conflito resolvido! o portão abriu.")
		} else {
			r.say("todos os testes passando! o portão abriu.")
		}
	}
}

// VaultUndo desfaz o último empurrão.
func (r *Run) VaultUndo() bool {
	v := r.Vault()
	if v == nil {
		return false
	}
	p, ok := v.Undo()
	if ok {
		r.World.Player = p
	}
	return ok
}

// VaultReset volta o puzzle pro começo.
func (r *Run) VaultReset() bool {
	v := r.Vault()
	if v == nil || v.Solved {
		return false
	}
	r.World.Player = v.Reset()
	r.say("puzzle recomeçado.")
	return true
}
