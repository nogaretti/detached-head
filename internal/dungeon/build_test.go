package dungeon

import (
	"fmt"
	"testing"

	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func era(paths ...string) history.Era {
	e := history.Era{}
	for i, p := range paths {
		e.Files = append(e.Files, history.File{Path: p, Lines: 10 + i*40})
	}
	return e
}

// repo falso grande, com pastas aninhadas
func bigEra(n int) history.Era {
	var paths []string
	for i := range n {
		paths = append(paths, fmt.Sprintf("pkg%d/sub%d/arquivo%d.go", i%7, i%3, i))
	}
	paths = append(paths, "main.go", "README.md", "go.mod")
	return era(paths...)
}

func findRoom(l Level, path string) *Room {
	for i := range l.Rooms {
		if !l.Rooms[i].Dir && l.Rooms[i].Path == path {
			return &l.Rooms[i]
		}
	}
	return nil
}

func TestArquivoNaoMudaDeLugar(t *testing.T) {
	levels := Build([]history.Era{
		era("main.go", "lib/a.go"),
		era("main.go", "lib/a.go", "lib/b.go", "cmd/x/main.go", "docs/README.md"),
		era("lib/a.go", "outro.go"),
	})

	// o lib/a.go muda de tamanho entre as eras (o era() varia as linhas), mas o centro não pode mudar
	var first world.Pos
	for i, l := range levels {
		r := findRoom(l, "lib/a.go")
		if r == nil {
			t.Fatalf("era %d sem lib/a.go", i)
		}
		if i == 0 {
			first = r.Rect.Center()
		}
		if r.Rect.Center() != first {
			t.Errorf("era %d: centro de lib/a.go mudou de %v pra %v", i, first, r.Rect.Center())
		}
	}

	if findRoom(levels[2], "main.go") != nil {
		t.Error("main.go nao existe na era 2")
	}
}

func TestSalasNaoSeSobrepoem(t *testing.T) {
	l := Build([]history.Era{bigEra(150)})[0]
	for i, a := range l.Rooms {
		for _, b := range l.Rooms[i+1:] {
			if overlap(a.Rect, b.Rect) {
				t.Fatalf("%q e %q se sobrepoem", a.Path, b.Path)
			}
		}
	}
}

func overlap(a, b Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestTudoConectado(t *testing.T) {
	l := Build([]history.Era{bigEra(150)})[0]
	reach := bfs(l.Map, l.Start)

	if !reach[l.Start] {
		t.Fatal("o inicio nao é andavel")
	}
	for _, r := range l.Rooms {
		if !reach[r.Rect.Center()] {
			t.Errorf("sala %q ficou isolada", r.Path)
		}
	}
}

func bfs(m *world.Map, start world.Pos) map[world.Pos]bool {
	seen := map[world.Pos]bool{}
	if !m.Walkable(start) {
		return seen
	}
	queue := []world.Pos{start}
	seen[start] = true
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range []world.Pos{world.Up, world.Down, world.Left, world.Right} {
			n := p.Add(d)
			if m.Walkable(n) && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return seen
}

func TestMesmoResultadoSempre(t *testing.T) {
	a := Build([]history.Era{bigEra(80)})[0]
	b := Build([]history.Era{bigEra(80)})[0]
	for y := range a.Map.H {
		for x := range a.Map.W {
			p := world.Pos{X: x, Y: y}
			if a.Map.At(p) != b.Map.At(p) {
				t.Fatalf("mapas diferentes em %v", p)
			}
		}
	}
}
