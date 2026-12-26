package run

import "testing"

type fakeSource map[string]string

func (f fakeSource) Blob(hash string) ([]byte, error) { return []byte(f[hash]), nil }

func TestEntrarESairDoArquivo(t *testing.T) {
	ls := threeEras()
	src := fakeSource{}
	for i := range ls {
		for j := range ls[i].Era.Files {
			ls[i].Era.Files[j].Hash = "h-" + ls[i].Era.Files[j].Path
		}
	}
	src["h-core.go"] = "package x\n\nfunc A() {\n}\n\nfunc B() {\n\tx := 1\n\t_ = x\n}\n"

	r := New(ls, src)
	door := roomOf(r.Levels[2], "core.go").Rect.Center()
	r.World.Player = door
	if !r.Interact() || !r.InFile() || r.File() != "core.go" {
		t.Fatal("devia ter entrado no core.go")
	}
	if got := len(r.Level().Rooms); got != 2 {
		t.Errorf("core.go tem 2 funções, interior tem %d câmaras", got)
	}

	r.World.Player = r.Level().Stairs
	r.Interact()
	if r.InFile() || r.World.Player != door || r.World.Map != r.Levels[2].Map {
		t.Error("sair tinha que voltar pra escada do mapa da era")
	}
}

func TestInteriorContinuaIgual(t *testing.T) {
	r := New(threeEras(), nil)
	a := r.interiorFor(2, "core.go")
	a.monsters = nil
	if b := r.interiorFor(2, "core.go"); b != a || len(b.monsters) != 0 {
		t.Error("voltar no mesmo arquivo tem que manter o que aconteceu lá")
	}
}

func TestInteractForaDaEscadaNaoFazNada(t *testing.T) {
	r := New(threeEras(), nil)
	r.World.Player = r.Levels[2].Start
	if r.Interact() {
		t.Error("na praça não tem escada")
	}
}

func TestViajarDeDentroDoArquivo(t *testing.T) {
	r := New(threeEras(), nil)
	r.unlocked[1] = true
	r.World.Player = roomOf(r.Levels[2], "core.go").Rect.Center()
	r.Interact()
	r.inside.monsters = nil
	r.World.Player = r.inside.level.Rooms[0].Rect.Center()

	if !r.Travel(-1) {
		t.Fatal("com o hash dá pra viajar de dentro do arquivo")
	}
	if r.Era != 1 || r.File() != "core.go" {
		t.Fatalf("devia estar no core.go da era 1, tá na era %d em %q", r.Era, r.File())
	}
	if !r.World.Map.Walkable(r.World.Player) {
		t.Error("caiu num lugar que não e chão")
	}

	// saindo do arquivo, a porta é a da era nova
	r.World.Player = r.Level().Stairs
	r.Interact()
	if r.World.Player != roomOf(r.Levels[1], "core.go").Rect.Center() || r.World.Map != r.Levels[1].Map {
		t.Error("saiu no lugar errado")
	}
}

func TestArquivoQueNaoExistiaVaiProReflog(t *testing.T) {
	r := New(levels(), nil) // lib/novo.go só existe na era 1
	r.unlocked[0] = true
	door := roomOf(r.Levels[1], "lib/novo.go").Rect.Center()
	r.World.Player = door
	r.Interact()
	r.inside.monsters = nil
	r.Travel(-1)
	if !r.InReflog() || r.InFile() {
		t.Fatal("o arquivo não existia no passado, devia cair no reflog")
	}
}

func TestBugMostraLinhaDeCodigo(t *testing.T) {
	ls := threeEras()
	for i := range ls {
		for j := range ls[i].Era.Files {
			ls[i].Era.Files[j].Hash = "h-" + ls[i].Era.Files[j].Path
		}
	}
	src := fakeSource{"h-core.go": "package x\n\nfunc Grande() {\n\tresultado := calcula(42)\n\tif resultado < 0 {\n\t\tpanic(\"negativo\")\n\t}\n}\n"}
	r := New(ls, src)
	r.keyFile[2] = "core.go" // arquivo do hash sempre tem bug
	it := r.interiorFor(2, "core.go")
	for _, m := range it.monsters {
		if m.ID == "core.go" && m.Snippet != "" && m.Where == "Grande" {
			return
		}
	}
	t.Errorf("o bug devia ter uma linha de código da função Grande: %+v", it.monsters[0])
}
