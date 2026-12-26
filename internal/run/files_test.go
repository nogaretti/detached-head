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
		t.Errorf("core.go tem 2 funcoes, interior tem %d camaras", got)
	}
	if r.Travel(-1) {
		t.Error("nao pode viajar de dentro do arquivo")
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
		t.Error("voltar no mesmo arquivo tem que manter o que aconteceu la")
	}
}

func TestInteractForaDaEscadaNaoFazNada(t *testing.T) {
	r := New(threeEras(), nil)
	r.World.Player = r.Levels[2].Start
	if r.Interact() {
		t.Error("na praca nao tem escada")
	}
}
