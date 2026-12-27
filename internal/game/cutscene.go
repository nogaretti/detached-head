package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/run"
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
	picReflog
	picWorld  // o próprio mapa, com a câmera em quem tá em foco
	picBattle // a tela da batalha parada atrás da legenda
	picMerge  // você e o reflexo virando um só
	picBye    // o ORIG sumindo
	picAlone  // você e a origem depois da luta
	picBlack
)

const origName = "ORIG_HEAD"

type focus int

const (
	focusPlayer focus = iota
	focusBoss
)

type beat struct {
	pic   pic
	who   string // "" é narração
	text  string
	card  string // título grande no meio (capítulo, nome do boss)
	sub   string
	boss  bool // o card entra batendo, com faixa vermelha
	shake bool
	focus focus // em quem a câmera fica nas cenas dentro do mapa
}

type cutscene struct {
	beats  []beat
	i      int
	chars  float64
	frames int
	at     int // frames desde que esse beat começou
	picAt  int // frames desde que a imagem atual começou (não zera se a próxima fala usa a mesma)
	fade   int
	choice *menu
	end    func(choice string)
	ending bool // fechando as faixas pra sair
}

const (
	fadeFrames = 22
	barFrames  = 24
)

func (c *cutscene) beat() beat { return c.beats[c.i] }

func (c *cutscene) typed() bool { return int(c.chars) >= len([]rune(c.beat().text)) }

func (c *cutscene) last() bool { return c.i == len(c.beats)-1 }

// runProgress vai de 0 a 1 ao longo das falas seguidas que usam a imagem p,
// pra uma animação atravessar vários diálogos sem recomeçar a cada um
func (c *cutscene) runProgress(p pic) float64 {
	first, n := c.i, 0
	for first > 0 && c.beats[first-1].pic == p {
		first--
	}
	for j := first; j < len(c.beats) && c.beats[j].pic == p; j++ {
		n++
	}
	return (float64(c.i-first) + min(1, float64(c.at)/120)) / float64(n)
}

func (g *Game) play(c *cutscene) {
	c.fade = fadeFrames
	g.cut, g.scene = c, sceneCut
	if c.beat().boss {
		g.sfx.play(sfxEncounter)
	}
}

// cena curta no meio da partida; quando acaba volta pro jogo
func (g *Game) interlude(id string, beats ...beat) {
	if g.storySeen[id] {
		return
	}
	g.storySeen[id] = true
	g.play(&cutscene{beats: beats, end: func(string) { g.scene = scenePlay }})
}

func (g *Game) next() {
	c := g.cut
	if c.last() {
		c.end("")
		return
	}
	prev := c.beat()
	c.i, c.chars, c.at = c.i+1, 0, 0
	b := c.beat()
	if b.pic != prev.pic || b.focus != prev.focus {
		c.fade = fadeFrames
		c.picAt = 0
	}
	if b.boss {
		g.sfx.play(sfxEncounter)
		g.flash = 8
	} else if b.shake {
		g.sfx.play(sfxHurt)
	}
}

