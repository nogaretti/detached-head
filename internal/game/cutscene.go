package game

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
)

// As cenas da história: uma ilustração em cima e uma caixa de fala embaixo,
// com o texto aparecendo letra por letra.

type pic int

const (
	picPager pic = iota
	picTerminal
	picOrig
	picDescent
	picBlame
	picFixed
)

const origName = "ORIG_HEAD"

type beat struct {
	pic  pic
	who  string // "" é narração
	text string
}

type cutscene struct {
	beats  []beat
	i      int
	chars  float64
	frames int
	choice *menu
	end    func(choice string)
}

func (c *cutscene) beat() beat { return c.beats[c.i] }

func (c *cutscene) typed() bool { return int(c.chars) >= len([]rune(c.beat().text)) }

func (c *cutscene) last() bool { return c.i == len(c.beats)-1 }

func (g *Game) play(c *cutscene) {
	g.cut, g.scene = c, sceneCut
}

func (g *Game) updateCut() {
	c := g.cut
	c.frames++
	if !c.typed() {
		before := int(c.chars)
		c.chars += 1.4
		if int(c.chars)/3 != before/3 && c.beat().text[min(before, len(c.beat().text)-1)] != ' ' {
			g.sfx.play(sfxBlip)
		}
	}
	if backPressed() {
		c.i, c.chars = len(c.beats)-1, 1e9
		if c.choice == nil {
			c.end("")
		}
		return
	}
	if c.last() && c.typed() && c.choice != nil {
		if id := c.choice.update(); id != "" {
			g.sfx.play(sfxSelect)
			c.end(id)
		}
		return
	}
	if !confirmPressed() {
		return
	}
	switch {
	case !c.typed():
		c.chars = 1e9
	case !c.last():
		c.i, c.chars = c.i+1, 0
	default:
		c.end("")
	}
}

func (g *Game) drawCut(dst *ebiten.Image) {
	c := g.cut
	dst.Fill(colBackground)
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	b := c.beat()

	boxH := g.cellH * 6.5
	itemH := g.cellH + g.ui*12
	if c.choice != nil && c.last() {
		boxH += float64(len(c.choice.items)) * itemH
	}
	area := sh - boxH - g.cellH*2
	g.drawPic(dst, b.pic, sw, area)

	// caixa de fala
	pad := g.cellW * 2
	bw := min(sw-g.cellW*4, g.cellW*96)
	bx, by := (sw-bw)/2, sh-boxH-g.cellH*1.5
	accent := colHUDAccent
	if b.who == origName {
		accent = hex(0xc58fdb)
	}
	g.panel(dst, bx, by, bw, boxH, accent)
	tx := bx + pad
	if b.who == origName {
		s := math.Floor(g.cellH * 3 / 16)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], bx+pad, by+g.cellH*0.8+g.bob(1)*s/g.zoom, s, nil)
		tx += 16*s + pad
		g.print(dst, tx, by+g.cellH*0.5, b.who, accent)
	}
	text := []rune(b.text)
	shown := string(text[:min(len(text), int(c.chars))])
	y := by + g.cellH*1.6
	if b.who == "" {
		y = by + g.cellH
	}
	for _, l := range g.wrap(shown, bx+bw-pad-tx) {
		g.print(dst, tx, y, strings.TrimSpace(l), colHUDAccent)
		y += g.cellH
	}

	switch {
	case c.choice != nil && c.last() && c.typed():
		g.drawMenu(dst, c.choice, by+boxH-float64(len(c.choice.items))*itemH-g.cellH*0.3)
	case c.typed() && (g.tick/30)%2 == 0:
		g.print(dst, bx+bw-pad-g.adv("▼"), by+boxH-g.cellH*1.3, "▼", accent)
	}
	hint := "enter continua · esc pula"
	g.print(dst, sw-g.adv(hint)-g.cellW, sh-g.cellH*1.1, hint, colHUD)
}

