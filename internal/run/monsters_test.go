package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

// core.go cresce nas 3 eras; main.go é o maior da era 0, então a origem fica nele
func threeEras() []dungeon.Level {
	era := func(h string, lines int) history.Era {
		return history.Era{Hash: h, Message: h, Files: []history.File{
			{Path: "core.go", Lines: lines, Hash: "core-" + h}, {Path: "main.go", Lines: 500, Hash: "main"},
		}}
	}
	return dungeon.Build([]history.Era{era("era0aaaaaa", 30), era("era1bbbbbb", 300), era("era2cccccc", 900)})
}

// coloca um bug do core.go no mapa da era e o jogador do lado dele
func setup(r *Run, era int) *Monster {
	r.Era = era
	r.World.Map = r.Levels[era].Map
	room := roomOf(r.Levels[era], "core.go")
	m := newBug(room, 0)
	r.monsters[era] = []*Monster{m}
	r.World.Player = m.Pos.Add(world.Left)
	return m
}

// garante que o interior do core.go na era tem o bug dele
func coreWithBug(r *Run, era int) *interior {
	it := r.interiorFor(era, "core.go")
	for _, m := range it.monsters {
		if m.ID == "core.go" {
			return it
		}
	}
	bug := newBug(roomOf(r.Levels[era], "core.go"), 0)
	bug.Pos = biggest(it.level).Rect.Center()
	it.monsters = append(it.monsters, bug)
	return it
}

func hasCoreBug(it *interior) bool {
	for _, m := range it.monsters {
		if m.ID == "core.go" {
			return true
		}
	}
	return false
}

func TestArquivoMaiorBugMaisForte(t *testing.T) {
	ls := threeEras()
	small := newBug(roomOf(ls[0], "core.go"), 0)
	big := newBug(roomOf(ls[2], "core.go"), 0)
	if small.MaxHP >= big.MaxHP || small.Atk > big.Atk {
		t.Errorf("arquivo maior devia ter bug mais forte: %d/%d vs %d/%d", small.MaxHP, small.Atk, big.MaxHP, big.Atk)
	}
	if big.Glyph != 'G' || small.Glyph != 'g' {
		t.Errorf("glyphs = %c e %c, esperava g e G", small.Glyph, big.Glyph)
	}
}

func TestBugLegadoEMaisTeimoso(t *testing.T) {
	room := roomOf(threeEras()[1], "core.go")
	head, legacy := newBug(room, 0), newBug(room, 6)
	if legacy.MaxHP <= head.MaxHP || legacy.Atk <= head.Atk {
		t.Errorf("o mesmo bug 6 eras pra tras devia ser mais forte: %d/%d vs %d/%d",
			legacy.MaxHP, legacy.Atk, head.MaxHP, head.Atk)
	}
}

func TestHashSempreTemGuarda(t *testing.T) {
	r := New(threeEras(), nil)
	it := r.interiorFor(2, r.keyFile[2])
	found := false
	for _, m := range it.monsters {
		if m.ID == r.keyFile[2] {
			found = true
		}
	}
	if !found {
		t.Error("o arquivo com o hash devia ter um bug guardando")
	}
}

func TestEsbarrarComecaBatalha(t *testing.T) {
	r := New(threeEras(), nil)
	m := setup(r, 2)
	r.Move(world.Right)
	if r.Battle() == nil || r.Battle().Enemy != m {
		t.Fatal("esbarrar no monstro devia abrir a batalha")
	}
	if r.World.Player == m.Pos {
		t.Error("o jogador nao pode entrar no lugar do monstro")
	}
	turn := r.World.Turn
	r.Move(world.Left)
	if r.World.Turn != turn {
		t.Error("durante a batalha o mapa fica parado")
	}
}

func TestMatarNoPassadoMudaOFuturo(t *testing.T) {
	r := New(threeEras(), nil)
	coreWithBug(r, 1)
	coreWithBug(r, 2)

	r.Era = 0
	r.inside = coreWithBug(r, 0)
	for _, m := range r.inside.monsters {
		if m.ID == "core.go" {
			r.kill(m)
			break
		}
	}
	r.inside = nil

	for e := 1; e <= 2; e++ {
		if hasCoreBug(r.interiors[interiorKey(e, "core.go")]) {
			t.Errorf("era %d ainda tem o bug do core.go", e)
		}
	}
	delete(r.interiors, interiorKey(2, "core.go"))
	if hasCoreBug(r.interiorFor(2, "core.go")) {
		t.Error("interior gerado depois do paradoxo nao pode ter o bug")
	}
	if r.Paradox != 1 {
		t.Errorf("matar no passado devia criar 1 paradoxo, criou %d", r.Paradox)
	}

	// as eras depois do paradoxo ganham um glitch no mapa
	r.ensureEra(2)
	glitch := 0
	for _, x := range r.monsters[2] {
		if x.Glitch {
			glitch++
		}
	}
	if glitch != 1 {
		t.Errorf("era 2 devia ter 1 glitch, tem %d", glitch)
	}
}

func TestMatarNoHEADNaoCriaParadoxo(t *testing.T) {
	r := New(threeEras(), nil)
	m := setup(r, 2)
	r.kill(m)
	if r.Paradox != 0 {
		t.Error("corrigir bug no presente nao é paradoxo")
	}
}

func TestMorrer(t *testing.T) {
	r := New(threeEras(), nil)
	m := setup(r, 2)
	m.HP, m.MaxHP, m.Atk = 999, 999, 50
	r.Wait() // ele ta do lado, entao a batalha começa
	if r.Battle() == nil {
		t.Fatal("monstro encostado devia comecar a batalha")
	}
	r.Act(ActDebug)
	if !r.Dead || r.HP != 0 {
		t.Fatalf("devia ter morrido, hp=%d", r.HP)
	}
	turn := r.World.Turn
	r.Move(world.Up)
	if r.World.Turn != turn {
		t.Error("morto nao joga")
	}
}

func TestMonstroPersegue(t *testing.T) {
	r := New(threeEras(), nil)
	m := setup(r, 2)
	m.Atk = 0
	start := m.Pos
	r.World.Player = m.Pos.Add(world.Pos{X: -4})
	if !r.World.Map.Walkable(r.World.Player) {
		t.Skip("sala pequena demais pro teste")
	}
	r.Wait()
	if m.Pos.X >= start.X {
		t.Errorf("monstro devia ter andado na direcao do jogador: %v -> %v", start, m.Pos)
	}
}
