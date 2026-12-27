package run

import "testing"

// abre uma batalha contra um bug do core.go
func fight(t *testing.T, era int) (*Run, *Monster) {
	t.Helper()
	r := New(threeEras(), nil)
	m := setup(r, era)
	r.startBattle(m)
	return r, m
}

func TestDepurar(t *testing.T) {
	r, m := fight(t, 2)
	m.Atk = 0
	hp := m.HP
	r.Act(ActDebug)
	if m.HP >= hp {
		t.Error("depurar devia tirar vida")
	}
}

func TestBlameDaCritico(t *testing.T) {
	r, m := fight(t, 2)
	m.HP, m.MaxHP, m.Atk = 100, 100, 0
	r.Act(ActBlame)
	if r.Foco != startFoco+blameFoco {
		t.Errorf("blame dá %d de foco, ficou %d", blameFoco, r.Foco)
	}
	hp := m.HP
	r.Act(ActDebug)
	if hp-m.HP < (r.atk()-1)*2 {
		t.Errorf("depois do blame o golpe devia ser crítico, tirou %d", hp-m.HP)
	}
}

func TestRevertDesfazOGolpe(t *testing.T) {
	for _, c := range []struct {
		kind IntentKind
		foco int
	}{{IntentAttack, startFoco - 1}, {IntentHeavy, startFoco - 1 + revertFoco}, {IntentReplicate, startFoco - 1 + revertFoco}} {
		r, m := fight(t, 2)
		m.HP, m.MaxHP, m.Atk = 50, 100, 5
		r.battle.Intent = Intent{Kind: c.kind}
		r.Act(ActRevert)
		if r.HP != r.MaxHP() || m.HP != 50 || r.Foco != c.foco {
			t.Errorf("intenção %d: hp=%d bug=%d foco=%d, esperava foco %d", c.kind, r.HP, m.HP, r.Foco, c.foco)
		}
	}
}

func TestStashSoComBugFraco(t *testing.T) {
	r, m := fight(t, 0)
	r.Foco = 5
	r.Act(ActStash)
	if r.Battle().Done {
		t.Fatal("bug inteiro não cabe no stash")
	}
	m.HP = m.MaxHP / 2
	r.Act(ActStash)
	if !r.Battle().Done || r.Stashes != 1 {
		t.Error("na metade da vida devia caber")
	}
}

func TestDepurarNoPassadoDeixaEscolher(t *testing.T) {
	r, m := fight(t, 0)
	m.HP, m.MaxHP, m.Atk = 3, 3, 0
	r.Act(ActDebug)
	if r.Battle().Done || m.HP != 1 {
		t.Errorf("o primeiro golpe devia deixar por um fio: hp=%d", m.HP)
	}
	r, m = fight(t, 0)
	m.HP, m.MaxHP = 3, 3
	r.Act(ActForce)
	if r.Paradox != 1 {
		t.Error("o --force não pergunta")
	}
}

func TestFocoNaoVoltaNoMapa(t *testing.T) {
	r := New(threeEras(), nil)
	r.Foco = 0
	for range 50 {
		r.Wait()
	}
	if r.Foco != 0 {
		t.Error("esperar no mapa não pode dar foco")
	}
}

func TestForceMachucaOsDois(t *testing.T) {
	r, m := fight(t, 2)
	m.HP, m.MaxHP, m.Atk = 100, 100, 0
	r.battle.Intent = Intent{Kind: IntentReplicate}
	r.Act(ActForce)
	if m.HP > 100-forceDamage+25 || r.HP != r.MaxHP()-forceRecoil {
		t.Errorf("force: bug=%d jogador=%d", m.HP, r.HP)
	}
}

func TestSemFocoNaoUsa(t *testing.T) {
	r, _ := fight(t, 2)
	r.Foco = 0
	r.Act(ActStash)
	if r.Battle().Done {
		t.Error("stash custa 3, não podia ter usado sem foco")
	}
}

func TestStashPoupaSemParadoxo(t *testing.T) {
	r, m := fight(t, 0)
	r.Foco, m.HP = 3, 1
	r.Act(ActStash)
	b := r.Battle()
	if !b.Done || r.Paradox != 0 || r.Kills != 0 {
		t.Errorf("stash não mata nem cria paradoxo: done=%v paradoxo=%d kills=%d", b.Done, r.Paradox, r.Kills)
	}
	if r.monsterAt(m.Pos) != nil {
		t.Error("o bug devia sumir do mapa")
	}
	r.EndBattle()
	if r.Battle() != nil {
		t.Error("a batalha devia fechar")
	}
}

func TestVencerNoPassadoCriaParadoxo(t *testing.T) {
	r, m := fight(t, 0)
	if !r.CreatesParadox(m) {
		t.Error("o aviso de paradoxo devia aparecer no passado")
	}
	m.HP, m.Atk = 1, 0
	r.Act(ActDebug)
	if !r.Battle().Done || r.Paradox != 1 || r.Foco != startFoco {
		t.Errorf("vitoria no passado: done=%v paradoxo=%d foco=%d", r.Battle().Done, r.Paradox, r.Foco)
	}
}

func TestReflexoImita(t *testing.T) {
	r := New(threeEras(), nil)
	m := mirror(r.World.Player.Add(r.World.Player))
	r.startBattle(m)
	if r.Battle().Intent.Kind != IntentMimic {
		t.Fatal("o reflexo sempre imita")
	}
	r.Act(ActForce)
	if r.HP != r.MaxHP()-forceRecoil-forceDamage {
		t.Errorf("o reflexo devia devolver o --force: hp=%d", r.HP)
	}
	for _, a := range r.Actions() {
		if a.Action == ActStash && a.Enabled {
			t.Error("não dá pra dar stash no reflexo")
		}
	}
}

func TestPromocao(t *testing.T) {
	r, m := fight(t, 2)
	m.HP, m.MaxHP, m.Atk = 1, ranks[1].XP*2, 0
	hpBefore := r.MaxHP()
	r.Act(ActDebug)
	if r.Rank() != "júnior" || r.MaxHP() <= hpBefore {
		t.Errorf("vencer um bug com %d de vida devia promover: %s, maxhp %d", m.MaxHP, r.Rank(), r.MaxHP())
	}
}

func TestStashNaoDaXP(t *testing.T) {
	r, m := fight(t, 2)
	r.Foco, m.HP = 3, 1
	r.Act(ActStash)
	if r.Stashes != 1 || r.XP != 0 {
		t.Error("stash não da experiência")
	}
}
