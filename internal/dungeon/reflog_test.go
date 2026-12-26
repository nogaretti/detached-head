package dungeon

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func findPortal(m *world.Map) (world.Pos, bool) {
	for y := range m.H {
		for x := range m.W {
			if m.At(world.Pos{X: x, Y: y}) == world.Portal {
				return world.Pos{X: x, Y: y}, true
			}
		}
	}
	return world.Pos{}, false
}

func TestReflogSempreTemSaida(t *testing.T) {
	for seed := range uint64(200) {
		l := Reflog(seed, []string{"velho.go", "apagado.md"})
		exit, ok := findPortal(l.Map)
		if !ok {
			t.Fatalf("seed %d: reflog sem portal", seed)
		}
		if !bfs(l.Map, l.Start)[exit] {
			t.Fatalf("seed %d: nao da pra chegar no portal", seed)
		}
		if len(l.Notes) != 2 {
			t.Fatalf("seed %d: esperava 2 ecos, veio %d", seed, len(l.Notes))
		}
	}
}

func TestReflogDeterministico(t *testing.T) {
	a, b := Reflog(42, nil), Reflog(42, nil)
	pa, _ := findPortal(a.Map)
	pb, _ := findPortal(b.Map)
	if pa != pb {
		t.Error("mesmo seed gerou reflogs diferentes")
	}
}