// as ilustrações são desenhadas na hora com os sprites do jogo
func (g *Game) drawPic(dst *ebiten.Image, p pic, sw, area float64) {
	s := math.Max(2, math.Floor(area*0.42/16))
	cx, cy := sw/2, area*0.55
	switch p {
	case picPager:
		// mesa no escuro, o monitor ligado iluminando e o pager tremendo do lado
		big := math.Max(2, math.Floor(area*0.62/16))
		desk := cy + 4*big
		g.box(dst, 0, desk, sw, area-desk, hex(0x161821), 1)
		g.box(dst, 0, desk, sw, big/2, hex(0x30344a), 1)
		mx, my := cx-8*big, desk-13*big
		g.box(dst, mx-big*3, my, big*22, big*12, colPortal, 0.04)
		g.box(dst, mx, my+big*2, big*16, big*9, colPortal, 0.05)
		g.drawSprite(dst, g.art.Monitor, mx, my, big, nil)
		ps := math.Floor(big * 0.45)
		shake := 0.0
		buzz := (g.tick/8)%5 < 2
		if buzz {
			shake = float64((g.tick%3)-1) * ps
			g.print(dst, cx+9*big, desk-11*ps-g.cellH*1.5, "bzz", colMonster)
		}
		g.drawSprite(dst, g.art.Pager, cx+8*big+shake, desk-12*ps, ps, nil)
		g.drawSprite(dst, g.art.Mug(), cx-17*big, desk-15*ps, ps, nil)
		clock := "03:12"
		g.printScaled(dst, sw-g.advScaled(clock, 3)-g.cellW*3, g.cellH, clock, colMonster, 3)
	case picTerminal:
		g.drawTerminal(dst, sw, area)
	case picOrig:
		g.drawSprite(dst, g.art.Hero(), cx-20*s, cy-8*s+g.bob(0)*s/g.zoom, s, nil)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], cx+4*s, cy-12*s+math.Sin(float64(g.tick)/18)*s, s, nil)
	case picDescent:
		g.drawGraph(dst)
		fall := math.Mod(float64(g.tick)*1.2, area+16*s) - 16*s
		g.drawSprite(dst, g.art.Player[art.ViewDown][art.FrameStepA+(g.tick/10)%2], cx-8*s, fall, s, nil)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], cx+6*s, fall-6*s, math.Floor(s*0.6), nil)
	case picBlame:
		g.drawSprite(dst, g.art.Player[art.ViewSide][art.FrameIdle], cx-22*s, cy-8*s, s, nil)
		g.drawSpriteFlip(dst, g.art.Mirror[art.ViewSide][art.FrameIdle], cx+6*s+float64(rand.IntN(3)-1)*s*0.3, cy-8*s, s, nil, true)
		g.drawSprite(dst, g.art.Origin, cx-8*s*0.5, cy-14*s+g.bob(2)*s/g.zoom, s*0.5, nil)
		rng := rand.New(rand.NewPCG(uint64(g.tick/4), 1))
		for range 12 {
			g.box(dst, cx-24*s+rng.Float64()*48*s, cy-14*s+rng.Float64()*24*s, s, s, art.Palette['m'], 0.7)
		}
	case picFixed:
		g.drawGraph(dst)
		g.drawSprite(dst, g.art.Hero(), cx-20*s, cy-8*s, s, nil)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], cx+4*s, cy-12*s+math.Sin(float64(g.tick)/18)*s, s, nil)
	}
}

// o terminal com o git status quebrado e o log de verdade do repo, cheio de glitch
func (g *Game) drawTerminal(dst *ebiten.Image, sw, area float64) {
	w := min(sw-g.cellW*8, g.cellW*80)
	x, y := (sw-w)/2, area*0.12
	h := area * 0.8
	g.panel(dst, x, y, w, h, colPortal)
	x += g.cellW * 2
	y += g.cellH
	lines := []textLine{
		{"$ git status", colHUDAccent},
		{"HEAD destacado em " + glitchText("a3f09c1", g.tick), colMonster},
		{"", nil},
		{"$ git log --oneline", colHUDAccent},
	}
	for i := len(g.levels) - 1; i >= 0 && len(lines) < 10; i-- {
		e := g.levels[i].Era
		short := e.Hash
		if len(short) > 7 {
			short = short[:7]
		}
		msg := e.Message
		if i < len(g.levels)-2 {
			msg = glitchText(msg, g.tick+i*7)
		}
		lines = append(lines, textLine{fmt.Sprintf("%s %s", short, msg), colHUD})
	}
	for _, l := range lines {
		if l.s != "" {
			g.print(dst, x, y, fit(g, l.s, w-g.cellW*4), l.c)
		}
		y += g.cellH
	}
	if (g.tick/30)%2 == 0 {
		g.box(dst, x, y+g.ui*2, g.cellW, g.cellH-g.ui*4, colHUDAccent, 1)
	}
}

