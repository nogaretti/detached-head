package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func TestObjetivoMudaComOEstado(t *testing.T) {
	r := New(levels())
	if o := r.Objective(); o.Goal != "volte ao primeiro commit" || o.HasTarget {
		t.Errorf("no HEAD: %+v", o)
	}

	r.World.Player = r.Levels[1].Start
	r.Travel(-1)
	o := r.Objective()
	if !o.HasTarget || o.Target != r.Origin {
		t.Errorf("na genese o alvo devia ser a origem: %+v", o)
	}
	if o.Steps[0] != "derrote o reflexo @ que guarda a origem" {
		t.Errorf("com o reflexo vivo: %q", o.Steps[0])
	}

	r.kill(r.monsterAt(r.Origin))
	if o := r.Objective(); o.Steps[0] != "pise na origem ◊" {
		t.Errorf("sem o reflexo: %q", o.Steps[0])
	}
}

func TestObjetivoNoReflog(t *testing.T) {
	r := New(levels())
	novo := roomOf(r.Levels[1], "lib/novo.go").Rect.Center()
	if r.Levels[0].Map.Walkable(novo) {
		t.Skip()
	}
	r.World.Player = novo
	r.Travel(-1)
	o := r.Objective()
	if !o.HasTarget || o.Symbol != 'Ω' || r.World.Map.At(o.Target) != world.Portal {
		t.Errorf("no reflog o alvo é o portal: %+v", o)
	}
}
