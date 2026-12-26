package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func TestAutoStepChegaNoObjetivo(t *testing.T) {
	r := New(threeEras(), nil)
	r.World.Player = r.Levels[2].Start
	target := r.Objective().Target
	for i := 0; i < 500 && r.AutoStep(false); i++ {
	}
	if r.World.Player != target && r.Battle() == nil && !r.Danger() {
		t.Errorf("devia ter chegado no alvo %v, parou em %v", target, r.World.Player)
	}
}

func TestAutoStepParaComPerigo(t *testing.T) {
	r := New(threeEras(), nil)
	m := setup(r, 2)
	r.World.Player = m.Pos.Add(world.Pos{X: -3})
	if r.AutoStep(false) {
		t.Error("com bug perto o auto não anda")
	}
}

func TestDescansar(t *testing.T) {
	r := New(threeEras(), nil)
	r.HP = 10
	if n := r.Rest(); n == 0 || r.HP != r.MaxHP() {
		t.Errorf("descansou %d turnos e ficou com %d", n, r.HP)
	}
	m := setup(r, 2)
	_ = m
	r.HP = 10
	if r.Rest() != 0 {
		t.Error("não dá pra descansar com bug do lado")
	}
}

func TestHotfixCura(t *testing.T) {
	r := New(threeEras(), nil)
	r.inside = r.interiorFor(2, "core.go")
	r.inside.monsters = nil
	h := world.Pos{X: 1, Y: 1}
	r.inside.hotfixes = []world.Pos{h}
	r.HP = 10
	r.World.Map = r.inside.level.Map
	r.World.Player = h
	r.pickHotfix()
	if r.HP != 10+hotfixHP || len(r.Hotfixes()) != 0 {
		t.Errorf("hotfix: hp=%d sobrou %d", r.HP, len(r.Hotfixes()))
	}
}
