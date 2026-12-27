package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

// chega na origem com o boss resolvido, tendo apagado bugs nas eras pedidas
func climbing(t *testing.T, killed ...int) *Run {
	t.Helper()
	r := New(threeEras(), nil)
	for _, e := range killed {
		m := setup(r, e)
		r.kill(m)
	}
	r.Era, r.inside = 0, nil
	r.World.Map = r.Levels[0].Map
	enterOrigin(t, r)
	r.inside.monsters = nil
	r.World.Player = r.Origin
	r.arrive()
	if !r.Returning || r.Won {
		t.Fatal("devia ter começado a subida")
	}
	return r
}

func goHome(r *Run) {
	r.World.Player = r.Levels[r.Era].Start
	r.arrive()
}

func TestSubidaLimpa(t *testing.T) {
	r := climbing(t)
	if r.Travel(-1) {
		t.Error("na subida não dá pra descer")
	}
	for r.Era < len(r.Levels)-1 {
		if !r.Travel(1) {
			t.Fatalf("sem paradoxo a subida é livre, parou na era %d", r.Era)
		}
		if r.InReflog() || r.InFile() || !r.World.Map.Walkable(r.World.Player) {
			t.Fatal("a subida anda pelo mapa, sem reflog")
		}
	}
	goHome(r)
	if !r.Won {
		t.Error("voltar pro ponto de partida no HEAD devia acabar o jogo")
	}
}

func TestBuracoSeguraAEra(t *testing.T) {
	r := climbing(t, 1)
	r.Travel(1)
	if r.Holes() != 0 || !r.Travel(1) {
		t.Fatal("o buraco é uma era acima de onde o bug morreu")
	}
	if r.Era != 2 || r.Holes() != 1 || r.Corruption() != 1 {
		t.Fatalf("era %d com %d buracos e corrupção %d", r.Era, r.Holes(), r.Corruption())
	}
	goHome(r)
	if r.Won {
		t.Fatal("com buraco aberto não acaba")
	}
	m := r.Monsters()[0]
	if o := r.Objective(); o.Target != m.Pos {
		t.Error("o objetivo devia ser o buraco")
	}
	r.startBattle(m)
	m.HP = 1
	r.Act(ActDebug)
	r.EndBattle()
	if r.Holes() != 0 || r.Closed != 1 || r.Corruption() != 0 {
		t.Errorf("buraco fechado: %d abertos, corrupção %d", r.Holes(), r.Corruption())
	}
	goHome(r)
	if !r.Won {
		t.Error("fechou tudo e voltou, devia acabar")
	}
}

func TestStashPopAjuda(t *testing.T) {
	r := climbing(t, 1)
	r.Travel(1)
	r.Travel(1)
	m := r.Monsters()[0]
	r.startBattle(m)
	m.Atk = 0
	if hasEnabled(r, ActPop) {
		t.Error("sem ninguém no stash não tem ajuda")
	}
	r.stashed = []string{"a.go"}
	r.Act(ActPop)
	if m.HP != holeHP-popDamage || len(r.Stashed()) != 0 || hasEnabled(r, ActStash) {
		t.Errorf("stash pop: hp %d, sobraram %d", m.HP, len(r.Stashed()))
	}
}

func hasEnabled(r *Run, a Action) bool {
	for _, x := range r.Actions() {
		if x.Action == a && x.Enabled {
			return true
		}
	}
	return false
}

func TestCairNaSubidaNaoPerdeAPartida(t *testing.T) {
	r := climbing(t, 1)
	r.Travel(1)
	r.Travel(1)
	m := r.Monsters()[0]
	r.startBattle(m)
	m.Atk, r.HP = 99, 1
	r.battle.Intent = Intent{Kind: IntentAttack}
	r.Act(ActDebug)
	r.EndBattle()
	if r.Dead || r.Battle() != nil || r.HP != r.MaxHP() || r.Holes() != 1 || m.HP != m.MaxHP {
		t.Errorf("devia voltar pro começo da era com o buraco inteiro: morto=%v hp=%d", r.Dead, r.HP)
	}
}

func TestMuitosBuracosTemLimite(t *testing.T) {
	r := climbing(t)
	r.monsters = map[int][]*Monster{}
	seen := map[world.Pos]bool{}
	for range 6 {
		r.openHole(scar{era: 1, file: "core.go", name: "core.go"})
	}
	for _, m := range r.monsters[2] {
		if seen[m.Pos] {
			t.Error("dois buracos no mesmo lugar")
		}
		seen[m.Pos] = true
	}
	if len(seen) != maxHoles || r.monsters[2][maxHoles-1].HP != holeHP+3*extraHoleHP {
		t.Errorf("%d buracos", len(seen))
	}
}
