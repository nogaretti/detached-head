package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

// viaja pra gênese e entra no arquivo da origem
func enterOrigin(t *testing.T, r *Run) {
	t.Helper()
	r.World.Player = r.Levels[len(r.Levels)-1].Start
	for r.Era > 0 {
		r.unlocked[r.Era-1] = true
		if !r.Travel(-1) {
			t.Fatal("não conseguiu viajar")
		}
	}
	door, ok := r.OriginDoor()
	if !ok {
		t.Fatal("sem porta da origem")
	}
	r.World.Player = door
	if !r.Interact() || !r.OriginVisible() {
		t.Fatal("devia ter entrado no arquivo da origem")
	}
}

func TestOrigemNoMaiorArquivoDoPrimeiroCommit(t *testing.T) {
	r := New(threeEras(), nil)
	if r.OriginFile != "main.go" {
		t.Errorf("origem em %q, devia ser no main.go", r.OriginFile)
	}
}

func TestReflexoGuardaAOrigem(t *testing.T) {
	r := New(threeEras(), nil)
	enterOrigin(t, r)

	guard := r.monsterAt(r.Origin)
	if guard == nil || guard.ID != mirrorID || guard.Glyph != '@' {
		t.Fatalf("a origem devia ter o reflexo em cima, tem %+v", guard)
	}
	if r.World.Player == r.Origin {
		t.Error("o jogador não pode nascer em cima da origem")
	}
}

func TestVencer(t *testing.T) {
	r := New(threeEras(), nil)
	enterOrigin(t, r)
	r.kill(r.monsterAt(r.Origin))
	r.inside.monsters = nil

	for _, d := range []world.Pos{world.Left, world.Right, world.Up, world.Down} {
		if p := r.Origin.Add(d); r.World.Map.At(p) == world.Floor {
			r.World.Player = p
			r.Move(world.Pos{X: -d.X, Y: -d.Y})
			break
		}
	}
	if !r.Won {
		t.Fatal("pisar na origem devia vencer o jogo")
	}
	turn := r.World.Turn
	r.Wait()
	if r.World.Turn != turn {
		t.Error("depois de vencer o jogo para")
	}
}
