package run

import (
	"fmt"
	"testing"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/puzzle"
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
		t.Errorf("era 2 não mudou nada, veio %v", ch[2])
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
			t.Error("com 5 arquivos de código mudados, o json não devia ser suspeito")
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
		t.Fatalf("o hash tinha que estar num arquivo modificado, tá em %q", file)
	}
	r.World.Player = roomOf(r.Levels[1], file).Rect.Center()
	r.Interact()
	r.inside.monsters = nil
	grabKey(t, r)
	if !r.HasKey() {
		t.Fatal("pisar no ¤ devia liberar a volta no tempo")
	}
	if _, ok := r.KeyPos(); ok {
		t.Error("o hash some depois de pegar")
	}
	if r.inVault {
		r.World.Player = r.Level().Stairs
		r.Interact()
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
		t.Error("voltar pro futuro não precisa de hash")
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
		t.Error("a bússola trocou de alvo antes de vasculhar o primeiro")
	}
}

// grabKey pega o hash do arquivo onde o jogador tá, resolvendo o cofre se tiver
func grabKey(t *testing.T, r *Run) {
	t.Helper()
	if door, ok := r.VaultDoor(); ok {
		if r.Objective().Target != door {
			t.Error("o objetivo devia apontar pra porta do cofre")
		}
		r.World.Player = door
		r.Interact()
		solveVault(t, r)
	}
	key, ok := r.KeyPos()
	if !ok {
		t.Fatal("o arquivo com o hash não tem o ¤")
	}
	if r.Objective().Target != key {
		t.Error("o objetivo devia apontar pro hash")
	}
	walkTo(t, r, key)
}

func walkTo(t *testing.T, r *Run, to world.Pos) {
	t.Helper()
	for range 500 {
		if r.World.Player == to {
			return
		}
		path := r.findPath(to)
		if len(path) == 0 {
			t.Fatalf("sem caminho até %v", to)
		}
		n := path[0]
		r.Move(world.Pos{X: n.X - r.World.Player.X, Y: n.Y - r.World.Player.Y})
	}
	t.Fatalf("não chegou em %v", to)
}

// resolve o puzzle do cofre passando pelos comandos de verdade (Move e Interact)
func solveVault(t *testing.T, r *Run) {
	t.Helper()
	v := r.Vault()
	if v == nil {
		t.Fatal("não entrou no cofre")
	}
	if v.Kind == puzzle.Conflict {
		moves, ok := v.SolveConflict(r.World.Player, 3_000_000)
		if !ok {
			t.Fatal("cofre sem solução")
		}
		for _, d := range moves {
			r.Move(d)
		}
	} else {
		presses, _ := v.SolveTests()
		for _, q := range presses {
			walkTo(t, r, q)
			r.Interact()
		}
	}
	if !v.Solved {
		t.Fatal("o cofre devia ter aberto")
	}
}
