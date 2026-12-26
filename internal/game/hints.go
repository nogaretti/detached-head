package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/world"
)

const hintFrames = 60 * 7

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
		"voce ta no HEAD. pra voltar no tempo precisa do hash do commit anterior.",
		"ele ta escondido num dos arquivos de placa AMARELA (os que mudaram).",
	}}, func(g *Game) bool { return g.run.World.Turn == 0 && g.playFrames > 40 }},

	{hint{"pegou", []string{
		"com o hash na mao, aperte , pra voltar uma era. da pra viajar daqui de dentro:",
		"voce aparece na versao antiga desse mesmo arquivo. o futuro (.) e sempre livre.",
	}}, func(g *Game) bool { return g.run.Era > 0 && g.run.HasKey() && g.run.World.Turn > 0 }},

	{hint{"vazio", []string{
		"o hash nao tava nesse. os arquivos vasculhados ficam com a placa cinza.",
	}}, func(g *Game) bool {
		return !g.run.InFile() && g.run.Era > 0 && !g.run.HasKey() && g.anyChecked()
	}},

	{hint{"auto", []string{
		"dica: aperte t pra andar sozinho ate o objetivo (para se aparecer bug).",
		"e z pra descansar ate curar.",
	}}, func(g *Game) bool { return g.run.World.Turn >= 15 }},

	{hint{"hotfix", []string{
		"+ e um hotfix: pise nele pra recuperar vida.",
	}}, func(g *Game) bool { return len(g.run.Hotfixes()) > 0 }},

	{hint{"porta", []string{
		"cada sala e um arquivo. o > no meio e a porta.",
		"pise nele e aperte enter pra entrar no arquivo.",
	}}, func(g *Game) bool { return g.nearTile(world.StairsDown, 4) && !g.run.InFile() }},

	{hint{"dentro", []string{
		"voce ta DENTRO do arquivo. cada camara e uma funcao do codigo.",
		"o bug do arquivo mora na maior delas. a saida e o <.",
	}}, func(g *Game) bool { return g.run.InFile() }},

	{hint{"bug", []string{
		"um bug! esbarre nele pra atacar.",
		"a letra e a extensao do arquivo: g = .go, maiuscula = arquivo grande.",
	}}, func(g *Game) bool { return g.monsterNear(6, false) }},

	{hint{"warning", []string{
		"~ e um warning: fraco, mas ataca se voce chegar perto.",
	}}, func(g *Game) bool { return g.monsterNear(6, true) }},

	{hint{"reflog", []string{
		"REFLOG: o lugar onde voce tava nao existia nessa era.",
		"os textos no chao sao arquivos apagados. ache o portal Ω.",
	}}, func(g *Game) bool { return g.run.InReflog() }},

	{hint{"paradoxo", []string{
		"PARADOXO: voce matou um bug no passado e o futuro mudou.",
		"as eras seguintes vao ter glitches Ж e chao corrompido.",
	}}, func(g *Game) bool { return g.run.Paradox > 0 && g.run.Era > 0 }},

	{hint{"genese", []string{
		"GENESE: o primeiro commit do repositorio.",
		"a origem ◊ ta dentro do maior arquivo. siga a bussola ate o >.",
	}}, func(g *Game) bool { return g.run.Era == 0 && !g.run.InReflog() }},

	{hint{"vida", []string{
		"vida baixa. se afaste dos bugs e aperte z pra descansar,",
		"ou procure um hotfix + dentro dos arquivos.",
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

func (g *Game) updateHints() {
	if g.hintLeft > 0 {
		g.hintLeft--
	}
	// se a situação da dica passou (ex: entrou no arquivo), ela some rápido
	if g.hintLeft > 40 && g.hintWhen != nil && !g.hintWhen(g) {
		g.hintLeft = 40
	}
	if g.hintLeft > 60 { // não atropela a dica que tá na tela
		return
	}
	for _, h := range hints {
		if g.hintsSeen[h.id] || !h.when(g) {
			continue
		}
		g.hintsSeen[h.id] = true
		g.hint, g.hintLeft, g.hintWhen = h.hint, hintFrames, h.when
		return
	}
}

func (g *Game) drawHint(dst *ebiten.Image, bottomRow int) {
	if g.hintLeft == 0 {
		return
	}
	w := 0.0
	for _, l := range g.hint.lines {
		w = max(w, text.Advance(l, g.face))
	}
	sw := float64(dst.Bounds().Dx())
	pad := g.cellW
	h := float64(len(g.hint.lines)) * g.cellH
	x := (sw - w) / 2
	y := float64(bottomRow)*g.cellH - h - g.cellH*2.5 // acima do aviso da escada

	// some devagar no final
	alpha := float32(min(1, float64(g.hintLeft)/40))
	g.box(dst, x-pad, y-g.cellH*0.3, w+pad*2, h+g.cellH*0.6, colPortal, 0.9*alpha)
	g.box(dst, x-pad+2, y-g.cellH*0.3+2, w+pad*2-4, h+g.cellH*0.6-4, colBackground, 0.96*alpha)
	for _, l := range g.hint.lines {
		g.print(dst, x, y, l, colHUDAccent)
		y += g.cellH
	}
}
