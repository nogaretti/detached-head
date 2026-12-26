package dungeon

import (
	"fmt"
	"testing"

	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func TestInteriorConectado(t *testing.T) {
	for n := 1; n <= maxSections; n++ {
		var secs []Section
		for i := range n {
			secs = append(secs, Section{Name: fmt.Sprintf("f%d", i), Start: i*10 + 1, Lines: 5 + i*20})
		}
		l := Interior("x.go", secs)
		if len(l.Rooms) != n {
			t.Fatalf("%d secoes viraram %d camaras", n, len(l.Rooms))
		}
		if l.Map.At(l.Stairs) != world.StairsUp {
			t.Fatalf("n=%d: sem escada de saida", n)
		}
		reach := bfs(l.Map, l.Start)
		if !reach[l.Stairs] {
			t.Errorf("n=%d: nao da pra voltar pra escada", n)
		}
		for _, r := range l.Rooms {
			if !reach[r.Rect.Center()] {
				t.Errorf("n=%d: camara %s isolada", n, r.Label)
			}
		}
	}
}

func TestSalasDeArquivoTemEscada(t *testing.T) {
	l := Build([]history.Era{era("main.go", "lib/a.go")})[0]
	for _, r := range l.Rooms {
		got := l.Map.At(r.Rect.Center())
		if r.Dir && got == world.StairsDown {
			t.Errorf("pasta %q nao devia ter escada", r.Path)
		}
		if !r.Dir && got != world.StairsDown {
			t.Errorf("arquivo %q sem escada no centro", r.Path)
		}
	}
	if !bfs(l.Map, l.Start)[findRoom(l, "lib/a.go").Rect.Center()] {
		t.Error("escada inalcancavel")
	}
}
