package run

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/world"
)

func enterCore(t *testing.T) *Run {
	t.Helper()
	r := New(threeEras(), nil)
	r.World.Player = roomOf(r.Levels[2], "core.go").Rect.Center()
	r.Interact()
	if r.File() != "core.go" {
		t.Fatal("devia estar no core.go")
	}
	return r
}

func TestSairSemOHashNaoApagaAPista(t *testing.T) {
	r := enterCore(t)
	r.leaveFile()
	if r.Checked("core.go") {
		t.Error("o hash ficou lá, não pode contar como vasculhado")
	}
	r.World.Player = r.Levels[2].Start
	if o := r.Objective(); !o.HasTarget || o.Target != roomOf(r.Levels[2], "core.go").Rect.Center() {
		t.Errorf("a bússola devia voltar pro core.go: %+v", o)
	}
}

func TestVoltarProArquivoNaoCaiEmCimaDoBug(t *testing.T) {
	r := enterCore(t)
	m := r.inside.monsters[0]
	m.Pos = r.inside.level.Start
	r.leaveFile()
	r.Interact()
	if r.File() == "" || r.World.Player == m.Pos {
		t.Fatal("o jogador apareceu em cima do bug")
	}
}

func TestOrigemNaoVenceComOBossVivo(t *testing.T) {
	r := New(threeEras(), nil)
	enterOrigin(t, r)
	r.World.Player = r.Origin
	r.arrive()
	if r.Won {
		t.Error("não dá pra vencer com o boss de pé")
	}
}

func TestChegarEmCimaDoHashPega(t *testing.T) {
	r := enterCore(t)
	r.inside.vaultHash = false
	p := world.Pos{X: r.World.Player.X, Y: r.World.Player.Y}
	r.inside.key = &p
	r.leaveFile()
	r.Interact()
	if !r.HasKey() {
		t.Error("entrou em cima da moeda e não pegou")
	}
}

func TestAcaoTravadaDizPorQue(t *testing.T) {
	r, _ := fight(t, 2)
	r.Foco = 0
	for _, a := range r.Actions() {
		if !a.Enabled && a.Why == "" {
			t.Errorf("%s travado sem motivo", a.Name)
		}
	}
}
