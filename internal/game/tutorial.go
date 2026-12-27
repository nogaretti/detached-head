package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/run"
	treino "github.com/nogaretti/detached-head/internal/tutorial"
)

// O treino é uma partida de verdade no repo de mentira do pacote tutorial,
// e o ORIG vai dizendo o que fazer passo a passo.

type tutorialStep struct {
	lines []string
	done  func(g *Game) bool
}

var tutorialSteps = []tutorialStep{
	{[]string{
		"bem-vindo ao treino. esse repo é de mentira, pode errar à vontade.",
		"ande com as setas (ou wasd, ou hjkl).",
	}, func(g *Game) bool { return g.run.World.Turn >= 5 }},
	{[]string{
		"cada sala é um arquivo. a placa AMARELA é o arquivo que mudou: o hash tá nele.",
		"vá até o main.go, pise no alçapão dourado e aperte enter. (t anda sozinho)",
	}, func(g *Game) bool { return g.run.File() == "main.go" }},
	{[]string{
		"aqui dentro cada câmara é uma função do código.",
		"o hash tá trancado num cofre, a porta de metal com #. pise nela e aperte enter.",
	}, func(g *Game) bool { return g.run.Vault() != nil || g.run.HasKey() }},
	{[]string{
		"merge conflict: empurre o bloco até o marcador amarelo. só dá pra empurrar.",
		"se travar, backspace desfaz e r recomeça.",
	}, func(g *Game) bool { v := g.run.Vault(); return v == nil || v.Solved }},
	{[]string{
		"o portão abriu. pegue a moeda do hash.",
	}, func(g *Game) bool { return g.run.HasKey() }},
	{[]string{
		"antes de viajar: o bug do arquivo ainda tá solto por aqui.",
		"saia do cofre pelo alçapão, siga a bússola e esbarre nele.",
	}, func(g *Game) bool { return g.tut.fought || g.run.Battle() != nil }},
	{[]string{
		"com o hash na mão, aperte , (vírgula) pra voltar no tempo.",
		"dá pra viajar daqui de dentro mesmo.",
	}, func(g *Game) bool { return g.run.Era == 0 }},
	{[]string{
		"viu? o mesmo arquivo, só que mais velho: sem as funções que vieram depois.",
		"o futuro (.) é sempre livre. no jogo de verdade são várias eras até o primeiro commit.",
		"aperte enter pra terminar o treino e descer de verdade.",
	}, func(g *Game) bool { return confirmPressed() }},
}

// a lição da luta aparece na primeira batalha, aconteça ela quando acontecer
var battleLesson = []string{
	"escolha a ação com as setas e enter. o balão mostra o que o bug vai fazer.",
	"as bolinhas são o foco, que paga os golpes fortes. o git blame dá mais 1.",
	"pra poupar um bug: deixe ele com metade da vida e use o git stash.",
}

type tutorial struct {
	step   int
	wait   int // uns frames entre um passo e outro, pra não pular dois de uma vez
	fought bool
	acted  bool // já escolheu uma ação na luta: a lição sai da frente
}

func (g *Game) startTutorial() {
	levels, files := treino.Repo()
	r := run.New(levels, files)
	r.Tutorial = true
	g.begin(r)
	g.tut = &tutorial{}
}

func (g *Game) updateTutorial() {
	t := g.tut
	if t == nil || g.run.Over() {
		return
	}
	if g.run.Battle() != nil {
		t.fought = true
	}
	if t.wait > 0 {
		t.wait--
		return
	}
	if !tutorialSteps[t.step].done(g) {
		return
	}
	if t.step == len(tutorialSteps)-1 {
		g.tut, g.mem.Trained = nil, true
		g.remember()
		g.play(g.introScene())
		return
	}
	t.step++
	t.wait = 20
	g.sfx.play(sfxSelect)
}

// o painel do treino fica embaixo no mapa e logo acima do menu na batalha
func (g *Game) drawTutorial(dst *ebiten.Image) {
	t := g.tut
	if t == nil || g.run.Over() {
		return
	}
	b := g.run.Battle()
	if b != nil && (t.acted || b.Done) {
		return
	}
	body := tutorialSteps[t.step].lines
	if b != nil {
		body = battleLesson
	}
	lines := append([]string{fmt.Sprintf("TREINO %d/%d", t.step+1, len(tutorialSteps))}, body...)
	w := 0.0
	for _, l := range lines {
		w = max(w, g.adv(l))
	}
	sw := float64(dst.Bounds().Dx())
	pad := g.cellW
	h := float64(len(lines)) * g.cellH
	face := float64(int(max(h, g.cellH*2) / 16))
	faceW := 16*face + pad
	x := (sw-w-faceW)/2 + faceW
	y := g.speechBase(dst) - h - g.cellH*0.4
	if b != nil {
		y = g.battleMenuTop(float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())) - h - g.cellH
	}
	g.panel(dst, x-pad-faceW, y-g.cellH*0.3, w+pad*2+faceW, h+g.cellH*0.6, hex(0xc58fdb))
	g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], x-faceW, y+(h-16*face)/2, face, nil)
	for i, l := range lines {
		c := colHUDAccent
		if i == 0 {
			c = hex(0xc58fdb)
		}
		g.print(dst, x, y, l, c)
		y += g.cellH
	}
}
