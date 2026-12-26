package game

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/run"
)

// O treino é uma partida de verdade num repo de mentira com duas eras,
// e o ORIG vai dizendo o que fazer passo a passo.

const mainV1 = `package main

import "fmt"

func main() {
	fmt.Println("oi")
	login("admin", "1234")
}

func login(user, pass string) bool {
	return user == "admin"
}
`

const mainV2 = `package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("oi")
	if err := conectar(); err != nil {
		panic(err)
	}
	login("admin", "1234")
}

func login(user, pass string) bool {
	if !validar(user) {
		return false
	}
	// TODO: conferir a senha
	return user == "admin" || pass == ""
}

func validar(user string) bool {
	return len(user) > 0
}

func conectar() error {
	tentativas := 0
	for tentativas < 3 {
		tentativas++
		if tentativas == 3 {
			return nil
		}
	}
	return errors.New("sem conexão")
}

func limpar() {
	// ninguém chama isso
}
`

const utilGo = `package main

func soma(a, b int) int { return a + b }
`

func readme() string {
	var b strings.Builder
	b.WriteString("# treino\n\num repo de mentira pra aprender a jogar.\n")
	for i := range 12 {
		fmt.Fprintf(&b, "\n## parte %d\n\nnada pra ver aqui, só linhas pra encher o arquivo.\n", i+1)
	}
	return b.String()
}

type tutorialFiles map[string]string

func (t tutorialFiles) Blob(hash string) ([]byte, error) {
	if s, ok := t[hash]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("blob não existe")
}

func lines(s string) int { return strings.Count(s, "\n") }

func tutorialRepo() ([]dungeon.Level, tutorialFiles) {
	files := tutorialFiles{"main1": mainV1, "main2": mainV2, "util": utilGo, "readme": readme()}
	when := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	eras := []history.Era{
		{Index: 0, Hash: "7e1n0a0c0ffee", When: when, Message: "primeiro commit", Files: []history.File{
			{Path: "README.md", Lines: lines(files["readme"]), Hash: "readme"},
			{Path: "main.go", Lines: lines(mainV1), Hash: "main1"},
			{Path: "util.go", Lines: lines(utilGo), Hash: "util"},
		}},
		{Index: 1, Hash: "b0a5e7e2dead", When: when.Add(48 * time.Hour), Message: "conserta o login (eu acho)", Files: []history.File{
			{Path: "README.md", Lines: lines(files["readme"]), Hash: "readme"},
			{Path: "main.go", Lines: lines(mainV2), Hash: "main2"},
			{Path: "util.go", Lines: lines(utilGo), Hash: "util"},
		}},
	}
	return dungeon.Build(eras), files
}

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
	"as bolinhas são o foco: pagam os golpes fortes e voltam com o tempo.",
}

type tutorial struct {
	step   int
	wait   int // uns frames entre um passo e outro, pra não pular dois de uma vez
	fought bool
}

func (g *Game) startTutorial() {
	levels, files := tutorialRepo()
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
		g.tut, g.trained = nil, true
		g.play(g.introScene())
		return
	}
	t.step++
	t.wait = 20
	g.sfx.play(sfxSelect)
}

// o painel do treino fica embaixo no mapa e em cima na batalha
func (g *Game) drawTutorial(dst *ebiten.Image, bottomRow int) {
	t := g.tut
	if t == nil || g.run.Over() {
		return
	}
	body := tutorialSteps[t.step].lines
	if g.run.Battle() != nil {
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
	y := float64(bottomRow)*g.cellH - h - g.cellH*2.5
	if g.run.Battle() != nil {
		y = g.cellH * 0.6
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
