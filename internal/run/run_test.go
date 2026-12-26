package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func levels() []dungeon.Level {
	return dungeon.Build([]history.Era{
		{Hash: "aaaaaaaaaa", Message: "inicio", Files: []history.File{{Path: "main.go", Lines: 10}}},
		{Hash: "bbbbbbbbbb", Message: "lib", Files: []history.File{
			{Path: "main.go", Lines: 40}, {Path: "lib/novo.go", Lines: 300},
		}},
	})
}

func roomOf(l dungeon.Level, path string) dungeon.Room {
	for _, r := range l.Rooms {
		if r.Path == path && !r.Dir {
			return r
		}
	}
	panic("sala nao encontrada: " + path)
}

func TestComecaNoHEAD(t *testing.T) {
	r := New(levels(), nil)
	if r.Era != 1 || r.Charges != MaxCharges || r.InReflog() {
		t.Errorf("estado inicial errado: era=%d cargas=%d", r.Era, r.Charges)
	}
}

func TestViagemMantemPosicao(t *testing.T) {
	r := New(levels(), nil)
	r.World.Player = r.Levels[1].Start // a raiz existe nas duas eras

	if !r.Travel(-1) {
		t.Fatal("devia conseguir voltar pro passado")
	}
	if r.Era != 0 || r.World.Map != r.Levels[0].Map {
		t.Error("nao trocou de era")
	}
	if r.World.Player != r.Levels[1].Start || r.Charges != MaxCharges-1 {
		t.Errorf("posicao ou carga errada: %v, %d", r.World.Player, r.Charges)
	}
	if r.Travel(-1) {
		t.Error("nao existe era antes da 0")
	}
}

func TestCaiNoReflogEVolta(t *testing.T) {
	r := New(levels(), nil)
	novo := roomOf(r.Levels[1], "lib/novo.go").Rect.Center()
	if r.Levels[0].Map.Walkable(novo) {
		t.Skip("a sala nova coincidiu com chao no passado, teste nao se aplica")
	}
	r.World.Player = novo

	r.Travel(-1)
	if !r.InReflog() {
		t.Fatal("lib/novo.go nao existia na era 0, devia cair no reflog")
	}
	if r.Travel(1) {
		t.Error("nao pode viajar de dentro do reflog")
	}

	// teleporta pro lado do portal e entra nele
	exit := portal(t, r.World.Map)
	for _, d := range []world.Pos{world.Up, world.Down, world.Left, world.Right} {
		if p := exit.Add(d); r.World.Map.At(p) == world.Floor {
			r.World.Player = p
			r.Move(world.Pos{X: -d.X, Y: -d.Y})
			break
		}
	}

	if r.InReflog() {
		t.Fatal("entrou no portal e continuou no reflog")
	}
	if r.Era != 0 || !r.Levels[0].Map.Walkable(r.World.Player) {
		t.Errorf("tinha que voltar pra um chao da era 0, ta em %v", r.World.Player)
	}
}

func portal(t *testing.T, m *world.Map) world.Pos {
	for y := range m.H {
		for x := range m.W {
			if m.At(world.Pos{X: x, Y: y}) == world.Portal {
				return world.Pos{X: x, Y: y}
			}
		}
	}
	t.Fatal("sem portal")
	return world.Pos{}
}

func TestCargasAcabamERecarregam(t *testing.T) {
	r := New(levels(), nil)
	r.World.Player = r.Levels[1].Start
	for range MaxCharges {
		r.Travel(-1)
		r.Travel(1)
	}
	if r.Charges != 0 {
		t.Fatalf("devia ter gastado tudo, sobrou %d", r.Charges)
	}
	if r.Travel(-1) {
		t.Error("viajou sem carga")
	}

	// anda de um lado pro outro até recarregar
	for i := 0; r.Charges == 0 && i < RechargeEvery*2; i++ {
		d := world.Right
		if i%2 == 1 {
			d = world.Left
		}
		r.Move(d)
	}
	if r.Charges != 1 {
		t.Errorf("depois de andar devia ter 1 carga, tem %d", r.Charges)
	}
}
