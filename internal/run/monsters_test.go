package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

// 3 eras com o mesmo arquivo crescendo
func threeEras() []dungeon.Level {
	era := func(h string, lines int) history.Era {
		return history.Era{Hash: h, Message: h, Files: []history.File{{Path: "core.go", Lines: lines}}}
	}
	return dungeon.Build([]history.Era{era("era0aaaaaa", 30), era("era1bbbbbb", 300), era("era2cccccc", 900)})
}

// coloca um bug do core.go na era e o jogador do lado dele
func setup(r *Run, era int) *Monster {
	r.Era = era
	r.World.Map = r.Levels[era].Map
	room := roomOf(r.Levels[era], "core.go")
	m := newBug(room)
	r.monsters[era] = []*Monster{m}
	r.World.Player = m.Pos.Add(world.Left)
	return m
}

func TestBugMaisForteNoFuturo(t *testing.T) {
	ls := threeEras()
	old := newBug(roomOf(ls[0], "core.go"))
	now := newBug(roomOf(ls[2], "core.go"))
	if old.MaxHP >= now.MaxHP || old.Atk > now.Atk {
		t.Errorf("no passado o bug devia ser mais fraco: %d/%d vs %d/%d", old.MaxHP, old.Atk, now.MaxHP, now.Atk)
	}
	if now.Glyph != 'G' || old.Glyph != 'g' {
		t.Errorf("glyphs = %c e %c, esperava g e G", old.Glyph, now.Glyph)
	}
}

func TestAtacarEsbarrando(t *testing.T) {
	r := New(threeEras())
	m := setup(r, 2)
	hp := m.HP
	r.Move(world.Right)
	if m.HP >= hp {
		t.Error("esbarrar no monstro devia causar dano")
	}
	if r.World.Player == m.Pos {
		t.Error("o jogador nao pode entrar no lugar do monstro")
	}
}

func TestMatarNoPassadoMudaOFuturo(t *testing.T) {
	r := New(threeEras())
	r.ensureEra(1)
	r.monsters[1] = append(r.monsters[1], newBug(roomOf(r.Levels[1], "core.go")))
	r.monsters[2] = append(r.monsters[2], newBug(roomOf(r.Levels[2], "core.go")))

	m := setup(r, 0)
	r.kill(m)

	for e := 1; e <= 2; e++ {
		for _, x := range r.monsters[e] {
			if x.ID == "core.go" {
				t.Errorf("era %d ainda tem o bug do core.go", e)
			}
		}
	}
	if r.Paradox != 1 {
		t.Errorf("matar no passado devia criar 1 paradoxo, criou %d", r.Paradox)
	}

	// as eras depois do paradoxo ganham um glitch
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
	r := New(threeEras())
	m := setup(r, 2)
	r.kill(m)
	if r.Paradox != 0 {
		t.Error("corrigir bug no presente nao é paradoxo")
	}
}

func TestMorrer(t *testing.T) {
	r := New(threeEras())
	m := setup(r, 2)
	m.HP, m.MaxHP, m.Atk = 999, 999, 50
	r.Wait()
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
	r := New(threeEras())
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
