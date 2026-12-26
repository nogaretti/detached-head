package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func TestOrigemNoMaiorArquivoDoPrimeiroCommit(t *testing.T) {
	r := New(levels())
	if r.Origin != roomOf(r.Levels[0], "main.go").Rect.Center() {
		t.Errorf("origem em %v, devia ser no centro do main.go", r.Origin)
	}
}

func TestReflexoGuardaAOrigem(t *testing.T) {
	r := New(levels())
	r.Era = 0
	r.World.Map = r.Levels[0].Map
	r.ensureEra(0)

	guard := r.monsterAt(r.Origin)
	if guard == nil || guard.ID != mirrorID || guard.Glyph != '@' {
		t.Fatalf("a origem devia ter o reflexo em cima, tem %+v", guard)
	}
	n := 0
	for _, m := range r.Monsters() {
		if m.Pos == r.Origin {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d monstros em cima da origem", n)
	}
}

func TestVencer(t *testing.T) {
	r := New(levels())
	r.Era = 0
	r.World.Map = r.Levels[0].Map
	r.ensureEra(0)
	r.kill(r.monsterAt(r.Origin))

	r.monsters[0] = nil // tira o resto pra ninguem atrapalhar
	r.World.Player = r.Origin.Add(world.Left)
	r.Move(world.Right)

	if !r.Won {
		t.Fatal("pisar na origem devia vencer o jogo")
	}
	turn := r.World.Turn
	r.Wait()
	if r.World.Turn != turn {
		t.Error("depois de vencer o jogo para")
	}
}