func (g *Game) updateCut() {
	c := g.cut
	c.frames++
	c.at++
	c.picAt++
	if c.fade > 0 {
		c.fade--
	}
	if c.beat().pic == picWorld {
		g.aimCamera(c.beat().focus)
	}
	if !c.typed() && c.at > 10 {
		before := int(c.chars)
		c.chars += 1.1
		text := []rune(c.beat().text)
		if int(c.chars)/3 != before/3 && text[min(before, len(text)-1)] != ' ' {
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
	if !confirmPressed() || c.at < 12 {
		return
	}
	if !c.typed() {
		c.chars = 1e9
		return
	}
	g.next()
}

// câmera das cenas no mapa desliza até quem tá em foco
func (g *Game) aimCamera(f focus) {
	t := g.tile()
	p := g.run.World.Player
	if f == focusBoss {
		for _, m := range g.run.Monsters() {
			if m.Boss() {
				p = m.Pos
			}
		}
	}
	g.camX += (float64(p.X)*t - g.camX) * 0.06
	g.camY += (float64(p.Y)*t - g.camY) * 0.06
}

func (g *Game) drawCut(dst *ebiten.Image) {
	c := g.cut
	b := c.beat()
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	dst.Fill(colBackground)

	// a imagem é desenhada à parte pra poder tremer e andar devagar, tipo câmera na mão
	if g.cutBuf == nil || g.cutBuf.Bounds() != dst.Bounds() {
		g.cutBuf = ebiten.NewImage(int(sw), int(sh))
	}
	g.cutBuf.Clear()
	g.drawPic(g.cutBuf, b, sw, sh)
	op := &ebiten.DrawImageOptions{}
	dx := math.Sin(float64(c.frames)/150) * g.ui * 3
	dy := 0.0
	if (b.shake || b.boss) && c.at < 30 {
		k := float64(30-c.at) / 30 * g.cellW
		dx += (rand.Float64()*2 - 1) * k
		dy += (rand.Float64()*2 - 1) * k
	}
	op.GeoM.Translate(math.Round(dx), math.Round(dy))
	dst.DrawImage(g.cutBuf, op)

	g.drawFilm(dst, sw, sh)
	if b.card != "" {
		g.drawCard2(dst, b, sw, sh)
	}
	if c.fade > 0 {
		g.box(dst, 0, 0, sw, sh, hex(0x000000), float32(c.fade)/fadeFrames)
	}
	if g.flash > 0 {
		g.box(dst, 0, 0, sw, sh, hex(0xffffff), float32(g.flash)/10)
	}

	// faixas de cinema
	k := min(1, float64(c.frames)/barFrames)
	k = 1 - (1-k)*(1-k)
	topH := math.Round(sh * 0.09 * k)
	botH := math.Round(max(sh*0.09, g.cellH*5.2) * k)
	g.box(dst, 0, 0, sw, topH, hex(0x030305), 1)
	g.box(dst, 0, sh-botH, sw, botH, hex(0x030305), 1)
	if k < 1 {
		return
	}
	hint := "enter continua · esc pula"
	g.print(dst, sw-g.adv(hint)-g.cellW*2, (topH-g.cellH)/2, hint, hex(0x4a4f68))

	g.drawSubtitle(dst, b, sw, sh, botH)
	if c.choice != nil && c.last() && c.typed() {
		itemH := g.cellH + g.ui*12
		g.drawMenu(dst, c.choice, sh-botH-float64(len(c.choice.items))*itemH-g.cellH)
	}
}

// grão de filme e as bordas escurecidas
func (g *Game) drawFilm(dst *ebiten.Image, sw, sh float64) {
	for i := range 6 {
		a := float32(0.09) * float32(6-i)
		w := sw * 0.012 * float64(i+1)
		g.box(dst, 0, 0, w, sh, hex(0x000000), a/3)
		g.box(dst, sw-w, 0, w, sh, hex(0x000000), a/3)
	}
	u := g.ui
	for range 70 {
		g.box(dst, math.Floor(rand.Float64()*sw/u)*u, math.Floor(rand.Float64()*sh/u)*u, u, u, hex(0xffffff), 0.05)
	}
}

func (g *Game) speakerColor(who string) color.RGBA {
	switch who {
	case origName:
		return hex(0xc58fdb)
	case run.BossName, "???":
		return colMonster
	}
	return hex(0x8a90a8)
}

// legenda centralizada na faixa de baixo, com a carinha de quem fala
func (g *Game) drawSubtitle(dst *ebiten.Image, b beat, sw, sh, barH float64) {
	if b.text == "" {
		return
	}
	c := g.cut
	maxW := min(sw*0.72, g.cellW*86)
	text := []rune(b.text)
	shown := string(text[:min(len(text), int(c.chars))])
	full := g.wrap(b.text, maxW)
	lines := g.wrap(shown, maxW)
	y := sh - barH + (barH-float64(len(full)+1)*g.cellH)/2
	col := g.speakerColor(b.who)

	var face *ebiten.Image
	switch b.who {
	case origName:
		face = g.art.Orig[(g.tick/20)%2]
	case run.BossName, "???":
		face = g.art.Mirror[art.ViewDown][art.FrameIdle]
	}
	fullW := 0.0
	for _, l := range full {
		fullW = max(fullW, g.adv(strings.TrimSpace(l)))
	}
	x := (sw - fullW) / 2
	if face != nil {
		s := math.Floor(g.cellH * 2.4 / 16)
		g.drawSprite(dst, face, x-16*s-g.cellW*2, y+g.cellH*0.2+g.bob(1)*s/g.zoom, s, nil)
	}
	if b.who != "" {
		g.print(dst, x, y, b.who, col)
	}
	y += g.cellH
	textCol := colHUDAccent
	if b.who == "" {
		textCol = hex(0xb8bdd0)
	}
	for _, l := range lines {
		g.print(dst, x, y, strings.TrimSpace(l), textCol)
		y += g.cellH
	}
	if c.typed() && !(c.choice != nil && c.last()) && (g.tick/25)%2 == 0 {
		g.print(dst, x+fullW+g.cellW, y-g.cellH, "▼", col)
	}
}

// título grande no meio da tela; o do boss entra batendo e com faixa vermelha
func (g *Game) drawCard2(dst *ebiten.Image, b beat, sw, sh float64) {
	at := g.cut.at
	a := float32(min(1, float64(at)/20))
	k := 4.0
	col := colOrigin
	cy := sh * 0.42
	if b.boss {
		col = colMonster
		k = max(4, 9-float64(at/2))
		a = 1
		g.box(dst, 0, cy-g.cellH*2.2, sw, g.cellH*9, hex(0x2a0a10), 0.85)
		g.box(dst, 0, cy-g.cellH*2.2, sw, g.ui*2, colMonster, 1)
		g.box(dst, 0, cy+g.cellH*6.8-g.ui*2, sw, g.ui*2, colMonster, 1)
		tag := "BOSS"
		g.printScaled(dst, (sw-g.advScaled(tag, 2))/2, cy-g.cellH*1.9, tag, colHUD, 2)
	}
	tw := g.advScaled(b.card, k)
	c := col
	c.A = uint8(255 * a)
	g.printScaled(dst, (sw-tw)/2+g.ui*k/2, cy+g.ui*k/2, b.card, hex(0x000000), k)
	g.printScaled(dst, (sw-tw)/2, cy, b.card, c, k)
	if b.sub != "" && at > 12 {
		g.printScaled(dst, (sw-g.advScaled(b.sub, 2))/2, cy+g.cellH*k*0.9+g.cellH*0.4, b.sub, colHUDAccent, 2)
	}
}

// as ilustrações são desenhadas na hora com os sprites do jogo
func (g *Game) drawPic(dst *ebiten.Image, b beat, sw, sh float64) {
	area := sh * 0.86
	p := b.pic
	s := math.Max(2, math.Floor(area*0.36/16))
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
		g.printScaled(dst, sw-g.advScaled(clock, 3)-g.cellW*4, sh*0.09+g.cellH, clock, colMonster, 3)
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
	case picReflog:
		g.drawReflog(dst, sw, area)
	case picWorld:
		g.drawWorld(dst, sw, sh)
		if b.who == origName || b.focus == focusPlayer {
			t := g.tile()
			fx, fy := g.pl.pos()
			px := math.Round(sw/2-g.camX-t/2) + fx*t
			py := math.Round(sh/2-g.camY-t/2) + fy*t
			g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], px+t*0.9, py-t*0.8+math.Sin(float64(g.tick)/14)*g.zoom, g.zoom, nil)
		}
	case picBattle:
		if bt := g.run.Battle(); bt != nil {
			g.drawBattle(dst, bt)
		} else {
			g.drawWorld(dst, sw, sh)
		}
	case picMerge:
		// os dois andam um pro outro e viram um só num clarão
		g.drawGraph(dst)
		k := min(1, float64(g.cut.picAt)/90)
		gap := (1 - k) * 18 * s
		if k < 1 {
			g.drawSprite(dst, g.art.Player[art.ViewSide][art.FrameStepA+(g.tick/10)%2], cx-8*s-gap, cy-8*s, s, nil)
			g.drawSpriteFlip(dst, g.art.Mirror[art.ViewSide][art.FrameStepA+(g.tick/10)%2], cx-8*s+gap, cy-8*s, s, nil, true)
		} else {
			g.drawSprite(dst, g.art.Hero(), cx-8*s, cy-8*s, s, nil)
		}
		if a := float32(1 - math.Abs(float64(g.cut.picAt)-90)/20); a > 0 {
			g.box(dst, 0, 0, sw, sh, hex(0xffffff), a)
		}
	case picBye:
		g.drawGraph(dst)
		g.drawSprite(dst, g.art.Hero(), cx-20*s, cy-8*s, s, nil)
		// o ORIG vai sumindo ao longo das falas dessa imagem e nunca volta
		p := g.cut.runProgress(picBye)
		a := float32(max(0, 1-p))
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], cx+4*s, cy-12*s-p*8*s, s, &[4]float32{a, a, a, a})
		if a > 0 {
			rng := rand.New(rand.NewPCG(uint64(g.tick/3), 9))
			for range int(p * 14) {
				g.box(dst, cx+4*s+rng.Float64()*16*s, cy-14*s-p*8*s-rng.Float64()*10*s, s*0.5, s*0.5, hex(0xc58fdb), a*0.8)
			}
		}
	case picAlone:
		// só você e a origem. se o reflexo foi apagado, ele se desfaz uma vez e pronto
		g.drawSprite(dst, g.art.Player[art.ViewSide][art.FrameIdle], cx-22*s, cy-8*s, s, nil)
		g.drawSprite(dst, g.art.Origin, cx-8*s*0.5, cy-14*s+g.bob(2)*s/g.zoom, s*0.5, nil)
		if !g.run.Merged {
			k := min(1, float64(g.cut.picAt)/150)
			if k < 1 {
				a := float32(1 - k)
				g.drawSpriteFlip(dst, g.art.Mirror[art.ViewSide][art.FrameIdle], cx+6*s, cy-8*s+k*4*s, s, &[4]float32{a, a, a, a}, true)
			}
			rng := rand.New(rand.NewPCG(7, 7))
			for range 40 {
				x, y := cx+6*s+rng.Float64()*16*s, cy-8*s+rng.Float64()*16*s
				fall := k * (area - y) * (0.3 + rng.Float64()*0.7)
				if a := float32(1 - k*0.8); a > 0 {
					g.box(dst, x, y+fall, s*0.5, s*0.5, colMonster, a)
				}
			}
		}
	}
}

