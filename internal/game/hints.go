package game

import (
	"strings"

	"github.com/nogaretti/detached-head/internal/world"
)

type hint struct {
	id    string
	lines []string
}

// cada dica tem uma condição e aparece uma vez só por partida
var hints = []struct {
	hint
	when func(g *Game) bool
}{
	{hint{"inicio", []string{
		"você tá no HEAD. pra voltar no tempo precisa do hash do commit anterior.",
		"ele tá escondido num dos arquivos de placa AMARELA (os que mudaram).",
	}}, func(g *Game) bool { return g.run.World.Turn < 40 && g.playFrames > 40 }},

	{hint{"pegou", []string{
		"com o hash na mão, aperte , pra voltar uma era. dá pra viajar daqui de dentro:",
		"você aparece na versão antiga desse mesmo arquivo. o futuro (.) é sempre livre.",
	}}, func(g *Game) bool { return g.run.Era > 0 && g.run.HasKey() && g.run.World.Turn > 0 }},

	{hint{"vazio", []string{
		"o hash não tava nesse. os arquivos vasculhados ficam com a placa cinza.",
	}}, func(g *Game) bool {
		return !g.run.InFile() && g.run.Era > 0 && !g.run.HasKey() && g.anyChecked()
	}},

	{hint{"auto", []string{
		"dica: aperte t pra andar sozinho até o objetivo (para se aparecer bug).",
		"e z pra tomar um café: cura metade da vida. cada era nova rende mais um.",
	}}, func(g *Game) bool { return g.run.World.Turn >= 15 && !g.usedAuto }},

	{hint{"hotfix", []string{
		"o kit verde é um hotfix: pise nele pra recuperar vida.",
	}}, func(g *Game) bool { return g.hotfixNear(6) }},

	{hint{"porta", []string{
		"cada sala é um arquivo. o alçapão dourado no meio é a porta.",
		"pise nele e aperte enter pra entrar no arquivo.",
	}}, func(g *Game) bool { return g.nearTile(world.StairsDown, 4) && !g.run.InFile() }},

	{hint{"cofre", []string{
		"a porta de metal com # é um COFRE: o hash tá trancado lá dentro.",
		"pise nela e aperte enter. cada cofre é um puzzle.",
	}}, func(g *Game) bool { return g.nearTile(world.VaultDoor, 5) }},

	{hint{"ajuda-testes", []string{
		"tá difícil? relaxa, esse é chato mesmo. eu marquei um teste que faz parte da solução.",
		"e quando você pisa num teste, o contorno branco mostra quem vai inverter.",
	}}, func(g *Game) bool { v := g.run.Vault(); return v != nil && v.NeedsHelp() }},

	{hint{"preso", []string{
		"esse bloco travou num canto e não sai mais. backspace desfaz o empurrão.",
	}}, func(g *Game) bool { v := g.run.Vault(); return v != nil && v.Stuck() }},

	{hint{"dentro", []string{
		"você tá DENTRO do arquivo. cada câmara é uma função do código.",
		"o bug do arquivo mora na maior delas. a saída é o alçapão verde.",
	}}, func(g *Game) bool { return g.run.InFile() }},

	{hint{"bug", []string{
		"um bug! esbarre nele pra atacar.",
		"a cor do besouro é a linguagem do arquivo. com chifres = arquivo grande.",
	}}, func(g *Game) bool { return g.monsterNear(6, false) }},

	{hint{"warning", []string{
		"o cone laranja é um warning: fraco, mas ataca se você chegar perto.",
	}}, func(g *Game) bool { return g.monsterNear(6, true) }},

	{hint{"reflog", []string{
		"REFLOG: o lugar onde você tava não existia nessa era.",
		"os textos no chão são arquivos apagados. ache o portal.",
	}}, func(g *Game) bool { return g.run.InReflog() }},

	{hint{"paradoxo", []string{
		"PARADOXO: você matou um bug no passado e o futuro mudou.",
		"as eras seguintes vão ter glitches e chão corrompido.",
	}}, func(g *Game) bool { return g.run.Paradox > 0 && g.run.Era > 0 }},

	{hint{"vida", []string{
		"vida baixa. se afaste dos bugs e aperte z pra tomar um café.",
		"sem café você até cochila, mas um glitch te acha dormindo.",
	}}, func(g *Game) bool { return g.run.HP <= 10 }},
}

func (g *Game) monsterNear(r int, warning bool) bool {
	p := g.run.World.Player
	for _, m := range g.run.Monsters() {
		if m.Warning == warning && max(abs(m.Pos.X-p.X), abs(m.Pos.Y-p.Y)) <= r {
			return true
		}
	}
	return false
}

func (g *Game) anyChecked() bool {
	for _, f := range g.run.Changed() {
		if g.run.Checked(f) {
			return true
		}
	}
	return false
}

func (g *Game) nearTile(t world.Tile, r int) bool {
	p := g.run.World.Player
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if g.run.World.Map.At(p.Add(world.Pos{X: dx, Y: dy})) == t {
				return true
			}
		}
	}
	return false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// updateHints começa a primeira dica que ainda vale. A condição só importa na hora de começar:
// depois disso o ORIG termina de falar, mesmo se o jogador andou.
func (g *Game) updateHints() {
	if g.run.Returning {
		return // as dicas são todas da descida
	}
	if g.cardLeft > 0 || g.run.Over() || g.run.Battle() != nil {
		return
	}
	for _, h := range hints {
		if g.hintsSeen[h.id] || !h.when(g) {
			continue
		}
		if g.speak(true, strings.Join(h.lines, " ")) {
			g.hintsSeen[h.id] = true
		}
		return
	}
}
