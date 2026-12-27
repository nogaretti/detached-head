package run

import (
	"fmt"
	"testing"
	"time"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

// os suspeitos de uma era sem regra própria
func suspectsOf(levels []dungeon.Level) map[int][]string {
	out := map[int][]string{}
	for k, c := range allChanges(levels) {
		out[k] = suspects(TraitNone, c)
	}
	return out
}

// uma era por mensagem; em cada uma mudam 10 arquivos
func erasWith(msgs ...string) []dungeon.Level {
	var eras []history.Era
	for i, m := range msgs {
		e := history.Era{Hash: fmt.Sprintf("hash%04d", i), Message: m, When: time.Date(2026, 1, i+1, 14, 0, 0, 0, time.UTC)}
		for f := range 10 {
			e.Files = append(e.Files, history.File{Path: fmt.Sprintf("f%d.go", f), Lines: 60 + 20*f + i, Hash: fmt.Sprint(i, f)})
		}
		eras = append(eras, e)
	}
	return dungeon.Build(eras)
}

func inEra(msg string) *Run {
	r := New(erasWith("inicio", msg, "head"), nil)
	r.Era, r.World.Map, r.World.Player = 1, r.Levels[1].Map, r.Levels[1].Start
	return r
}

func TestRegraSaiDoCommit(t *testing.T) {
	for msg, want := range map[string]Trait{
		"corrige o login": TraitFix, "Merge branch 'x'": TraitMerge, "atualiza o README": TraitDocs,
		"mais testes": TraitTests, "nova tela": TraitNone,
	} {
		if got := inEra(msg).Trait(); got != want {
			t.Errorf("%q: %q, devia ser %q", msg, got.Name(), want.Name())
		}
	}
	ls := erasWith("inicio", "nova tela", "head")
	ls[1].Era.When = time.Date(2026, 1, 1, 3, 12, 0, 0, time.UTC)
	if got := New(ls, nil).traits[1]; got != TraitNight {
		t.Errorf("commit das 03:12 devia ser de madrugada, deu %q", got.Name())
	}
}

func TestHeadEGeneseSemRegraEVizinhasDiferentes(t *testing.T) {
	r := New(erasWith("fix a", "fix b", "fix c", "fix d", "fix e", "fix f", "fix g", "fix h"), nil)
	if r.traits[0] != TraitNone || r.traits[7] != TraitNone {
		t.Error("o HEAD e a gênese não têm regra própria")
	}
	for k := 1; k < 6; k++ {
		if r.traits[k] == TraitNone || r.traits[k] == r.traits[k+1] {
			t.Errorf("eras %d e %d: %q e %q", k, k+1, r.traits[k].Name(), r.traits[k+1].Name())
		}
	}
}

func TestMergeTemDoisCaminhos(t *testing.T) {
	for _, side := range []string{"cofre", "luta"} {
		r := inEra("merge da branch")
		if len(r.Changed()) != 2 {
			t.Fatalf("dois caminhos, veio %v", r.Changed())
		}
		file := r.keyFile[1]
		if side == "luta" {
			file = r.altKey[1]
		}
		if r.SideOf(file) != side {
			t.Errorf("%s devia ser o caminho %q, é %q", file, side, r.SideOf(file))
		}
		room, _ := r.fileIn(1, file)
		r.World.Player = room.Rect.Center()
		r.Interact()
		if vault := r.inside.vault != nil; vault != (side == "cofre") || (r.fileBug() == nil) != (side == "cofre") {
			t.Errorf("%s: cofre=%v bug=%v", side, vault, r.fileBug() != nil)
		}
		if side == "cofre" {
			r.enterVault()
		}
		key, ok := r.KeyPos()
		if !ok {
			t.Fatalf("%s: sem hash", side)
		}
		r.World.Player = key
		r.pickKey()
		if !r.HasKey() {
			t.Errorf("%s: pegar o hash devia liberar a viagem", side)
		}
	}
}

func TestRegraDaCorrecao(t *testing.T) {
	plain, fix := inEra("nova tela"), inEra("corrige a tela")
	for _, r := range []*Run{plain, fix} {
		r.inside = r.interiorFor(1, r.keyFile[1])
	}
	if a, b := plain.fileBug(), fix.fileBug(); b.HP >= a.HP || b.HP != b.MaxHP {
		t.Errorf("na correção o bug é mais fraco: %d contra %d", b.HP, a.HP)
	}
	found := false
	for _, m := range fix.inside.monsters {
		if m.ID == "warn:"+fix.inside.file+"#regressao" {
			found = adjacent(m.Pos, fix.fileBug().Pos) && fix.inside.level.Map.Walkable(m.Pos) && !fix.CreatesParadox(m)
		}
	}
	if !found {
		t.Error("faltou a regressão do lado do bug")
	}
}

func TestMadrugadaEncurtaOAlcance(t *testing.T) {
	r := inEra("nova tela")
	r.traits[1] = TraitNight
	r.monsters[1] = []*Monster{{ID: "x", HP: 5, MaxHP: 5, Pos: r.World.Player.Add(world.Pos{X: 6})}}
	if r.Danger() {
		t.Error("no escuro um bug a 6 passos não te vê")
	}
	r.traits[1] = TraitNone
	if !r.Danger() {
		t.Error("de dia ele vê")
	}
}

func TestTesteDaMaisFoco(t *testing.T) {
	r := inEra("mais testes")
	r.startBattle(&Monster{ID: "a.go", HP: 5, MaxHP: 5})
	if r.Foco != testsFoco {
		t.Errorf("foco %d, devia ser %d", r.Foco, testsFoco)
	}
}