// o reflog conta o que aconteceu ontem: as últimas entradas são suas
func (g *Game) drawReflog(dst *ebiten.Image, sw, area float64) {
	w := min(sw-g.cellW*8, g.cellW*80)
	x, y := (sw-w)/2, area*0.14
	g.panel(dst, x, y, w, area*0.74, colPortal)
	x += g.cellW * 2
	y += g.cellH
	short := func(h string) string {
		if len(h) > 7 {
			return h[:7]
		}
		return h
	}
	head, first := short(g.levels[len(g.levels)-1].Era.Hash), short(g.levels[0].Era.Hash)
	lines := []textLine{
		{"$ git reflog", colHUDAccent},
		{"", nil},
		{head + " HEAD@{0}: checkout: moving from main to " + first, colHUD},
		{glitchText("0000000", g.tick) + " HEAD@{1}: reset --hard " + first + "  (ontem, 03:12)", colMonster},
		{glitchText("0000000", g.tick+3) + " HEAD@{2}: push --force  (ontem, 02:58)", colMonster},
		{glitchText("0000000", g.tick+5) + " HEAD@{3}: commit: \"só mais um ajuste no passado\"", colMonster},
		{glitchText("0000000", g.tick+7) + " HEAD@{4}: " + glitchText("commit: conserta tudo de uma vez", g.tick), colHUD},
	}
	shown := 2 + g.cut.picAt/14
	for i, l := range lines {
		if i > shown {
			break
		}
		if l.s != "" {
			g.print(dst, x, y, fit(g, l.s, w-g.cellW*4), l.c)
		}
		y += g.cellH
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
	o := origName
	c := &cutscene{
		beats: []beat{
			{pic: picBlack, card: "PRÓLOGO", sub: "plantão"},
			{pic: picPager, text: "03:12. o pager vibra em cima da mesa.", shake: true},
			{pic: picPager, text: "SEV-1 · produção fora do ar · repositório " + g.repoName + "."},
			{pic: picTerminal, text: "o histórico tá corrompido. commits antigos vazando glitch, arquivos mudando sozinhos."},
			{pic: picTerminal, text: "você é o plantonista. ninguém mais atende."},
			{pic: picTerminal, text: "e você não lembra de nada da noite passada. nada mesmo."},
			{pic: picReflog, text: "no reflog, as últimas entradas são de ontem de madrugada."},
			{pic: picReflog, text: "um force push. um reset pro primeiro commit. e o autor de todas é você."},
			{pic: picOrig, who: o, text: "ei. acordou, finalmente."},
			{pic: picOrig, who: o, text: "eu sou o ORIG_HEAD. o git me cria pra guardar onde o HEAD tava antes de uma operação perigosa."},
			{pic: picOrig, who: o, text: "ontem teve uma das grandes. o HEAD se soltou e foi parar lá no primeiro commit."},
			{pic: picDescent, who: o, text: "a gente vai descer atrás dele. cada commit é um andar, cada arquivo é uma sala."},
			{pic: picDescent, who: o, text: "pra voltar uma era você precisa do hash dela. fica nos arquivos que mudaram, às vezes trancado num cofre."},
			{pic: picDescent, who: o, text: "e cuidado com o que você mata lá embaixo. o passado tem memória."},
			{pic: picOrig, who: o, text: "vamos. antes que o pager toque de novo."},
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

// as cenas do meio da partida, cada uma aparece uma vez
func (g *Game) updateStory() {
	r := g.run
	if g.tut != nil || r.Over() || g.cardLeft > 0 || g.flash > 0 {
		return
	}
	o, w := origName, picWorld
	head := len(r.Levels) - 1
	if b := r.Battle(); b != nil {
		if b.Enemy.Boss() {
			g.bossScenes(b)
		}
		return
	}
	switch {
	case r.Paradox > 0 && !r.Merged && r.Era < head:
		g.interlude("paradoxo",
			beat{pic: w, text: "por um instante o mundo pisca. lá em cima, no futuro, alguma coisa mudou de lugar.", shake: true},
			beat{pic: w, who: o, text: "sentiu isso? aquele bug existia. agora nunca existiu."},
			beat{pic: w, who: o, text: "e tudo que dependia dele vai ter que se ajeitar sozinho. é assim que nasce um glitch."},
			beat{pic: w, who: o, text: "...igualzinho ao que tem no pager."},
		)
	case r.Era == 0 && !r.InReflog():
		g.interlude("gênese",
			beat{pic: picBlack, card: "CAPÍTULO FINAL", sub: "gênese"},
			beat{pic: w, text: "o primeiro commit. silêncio. o chão ainda nem tem rachadura."},
			beat{pic: w, who: o, text: "a origem tá dentro de " + r.OriginFile + ". tem alguém lá. dá pra sentir."},
			beat{pic: w, who: o, text: "eu... vou ficar um pouco pra trás dessa vez."},
		)
	case r.Era == 1 && head >= 3 && !r.InReflog():
		g.interlude("perto",
			beat{pic: w, who: o, text: "o próximo commit é o primeiro. o começo de tudo."},
			beat{pic: w, who: o, text: "o que quer que tenha soltado o HEAD tá lá, esperando."},
			beat{pic: w, who: o, text: "seja o que for, lembra de uma coisa: nem tudo que tá errado precisa ser apagado."},
		)
	case head >= 4 && r.Era == head/2 && !r.InReflog():
		g.interlude("meio",
			beat{pic: w, who: o, text: "posso te contar uma coisa?"},
			beat{pic: w, who: o, text: "ORIG_HEAD é temporário. o git me apaga assim que a operação perigosa termina."},
			beat{pic: w, who: o, text: "eu existo faz muito tempo. muito. ninguém nunca termina essa operação."},
			beat{pic: w, who: o, text: fmt.Sprintf("você já desceu aqui antes. %d vezes, pelas minhas contas.", 40+int(r.Levels[0].Era.When.Unix()%60))},
			beat{pic: w, who: o, text: "...esquece. eu falo demais quando o histórico fica fino assim."},
		)
	case r.Era < head && !r.InReflog():
		g.interlude("pegadas",
			beat{pic: picBlack, card: "CAPÍTULO I", sub: "o histórico"},
			beat{pic: w, text: "o chão desse commit tem marcas. pegadas do seu tamanho, indo na mesma direção."},
			beat{pic: w, who: o, text: "...alguém passou por aqui faz pouco tempo."},
			beat{pic: w, who: o, text: "deve ser coincidência. vamos."},
		)
	}
}

func (g *Game) bossScenes(b *run.Battle) {
	o, boss := origName, run.BossName
	half := []beat{
		{pic: picBattle, who: boss, text: "sente isso? cada golpe em mim é uma lembrança sua voltando.", shake: true},
		{pic: picBattle, who: boss, text: "a pressa. o push --force. o reset pro primeiro commit pra 'consertar tudo'."},
		{pic: picBattle, who: boss, text: "eu matei cada bug que vi no caminho. olha no que deu."},
	}
	switch {
	case b.Phase >= 2:
		// se um golpe pulou a metade, as falas dela vêm antes
		var beats []beat
		if !g.storySeen["boss-metade"] {
			g.storySeen["boss-metade"] = true
			beats = half
		}
		beats = append(beats,
			beat{pic: picBattle, who: o, text: "espera!", shake: true},
			beat{pic: picBattle, who: o, text: "você não precisa dar reset nele. ele é o seu HEAD de ontem, não um bug."},
			beat{pic: picBattle, who: o, text: "faz git merge. junta as duas histórias numa só."},
			beat{pic: picBattle, who: boss, text: "...ou me apaga e acaba logo com isso. você sempre escolhe isso."},
		)
		g.interlude("boss-merge", beats...)
	case b.Phase == 1:
		g.interlude("boss-metade", half...)
	default:
		g.interlude("boss",
			beat{pic: picWorld, focus: focusBoss, text: "no meio da origem, de costas pra você, alguém espera."},
			beat{pic: picWorld, focus: focusBoss, who: "???", text: "demorou."},
			beat{pic: picWorld, focus: focusBoss, who: "???", text: "eu já tava ficando com saudade de mim mesmo."},
			beat{pic: picBlack, card: boss, sub: "você, ontem à noite", boss: true},
			beat{pic: picBlame, who: boss, text: "ontem eu desci aqui pra consertar tudo. igualzinho você hoje."},
			beat{pic: picBlame, who: boss, text: "agora você me dá reset, sobe, esquece. e amanhã às 03:12 o pager toca de novo."},
			beat{pic: picBlame, who: o, text: "não escuta ele! ...ou escuta. eu não sei mais."},
		)
	}
}

func (g *Game) outroScene() *cutscene {
	o := origName
	r := g.run
	beats := []beat{{pic: picAlone, text: "a origem pulsa debaixo dos seus pés."}}
	switch {
	case !r.Merged:
		beats = append(beats,
			beat{pic: picAlone, text: "git blame: todas as linhas apontam pra você."},
			beat{pic: picAlone, who: o, text: "...de novo."},
			beat{pic: picAlone, who: o, text: "é sempre assim. você apaga quem você era, e esquece por quê."},
			beat{pic: picAlone, who: o, text: "eu guardo onde você tava. você esquece. e a gente começa de novo."},
			beat{pic: picPager, text: "03:12. o pager vibra em cima da mesa.", shake: true},
			beat{pic: picPager, text: "você não lembra de nada da noite passada."},
		)
	case r.Paradox > 0:
		beats = append(beats,
			beat{pic: picMerge, text: "as duas histórias se encontram. e tudo volta de uma vez."},
			beat{pic: picMerge, text: "a pressa, o force push, cada bug que você matou no caminho. dessa vez também."},
			beat{pic: picFixed, who: o, text: "você lembra agora. isso já é mais do que em todas as outras vezes."},
			beat{pic: picFixed, who: o, text: fmt.Sprintf("mas os %d paradoxos continuam lá em cima. o histórico vai ficar com cicatriz.", r.Paradox)},
			beat{pic: picPager, text: "03:12. o pager vibra.", shake: true},
			beat{pic: picPager, text: "dessa vez, você sabe exatamente por quê."},
		)
	default:
		beats = append(beats,
			beat{pic: picMerge, text: "as duas histórias se encontram. e não tem conflito nenhum."},
			beat{pic: picFixed, who: o, text: "você não matou ninguém lá embaixo. nem ele."},
			beat{pic: picFixed, who: o, text: "sem paradoxo não tem corrupção. o HEAD pode voltar pro lugar."},
			beat{pic: picBye, who: o, text: "e ORIG_HEAD só existe enquanto tem besteira pra desfazer."},
			beat{pic: picBye, who: o, text: "acho que eu posso ir. obrigado por lembrar."},
			beat{pic: picBye, text: "o pager não toca. pela primeira vez em muito tempo, o histórico fecha limpo."},
		)
	}
	return &cutscene{beats: beats, end: func(string) {
		g.outroDone, g.overFrames, g.scene = true, 0, scenePlay
	}}
}
