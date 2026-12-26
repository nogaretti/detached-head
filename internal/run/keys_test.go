package run

import (
	"fmt"
	"testing"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func keyEras() []dungeon.Level {
	return dungeon.Build([]history.Era{
		{Hash: "aaaaaaaa", Files: []history.File{{Path: "a.go", Lines: 50, Hash: "1"}, {Path: "b.go", Lines: 50, Hash: "2"}}},
		{Hash: "bbbbbbbb", Files: []history.File{
			{Path: "a.go", Lines: 50, Hash: "1"},  // igual
			{Path: "b.go", Lines: 80, Hash: "2x"}, // modificado
			{Path: "c.go", Lines: 10, Hash: "3"},  // novo
			{Path: "go.sum", Lines: 9, Hash: "4"}, // ignorado
		}},
		{Hash: "cccccccc", Files: []history.File{
			{Path: "a.go", Lines: 50, Hash: "1"}, {Path: "b.go", Lines: 80, Hash: "2x"}, {Path: "c.go", Lines: 10, Hash: "3"},
		}},
	})
}

func TestArquivosModificados(t *testing.T) {
	ch := changedFiles(keyEras())
	if got := ch[1]; len(got) != 2 || got[0] != "b.go" || got[1] != "c.go" {
		t.Errorf("era 1 mudou b.go e c.go, veio %v", got)
	}
	if len(ch[2]) != 0 {
		t.Errorf("era 2 nao mudou nada, veio %v", ch[2])
	}
}

func TestNoMaximoCincoSuspeitos(t *testing.T) {
	var before, after []history.File
	for i := range 40 {
		before = append(before, history.File{Path: fmt.Sprintf("f%02d.go", i), Lines: 10, Hash: "a"})
		after = append(after, history.File{Path: fmt.Sprintf("f%02d.go", i), Lines: 10 + i, Hash: "b"})
	}
	ls := dungeon.Build([]history.Era{{Hash: "x", Files: before}, {Hash: "y", Files: after}})
	got := changedFiles(ls)[1]
	if len(got) != maxSuspects {
		t.Fatalf("esperava %d suspeitos, veio %d", maxSuspects, len(got))
	}
	// os que mais cresceram são os últimos (f35..f39)
	if got[0] != "f35.go" || got[4] != "f39.go" {
		t.Errorf("devia pegar os que mais mudaram: %v", got)
	}
}

func TestSuspeitosPreferemCodigo(t *testing.T) {
	ls := dungeon.Build([]history.Era{
		{Hash: "x", Files: []history.File{{Path: "pt.json", Lines: 10, Hash: "a"}}},
		{Hash: "y", Files: []history.File{
			{Path: "pt.json", Lines: 5000, Hash: "b"},
			{Path: "a.go", Lines: 3, Hash: "c"}, {Path: "b.go", Lines: 3, Hash: "d"},
			{Path: "c.py", Lines: 3, Hash: "e"}, {Path: "d.js", Lines: 3, Hash: "f"}, {Path: "e.sh", Lines: 3, Hash: "g"},
		}},
	})
	for _, f := range changedFiles(ls)[1] {
		if f == "pt.json" {
			t.Error("com 5 arquivos de codigo mudados, o json nao devia ser suspeito")
		}
	}
}

func TestEraSemMudancaEPassagemLivre(t *testing.T) {
	r := New(keyEras(), nil)
	r.World.Player = r.Levels[2].Start
	if !r.HasKey() || !r.Travel(-1) {
		t.Fatal("da era 2 pra 1 nada mudou, devia ser livre")
	}
	if r.HasKey() || r.Travel(-1) {
		t.Fatal("da era 1 pra 0 precisa do hash")
	}
}

func TestPegarOHash(t *testing.T) {
	r := New(keyEras(), nil)
	r.World.Player = r.Levels[2].Start
	r.Travel(-1)

	file := r.keyFile[1]
	if file != "b.go" && file != "c.go" {
		t.Fatalf("o hash tinha que estar num arquivo modificado, ta em %q", file)
	}
	r.World.Player = roomOf(r.Levels[1], file).Rect.Center()
	r.Interact()
	key, ok := r.KeyPos()
	if !ok {
		t.Fatal("o arquivo com o hash nao tem o ¤")
	}
	if r.Objective().Target != key {
		t.Error("o objetivo devia apontar pro hash")
	}
	r.inside.monsters = nil

	// anda até o hash pelo vizinho
	for _, d := range []world.Pos{world.Left, world.Right, world.Up, world.Down} {
		if p := key.Add(d); r.World.Map.At(p) == world.Floor {
			r.World.Player = p
			r.Move(world.Pos{X: -d.X, Y: -d.Y})
			break
		}
	}
	if !r.HasKey() {
		t.Fatal("pisar no ¤ devia liberar a volta no tempo")
	}
	if _, ok := r.KeyPos(); ok {
		t.Error("o hash some depois de pegar")
	}
	r.World.Player = r.Level().Stairs
	r.Interact()
	if !r.Checked(file) {
		t.Error("o arquivo devia ficar marcado como vasculhado")
	}
}

func TestFuturoSempreLivre(t *testing.T) {
	r := New(keyEras(), nil)
	r.World.Player = r.Levels[2].Start
	r.Travel(-1)
	if !r.Travel(1) {
		t.Error("voltar pro futuro nao precisa de hash")
	}
}

func TestBussolaNaoFicaTrocando(t *testing.T) {
	r := New(keyEras(), nil)
	r.World.Player = r.Levels[2].Start
	r.Travel(-1) // era 1 tem 2 suspeitos (b.go e c.go)
	first := r.Objective().Target
	// anda pro outro lado: o alvo continua o mesmo até vasculhar
	for _, f := range r.Changed() {
		if c := roomOf(r.Levels[1], f).Rect.Center(); c != first {
			r.World.Player = c
		}
	}
	if r.Objective().Target != first {
		t.Error("a bussola trocou de alvo antes de vasculhar o primeiro")
	}
}
