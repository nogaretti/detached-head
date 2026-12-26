package world

import "testing"

const sala = `
#####
#.@.#
#...#
#####`

func TestParse(t *testing.T) {
	m, p, err := Parse(sala)
	if err != nil {
		t.Fatal(err)
	}
	if m.W != 5 || m.H != 4 {
		t.Errorf("tamanho = %dx%d, esperava 5x4", m.W, m.H)
	}
	if p != (Pos{2, 1}) {
		t.Errorf("jogador em %v, esperava {2 1}", p)
	}
	if m.At(Pos{0, 0}) != Wall || m.At(p) != Floor {
		t.Error("tiles errados")
	}
	if m.At(Pos{-1, 50}) != Void {
		t.Error("fora do mapa tem que ser Void")
	}

	if _, _, err := Parse("###\n#.#"); err == nil {
		t.Error("mapa sem @ devia dar erro")
	}
}

func TestMove(t *testing.T) {
	m, p, _ := Parse(sala)
	w := &World{Map: m, Player: p}

	if w.Move(Up) {
		t.Error("andou pra dentro da parede")
	}
	if w.Turn != 0 {
		t.Error("bater na parede nao pode gastar turno")
	}

	if !w.Move(Down) || w.Player != (Pos{2, 2}) {
		t.Errorf("devia ter descido, ta em %v", w.Player)
	}
	if !w.Move(Up.Add(Left)) || w.Player != (Pos{1, 1}) {
		t.Errorf("diagonal devia funcionar, ta em %v", w.Player)
	}
	if w.Turn != 2 {
		t.Errorf("turno = %d, esperava 2", w.Turn)
	}
}

func TestNearest(t *testing.T) {
	m, _, _ := Parse(`
#######
#.@...#
#######`)
	if p, ok := m.Nearest(Pos{1, 1}, 3); !ok || p != (Pos{1, 1}) {
		t.Errorf("ja era andavel, veio %v", p)
	}
	if p, ok := m.Nearest(Pos{3, 0}, 3); !ok || p.Y != 1 {
		t.Errorf("devia achar o chao logo abaixo, veio %v", p)
	}
	if _, ok := m.Nearest(Pos{30, 30}, 2); ok {
		t.Error("longe demais, nao devia achar")
	}
}
