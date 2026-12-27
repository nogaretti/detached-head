package run

import "testing"

func TestCafeCuraMetadeEAcaba(t *testing.T) {
	r := New(threeEras(), nil)
	for i := startCoffee; i > 0; i-- {
		r.HP = 1
		if !r.Rest() || r.HP != 1+r.MaxHP()/2 || r.Coffee != i-1 {
			t.Fatalf("hp=%d café=%d", r.HP, r.Coffee)
		}
	}
	if len(r.Monsters()) != 0 {
		t.Error("com café ninguém aparece")
	}
}

func TestCochiloSemCafeAtraiGlitch(t *testing.T) {
	r := New(threeEras(), nil)
	r.HP, r.Coffee = 1, 0
	if !r.Rest() || r.HP != 1+r.MaxHP()/4 {
		t.Fatalf("cochilo cura um quarto: hp=%d", r.HP)
	}
	ms := r.Monsters()
	if len(ms) != 1 || !ms[0].Stray || !r.Danger() || !r.World.Map.Walkable(ms[0].Pos) || ms[0].Pos == r.World.Player {
		t.Fatalf("devia ter um glitch acordado por perto: %+v", ms)
	}
	if r.CreatesParadox(ms[0]) {
		t.Error("matar ele não é paradoxo")
	}
	if r.Rest() {
		t.Error("com ele por perto não dá pra cochilar de novo")
	}
	r.startBattle(ms[0])
	ms[0].HP = 1
	r.Act(ActDebug)
	if r.XP != 0 || r.Paradox != 0 {
		t.Errorf("sem xp nem paradoxo: xp=%d paradoxos=%d", r.XP, r.Paradox)
	}
}

func TestCafeSoNaPrimeiraVezEmCadaEra(t *testing.T) {
	r := New(threeEras(), nil)
	r.Coffee, r.unlocked[1] = 0, true
	r.Travel(-1)
	r.reflog = nil
	r.Travel(1)
	r.reflog = nil
	r.Travel(-1)
	if r.Coffee != 1 {
		t.Errorf("ir e voltar rende um café só, deu %d", r.Coffee)
	}
}

func TestVidaVoltaAndandoSoAteAMetade(t *testing.T) {
	r := New(threeEras(), nil)
	r.HP = r.MaxHP()/2 - 2
	for range regenEvery * 10 {
		r.World.Turn++
		r.tick()
	}
	if r.HP != r.MaxHP()/2 {
		t.Errorf("hp=%d, devia parar em %d", r.HP, r.MaxHP()/2)
	}
}
