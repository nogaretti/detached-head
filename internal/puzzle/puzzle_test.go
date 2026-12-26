package puzzle

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

// joga a solução de verdade pelo Step e confere que o portão abre e o hash fica alcançável
func playConflict(t *testing.T, name string, p *Puzzle) int {
	t.Helper()
	moves, ok := p.SolveConflict(p.Start, 3_000_000)
	if !ok {
		t.Fatalf("%s: sem solução", name)
	}
	pl := p.Start
	for _, d := range moves {
		var moved bool
		if pl, moved = p.Step(pl, d); !moved {
			t.Fatalf("%s: passo %v não andou", name, d)
		}
	}
	if !p.Solved {
		t.Fatalf("%s: terminou a solução e não resolveu", name)
	}
	if p.Path(pl, p.Hash) == nil {
		t.Errorf("%s: portão abriu mas não dá pra chegar no hash", name)
	}
	if p.Path(pl, p.Exit) == nil {
		t.Errorf("%s: não dá pra voltar pra saída", name)
	}
	return len(moves)
}

func TestConflitosTemSolucao(t *testing.T) {
	for i, rows := range conflicts {
		for v, r := range [][]string{rows, mirror(rows), flip(rows), flip(mirror(rows))} {
			p := parse(r)
			if len(p.Boxes) != len(p.Goals) || len(p.Boxes) == 0 {
				t.Fatalf("conflito %d: %d blocos e %d marcadores", i, len(p.Boxes), len(p.Goals))
			}
			if p.Map.At(p.Exit) != world.StairsUp || len(p.Gate) == 0 {
				t.Fatalf("conflito %d: sem saída ou sem portão", i)
			}
			if p.Path(p.Start, p.Hash) != nil {
				t.Fatalf("conflito %d: dá pra pegar o hash sem resolver", i)
			}
			n := playConflict(t, "conflito", p)
			if v == 0 {
				t.Logf("conflito %d: %d passos, %d empurrões", i, n, p.Pushes)
			}
		}
	}
}

func TestTestesTemSolucao(t *testing.T) {
	for depth := range 6 {
		for seed := range uint64(20) {
			p := NewTests(seed, depth)
			presses, ok := p.SolveTests()
			if !ok || p.Solved {
				t.Fatalf("depth %d seed %d: sem solução ou já resolvido", depth, seed)
			}
			if len(presses) > 3 || len(p.Plates) > 12 {
				t.Errorf("depth %d: %d apertos numa grade de %d, difícil demais", depth, len(presses), len(p.Plates))
			}
			pl := p.Start
			for _, q := range presses {
				path := p.Path(pl, q)
				if path == nil && pl != q {
					t.Fatalf("não dá pra chegar no teste %v", q)
				}
				for _, s := range path {
					pl, _ = p.Step(pl, world.Pos{X: s.X - pl.X, Y: s.Y - pl.Y})
				}
				p.Press(pl)
			}
			if !p.Solved || p.Path(pl, p.Hash) == nil {
				t.Fatalf("depth %d seed %d: não abriu", depth, seed)
			}
		}
	}
}

func TestDesfazerEReset(t *testing.T) {
	p := parse(conflicts[0])
	start := p.Boxes[0]
	moves, _ := p.SolveConflict(p.Start, 1000)
	pl := p.Start
	var before world.Pos
	for _, d := range moves {
		before = pl
		pl, _ = p.Step(pl, d)
		if p.Pushes > 0 {
			break
		}
	}
	if p.Boxes[0] == start {
		t.Fatal("devia ter empurrado")
	}
	back, ok := p.Undo()
	if !ok || p.Boxes[0] != start || back != before {
		t.Fatalf("undo errado: %v %v", back, p.Boxes)
	}
	p.Step(back, moves[0])
	if p.Reset() != p.Start || p.Boxes[0] != start || p.Pushes != 0 {
		t.Fatal("reset errado")
	}
}

func TestCantoTrava(t *testing.T) {
	p := parse([]string{
		"#######",
		"##$####",
		"##=####",
		"#..o..#",
		"#B....#",
		"#<@...#",
		"#######",
	})
	if !p.Stuck() {
		t.Error("bloco no canto devia travar")
	}
}

func TestDicaDosTestes(t *testing.T) {
	p := NewTests(7, 0)
	pl := p.Start
	if p.NeedsHelp() {
		t.Fatal("ainda não precisa de ajuda")
	}
	if len(p.Preview(p.Plates[4])) != 5 {
		t.Error("o teste do meio inverte ele e mais 4")
	}
	p.Reset()
	if !p.NeedsHelp() {
		t.Error("depois de recomeçar o ORIG ajuda")
	}
	// seguindo só as dicas resolve
	for range 10 {
		q, ok := p.Hint(pl)
		if !ok {
			break
		}
		pl = q
		p.Press(q)
	}
	if !p.Solved {
		t.Error("as dicas deviam resolver")
	}
}
