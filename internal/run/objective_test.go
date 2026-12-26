package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func TestObjetivoMudaComOEstado(t *testing.T) {
	r := New(threeEras(), nil)
	if o := r.Objective(); o.Goal != "ache o hash do commit anterior" || !o.HasTarget || o.Symbol != '>' {
		t.Errorf("no HEAD sem o hash: %+v", o)
	}

	r.World.Player = r.Levels[2].Start
	for r.Era > 0 {
		r.unlocked[r.Era-1] = true
		r.Travel(-1)
	}
	door, _ := r.OriginDoor()
	if o := r.Objective(); o.Symbol != '>' || o.Target != door {
		t.Errorf("na gênese o alvo devia ser a porta do %s: %+v", r.OriginFile, o)
	}

	r.World.Player = door
	r.Interact()
	o := r.Objective()
	if !o.HasTarget || o.Target != r.Origin || o.Steps[0] != "derrote o reflexo @ que guarda a origem" {
		t.Errorf("dentro do arquivo da origem: %+v", o)
	}

	r.kill(r.monsterAt(r.Origin))
	if o := r.Objective(); o.Steps[0] != "pise no cristal da origem" {
		t.Errorf("sem o reflexo: %q", o.Steps[0])
	}
}

func TestObjetivoDentroDeArquivo(t *testing.T) {
	r := New(threeEras(), nil)
	r.inside = coreWithBug(r, 2)
	r.inside.key, r.inside.vaultHash = nil, false
	if o := r.Objective(); o.Target != r.fileBug().Pos {
		t.Errorf("devia apontar pro bug do arquivo: %+v", o)
	}
	r.inside.monsters = nil
	if o := r.Objective(); o.Symbol != '<' || o.Target != r.inside.level.Stairs {
		t.Errorf("sem bug devia apontar pra saída: %+v", o)
	}
}

func TestObjetivoNoReflog(t *testing.T) {
	r := New(levels(), nil)
	novo := roomOf(r.Levels[1], "lib/novo.go").Rect.Center()
	if r.Levels[0].Map.Walkable(novo) {
		t.Skip()
	}
	r.World.Player = novo
	r.unlocked[0] = true
	r.Travel(-1)
	o := r.Objective()
	if !o.HasTarget || o.Symbol != 'Ω' || r.World.Map.At(o.Target) != world.Portal {
		t.Errorf("no reflog o alvo é o portal: %+v", o)
	}
}
