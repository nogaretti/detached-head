package run

import (
	"math/rand/v2"
	"testing"
)

func mergedClimb(killed ...int) *Run {
	r := New(erasWith("a", "b", "c", "d", "e", "f", "g", "h"), nil)
	for _, e := range killed {
		r.scars = append(r.scars, scar{era: e, file: "f1.go", name: "f1.go"})
	}
	r.Merged, r.Era, r.World.Map = true, 0, r.Levels[0].Map
	r.World.Player = r.Levels[0].Start
	r.startClimb()
	return r
}

func TestMergeDeixaConflitosNaSubida(t *testing.T) {
	r := mergedClimb()
	if r.Conflicts != 3 {
		t.Fatalf("8 eras dão 3 conflitos, deu %d", r.Conflicts)
	}
	for r.Era < 7 {
		if r.Holes() > 0 {
			if !r.ConflictHere() || r.Travel(1) {
				t.Fatalf("era %d: o conflito devia segurar a subida", r.Era)
			}
			m := r.Monsters()[0]
			if !r.World.Map.Walkable(m.Pos) || r.CreatesParadox(m) {
				t.Errorf("era %d: conflito em %v", r.Era, m.Pos)
			}
			r.startBattle(m)
			m.HP = 1
			r.Act(ActForce)
			r.EndBattle()
		}
		if !r.Travel(1) {
			t.Fatalf("parou na era %d", r.Era)
		}
	}
	if r.Resolved != 3 || r.Closed != 0 || r.Paradox != 0 {
		t.Errorf("resolvidos=%d buracos=%d paradoxos=%d", r.Resolved, r.Closed, r.Paradox)
	}
}

func TestConflitoNaoDivideEraComBuraco(t *testing.T) {
	r := mergedClimb(1, 2, 3)
	for e := range 8 {
		if ms := r.monsters[e]; len(ms) > 1 {
			t.Errorf("era %d com %d coisas segurando", e, len(ms))
		}
	}
	if r.Conflicts == 0 {
		t.Error("ainda sobravam eras livres pra um conflito")
	}
}

func TestSemMergeNaoTemConflito(t *testing.T) {
	r := New(erasWith("a", "b", "c", "d"), nil)
	r.Era = 0
	r.startClimb()
	if r.Conflicts != 0 {
		t.Error("quem apagou o reflexo não tem com quem discordar")
	}
}

func TestLadoDeleSeguraOGolpeComum(t *testing.T) {
	r := mergedClimb()
	r.Era = 1
	for r.Holes() == 0 {
		r.Era++
	}
	m := r.monsters[r.Era][0]
	r.stashed = []string{"a.go"}
	hit := func(a Action) int {
		r.startBattle(m)
		m.HP, r.HP = m.MaxHP, r.MaxHP()
		r.battle.Intent = Intent{Kind: IntentTheirs}
		r.Act(a)
		return m.MaxHP - m.HP
	}
	if d := hit(ActDebug); d > (r.atk()+2)/2 {
		t.Errorf("no lado dele o depurar pega metade, tirou %d", d)
	}
	if d := hit(ActPop); d != popDamage {
		t.Errorf("quem tava no stash não liga pro lado: tirou %d", d)
	}
}

// quem lê o lado sofre bem menos que quem só bate
func TestLerOLadoCompensa(t *testing.T) {
	lost := func(read bool) int {
		total := 0
		for seed := range uint64(200) {
			r := mergedClimb()
			for r.Era = 1; r.Holes() == 0; r.Era++ {
			}
			r.rng = rand.New(rand.NewPCG(seed, 7))
			m := r.monsters[r.Era][0]
			r.startBattle(m)
			for r.HP = 500; !r.battle.Done; {
				if read && r.battle.blocked() && r.Foco > 0 {
					r.Act(ActRevert)
				} else {
					r.Act(ActDebug)
				}
			}
			total += 500 - r.HP
		}
		return total / 200
	}
	blind, reading := lost(false), lost(true)
	t.Logf("vida perdida: só batendo %d, lendo %d", blind, reading)
	if reading*2 > blind {
		t.Errorf("ler devia valer mais a pena: %d contra %d", reading, blind)
	}
}
