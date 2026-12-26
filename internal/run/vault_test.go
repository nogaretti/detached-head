package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/puzzle"
	"github.com/nogaretti/detached-head/internal/world"
)

func TestCofreNoHEAD(t *testing.T) {
	r := New(threeEras(), nil)
	if r.keyFile[2] != "core.go" {
		t.Fatalf("o hash devia estar no core.go, tá em %q", r.keyFile[2])
	}
	r.World.Player = roomOf(r.Levels[2], "core.go").Rect.Center()
	r.Interact()
	r.inside.monsters = nil
	door, ok := r.VaultDoor()
	if !ok || r.World.Map.At(door) != world.VaultDoor {
		t.Fatal("no HEAD o hash sempre fica num cofre")
	}
	if _, ok := r.KeyPos(); ok {
		t.Error("com cofre o hash não fica no chão")
	}

	r.World.Player = door
	r.Interact()
	v := r.Vault()
	if v == nil || v.Kind != puzzle.Conflict || r.Monsters() != nil {
		t.Fatal("devia estar no cofre do merge conflict, sem monstro")
	}
	if r.Travel(-1) {
		t.Fatal("sem o hash não dá pra viajar")
	}

	// anda, empurra, desfaz e recomeça
	start := r.World.Player
	moves, _ := v.SolveConflict(start, 1_000_000)
	for _, d := range moves {
		r.Move(d)
		if v.Pushes > 0 {
			break
		}
	}
	pushed := r.World.Player
	if !r.VaultUndo() || v.Pushes != 0 || r.World.Player == pushed {
		t.Error("backspace devia desfazer o empurrão")
	}
	r.Move(world.Right)
	if !r.VaultReset() || r.World.Player != start {
		t.Error("r devia voltar pro começo")
	}
	diag := r.World.Player
	r.Move(world.Pos{X: 1, Y: -1})
	if r.World.Player != diag {
		t.Error("no cofre não anda na diagonal")
	}

	solveVault(t, r)
	key, ok := r.KeyPos()
	if !ok || r.Objective().Target != key {
		t.Fatal("aberto, o objetivo é a moeda")
	}
	walkTo(t, r, key)
	if !r.HasKey() {
		t.Fatal("pegou a moeda, tem que ter o hash")
	}
	// viajar de dentro do cofre leva pro mesmo arquivo no passado
	if !r.Travel(-1) || r.Era != 1 || r.Vault() != nil || r.File() != "core.go" {
		t.Errorf("viagem do cofre: era=%d arquivo=%q", r.Era, r.File())
	}
}

func TestCofreGuardaProgresso(t *testing.T) {
	r := New(threeEras(), nil)
	r.World.Player = roomOf(r.Levels[2], "core.go").Rect.Center()
	r.Interact()
	r.inside.monsters = nil
	door, _ := r.VaultDoor()
	r.World.Player = door
	r.Interact()
	solveVault(t, r)
	r.World.Player = r.Level().Stairs
	r.Interact()
	if r.Vault() != nil || r.World.Player != door {
		t.Fatal("o alçapão do cofre volta pra porta")
	}
	r.Interact()
	if !r.Vault().Solved {
		t.Error("o cofre resolvido continua aberto")
	}
}