// troca umas letras por lixo, mudando com o tempo
func glitchText(s string, tick int) string {
	junk := []rune("▓▒░#%&?$@")
	r := []rune(s)
	rng := rand.New(rand.NewPCG(uint64(tick/9), uint64(len(s))))
	for i := range r {
		if r[i] != ' ' && rng.IntN(3) == 0 {
			r[i] = junk[rng.IntN(len(junk))]
		}
	}
	return string(r)
}

func (g *Game) introScene() *cutscene {
	n, o := "", origName
	c := &cutscene{
		beats: []beat{
			{picPager, n, "03:12. o pager vibra em cima da mesa."},
			{picPager, n, "SEV-1 · produção fora do ar · repositório " + g.repoName + "."},
			{picTerminal, n, "o histórico tá corrompido. commits antigos vazando glitch, arquivos mudando sozinhos."},
			{picTerminal, n, "você é o plantonista. ninguém mais atende."},
			{picTerminal, n, "e o estranho é que você não lembra de nada da noite passada."},
			{picOrig, o, "ei. acordou, finalmente."},
			{picOrig, o, "eu sou o ORIG_HEAD. eu guardo onde o HEAD tava antes da última besteira."},
			{picOrig, o, "e alguém fez uma besteira das grandes. a corrupção vem lá do primeiro commit."},
			{picDescent, o, "a gente vai descer pelo histórico. cada commit é um andar, cada arquivo é uma sala."},
			{picDescent, o, "pra voltar uma era você precisa do hash dela. ele fica nos arquivos que mudaram, às vezes trancado num cofre."},
			{picDescent, o, "e não sai matando tudo no passado. cada bug que morre lá embaixo muda o que vem depois."},
			{picOrig, o, "ache a origem. eu fico na sua cola."},
		},
		end: func(choice string) {
			if choice == "treino" {
				g.startTutorial()
			} else {
				g.newRun()
			}
		},
	}
	if !g.trained {
		c.choice = &menu{items: []menuItem{
			{"treino", "treinar primeiro", "um repo de mentira"},
			{"descer", "descer agora", ""},
		}}
	}
	return c
}

func (g *Game) outroScene() *cutscene {
	n, o := "", origName
	r := g.run
	beats := []beat{
		{picBlame, n, "a origem pulsa. e no reflexo dela tem um rosto conhecido."},
		{picBlame, n, "git blame: todas as linhas apontam pra você."},
		{picBlame, o, "lembrou agora?"},
	}
	if r.Paradox <= 1 {
		beats = append(beats,
			beat{picBlame, o, "ontem à noite você desceu aqui pra consertar um bug, e saiu matando tudo pelo caminho."},
			beat{picBlame, o, "cada bug morto no passado virou paradoxo. foi isso que corrompeu o histórico."},
			beat{picFixed, o, "dessa vez foi diferente. você poupou o passado."},
			beat{picFixed, o, "sem paradoxo não tem corrupção. sem corrupção não tem pager às 03:12."},
			beat{picFixed, n, "o HEAD volta pro lugar. pela primeira vez em muito tempo, o histórico fecha limpo."},
		)
	} else {
		beats = append(beats,
			beat{picBlame, o, "ontem à noite você desceu aqui pra consertar um bug. igualzinho hoje."},
			beat{picBlame, o, fmt.Sprintf("cada bug que você matou no passado virou um paradoxo. foram %d dessa vez.", r.Paradox)},
			beat{picBlame, o, "a corrupção que te acordou... sempre foi você."},
			beat{picBlame, o, "e eu? eu sou só o lugar onde você tava antes de começar."},
			beat{picPager, n, "03:12. o pager vibra em cima da mesa."},
			beat{picPager, n, "você não lembra de nada da noite passada."},
		)
	}
	return &cutscene{beats: beats, end: func(string) {
		g.outroDone, g.overFrames, g.scene = true, 0, scenePlay
	}}
}
