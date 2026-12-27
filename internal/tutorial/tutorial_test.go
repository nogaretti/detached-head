package tutorial

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

func TestRepoDoTreino(t *testing.T) {
	levels, files := Repo()
	r := run.New(levels, files)
	r.Tutorial = true
	if len(r.Changed()) != 1 || r.Changed()[0] != "main.go" {
		t.Fatalf("só o main.go devia mudar, mudou %v", r.Changed())
	}
	if r.OriginFile == "main.go" {
		t.Fatal("a origem não pode ser no main.go, senão o boss aparece no fim do treino")
	}
}

// joga o treino do jeito que o ORIG ensina: entra no main.go, abre o cofre, pega o hash e volta no tempo
func TestTreinoDaPraTerminar(t *testing.T) {
	levels, files := Repo()
	r := run.New(levels, files)
	r.Tutorial = true
	step := func() {
		if b := r.Battle(); b != nil {
			if b.Done {
				r.EndBattle()
			} else {
				r.Act(run.ActDebug)
			}
			return
		}
		r.AutoStep(true)
	}
	walk := func(cond func() bool) {
		for i := 0; i < 500 && !cond() && !r.Over(); i++ {
			if o := r.Objective(); o.HasTarget && o.Target == r.World.Player {
				r.Interact()
				continue
			}
			step()
		}
	}
	walk(func() bool { return r.File() == "main.go" })
	walk(func() bool { return r.Vault() != nil })
	v := r.Vault()
	if v == nil {
		t.Fatal("o main.go do HEAD devia ter cofre")
	}
	moves, ok := v.SolveConflict(r.World.Player, 100000)
	if !ok || len(moves) > 10 {
		t.Fatalf("o cofre do treino tem que ser o fácil (%d passos)", len(moves))
	}
	for _, d := range moves {
		r.Move(d)
	}
	walk(r.HasKey)
	if !r.HasKey() || r.Dead {
		t.Fatal("devia ter pegado o hash")
	}
	if !r.Travel(-1) || r.Era != 0 || r.File() != "main.go" {
		t.Fatalf("a viagem leva pro main.go antigo: era %d arquivo %q", r.Era, r.File())
	}
	if len(r.Monsters()) != 0 {
		t.Error("no treino o passado não tem monstro")
	}
	_ = world.Pos{}
}
