package run

import "testing"

func bossFight(t *testing.T) *Run {
	t.Helper()
	r := New(threeEras(), nil)
	enterOrigin(t, r)
	boss := r.monsterAt(r.Origin)
	if boss == nil || !boss.Boss() || boss.Name != BossName {
		t.Fatal("o boss devia estar em cima da origem")
	}
	r.startBattle(boss)
	r.HP, r.Seniority = 999, len(ranks)-1
	return r
}

func hasAction(r *Run, a Action) bool {
	for _, x := range r.Actions() {
		if x.Action == a {
			return true
		}
	}
	return false
}

func TestBossTemFasesEMerge(t *testing.T) {
	r := bossFight(t)
	b := r.Battle()
	if hasAction(r, ActMerge) {
		t.Fatal("merge só aparece com o boss fraco")
	}
	for i := 0; i < 50 && b.Phase < 2; i++ {
		r.Act(ActDebug)
		if b.Phase == 1 && b.Enemy.HP*100/b.Enemy.MaxHP > halfBelow {
			t.Error("fase 1 começa cedo demais")
		}
	}
	if b.Phase != 2 || !hasAction(r, ActMerge) || b.Done {
		t.Fatalf("devia ter chegado na fase do merge vivo: fase=%d hp=%d", b.Phase, b.Enemy.HP)
	}
	r.Act(ActMerge)
	if !b.Done || !r.Merged || r.Paradox != 0 || r.monsterAt(r.Origin) != nil {
		t.Errorf("merge: done=%v merged=%v paradoxos=%d", b.Done, r.Merged, r.Paradox)
	}
	r.EndBattle()
	if !r.Returning || r.Won || r.World.Player != r.Origin {
		t.Error("depois do merge você já tá na origem e a subida começa")
	}
}

func TestResetNoBossEParadoxo(t *testing.T) {
	r := bossFight(t)
	for i := 0; i < 60 && !r.Battle().Done; i++ {
		r.Act(ActDebug)
	}
	if r.Merged || r.Paradox != 1 {
		t.Errorf("apagar o reflexo é um paradoxo: merged=%v paradoxos=%d", r.Merged, r.Paradox)
	}
	r.EndBattle()
	if !r.Returning || r.World.Player != r.Origin {
		t.Error("depois do reset você já tá na origem e a subida começa")
	}
}

func TestBossEsperaParado(t *testing.T) {
	r := New(threeEras(), nil)
	enterOrigin(t, r)
	boss := r.monsterAt(r.Origin)
	r.inside.monsters = []*Monster{boss} // sem warning atrapalhando a espera
	for range 30 {
		r.enemyTurn()
	}
	if boss.Pos != r.Origin {
		t.Errorf("ele saiu da origem: %v, devia estar em %v", boss.Pos, r.Origin)
	}
}

func TestBossNaoMorreAntesDaEscolha(t *testing.T) {
	r := bossFight(t)
	b := r.Battle()
	b.Enemy.HP = 8 // o --force tira 10: mataria antes de mostrar o merge
	r.Foco = 5
	r.Act(ActForce)
	if b.Done || b.Enemy.HP <= 0 || !hasAction(r, ActMerge) {
		t.Errorf("o golpe que mataria deixa ele com 1 e libera o merge: hp=%d fase=%d", b.Enemy.HP, b.Phase)
	}
}
