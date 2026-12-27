package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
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
	picVisor  // o pager de perto, com o hash de quem liga
	picBelow  // ele acordando lá embaixo
	picBlack
)

const origName = "ORIG_HEAD"

type focus int

const (
	focusPlayer focus = iota
	focusBoss
	focusGhost
)

// o vulto que aparece no meio do caminho
type ghostState int

const (
	ghostNone ghostState = iota
	ghostStand
	ghostLeave
)

const ghostStep = 8 // frames por tile

// reply é uma resposta do jogador no meio da conversa
type reply struct {
	label string
	seen  string // marca em storySeen, pra cena mais pra frente lembrar
	then  []beat
}

type beat struct {
	pic   pic
	who   string // "" é narração
	text  string
	card  string // título grande no meio (capítulo, nome do boss)
	sub   string
	boss  bool // o card entra batendo, com faixa vermelha
	shake bool
	focus focus // em quem a câmera fica nas cenas dentro do mapa

	wait    int     // silêncio antes de o texto começar, em frames
	auto    int     // sem texto: passa sozinho depois desses frames
	mute    bool    // a música para
	ring    bool    // o pager toca
	calm    bool    // o pager fica quieto na mesa
	turn    bool    // o reflexo se vira pra você
	enter   bool    // o ORIG entra na tela da luta
	zoom    float64 // quanto a câmera chega perto no mapa; 0 é o padrão
	scrawl  string  // recado riscado no chão
	ghost   ghostState
	replies []reply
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
	ask    *menu   // as respostas da fala atual
	zoom   float64 // aproximação atual, vai deslizando até a da fala
	lift   float64 // a imagem sobe pra lista de respostas não tapar ninguém
	ghost  []world.Pos
	ghostT int  // frames desde que o vulto começou a andar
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
	g.updateCompanion() // quem acabou de chegar no mapa traz o ORIG junto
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
	if b.pic != prev.pic {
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
	b := c.beat()
	if c.at == 1 {
		if b.ring {
			g.sfx.play(sfxPager)
		}
		if boss := g.sceneBoss(); b.turn && boss != nil {
			g.moverOf(boss).face(g.run.World.Player)
		}
	}
	if b.enter && c.at == 1 {
		g.origIn = 1
	}
	c.zoom = max(1, c.zoom)
	c.zoom += (b.closeUp() - c.zoom) * 0.045
	lift := 0.0
	if c.ask != nil || c.typed() && len(b.replies) > 0 {
		lift = float64(len(b.replies)) * (g.cellH + g.ui*12) * 0.6
	}
	c.lift += (lift - c.lift) * 0.15
	if b.ghost == ghostLeave {
		c.ghostT++
	}
	if !c.typed() && c.at > 10+b.wait {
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
	if c.typed() && len(b.replies) > 0 {
		g.updateReplies()
		return
	}
	if b.text == "" && b.auto > 0 && c.at >= b.auto {
		g.next()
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

const mapCloseUp = 2 // no mapa normal os bonecos ficam pequenos demais pra uma cena

func (b beat) closeUp() float64 {
	switch {
	case b.pic != picWorld:
		return 1
	case b.zoom > 0:
		return b.zoom
	}
	return mapCloseUp
}

// a resposta escolhida entra na cena logo depois da fala atual
func (g *Game) updateReplies() {
	c := g.cut
	b := &c.beats[c.i]
	if c.ask == nil {
		c.ask = &menu{}
		for i, r := range b.replies {
			c.ask.items = append(c.ask.items, menuItem{id: strconv.Itoa(i), label: r.label})
		}
	}
	id := c.ask.update()
	if id == "" {
		return
	}
	n, _ := strconv.Atoi(id)
	r := b.replies[n]
	if r.seen != "" {
		g.storySeen[r.seen] = true
	}
	g.sfx.play(sfxSelect)
	b.replies, c.ask = nil, nil
	c.beats = slices.Insert(c.beats, c.i+1, r.then...)
	g.next()
}

func (g *Game) sceneBoss() *run.Monster {
	if g.run == nil {
		return nil
	}
	return g.boss()
}

// onde o vulto tá, em tiles, e quanto dele ainda dá pra ver
func (c *cutscene) ghostPos() (x, y float64, alpha float32) {
	at := float64(c.ghostT) / ghostStep
	i := min(int(at), len(c.ghost)-1)
	j := min(i+1, len(c.ghost)-1)
	k := at - math.Floor(at)
	a, b := c.ghost[i], c.ghost[j]
	left := float64(len(c.ghost)-1) - at
	return float64(a.X) + float64(b.X-a.X)*k, float64(a.Y) + float64(b.Y-a.Y)*k, float32(max(0, min(1, left/3)))
}

func (g *Game) drawGhost(dst *ebiten.Image, ox, oy float64) {
	if g.scene != sceneCut || g.cut == nil || len(g.cut.ghost) == 0 || g.cut.beat().ghost == ghostNone {
		return
	}
	c := g.cut
	x, y, a := c.ghostPos()
	mv := mover{at: c.ghost[0]}
	mv.face(g.run.World.Player)
	frame := art.FrameIdle
	if c.ghostT > 0 {
		i := min(c.ghostT/ghostStep, len(c.ghost)-2)
		mv.at = c.ghost[i]
		mv.face(c.ghost[i+1])
		frame = art.FrameStepA + (c.ghostT/ghostStep)%2
	}
	t := g.tile()
	// quase só a silhueta: dá pra ver o capuz, não a cara
	g.drawSpriteFlip(dst, g.art.Mirror[mv.view][frame], ox+x*t, oy+y*t, g.zoom, &[4]float32{0.4 * a, 0.4 * a, 0.4 * a, a}, mv.flip)
}

// câmera das cenas no mapa desliza até quem tá em foco
func (g *Game) aimCamera(f focus) {
	t := g.tile()
	p := g.run.World.Player
	speed := 0.06
	if f != focusPlayer {
		speed = 0.035
	}
	if f == focusGhost && len(g.cut.ghost) > 0 {
		p = g.cut.ghost[0]
	}
	if f == focusBoss {
		for _, m := range g.run.Monsters() {
			if m.Boss() {
				p = m.Pos
			}
		}
	}
	g.camX += (float64(p.X)*t - g.camX) * speed
	g.camY += (float64(p.Y)*t - g.camY) * speed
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
	if c.zoom > 1 {
		op.GeoM.Translate(-sw/2, -sh/2)
		op.GeoM.Scale(c.zoom, c.zoom)
		op.GeoM.Translate(sw/2, sh/2)
	}
	op.GeoM.Translate(math.Round(dx), math.Round(dy-c.lift))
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
	m := c.ask
	if c.choice != nil && c.last() && c.typed() {
		m = c.choice
	}
	if m != nil {
		itemH := g.cellH + g.ui*12
		g.drawMenu(dst, m, sh-botH-float64(len(m.items))*itemH-g.cellH)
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
	case youName:
		return colPlayer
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
	case youName:
		face = g.art.Hero()
	case "???":
		face = g.art.Mirror[art.ViewUp][art.FrameIdle]
	case run.BossName:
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
	if c.typed() && len(b.replies) == 0 && !(c.choice != nil && c.last()) && (g.tick/25)%2 == 0 {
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
		buzz := !b.calm && (g.tick/8)%5 < 2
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
	case picVisor:
		big := math.Max(2, math.Floor(area*0.5/16))
		shake := 0.0
		if b.ring && g.cut.at < 70 && (g.tick/8)%5 < 2 {
			shake = float64(g.tick%3-1) * big * 0.4
		}
		g.drawSprite(dst, g.art.Pager, cx-8*big+shake, sh*0.09+g.cellH, big, nil)
		if hash := shortHash(g.run.Levels[0].Era.Hash); hash != "" {
			g.printScaled(dst, (sw-g.advScaled(hash, 3))/2, sh*0.09+g.cellH*1.5+16*big, hash, colMonster, 3)
		}
	case picBelow:
		// só ele, a origem apagada e o visor do pager acendendo
		k := min(1, float64(g.cut.picAt)/160)
		a := float32(k)
		g.drawSprite(dst, g.art.Mirror[art.ViewDown][art.FrameIdle], cx-8*s, cy-8*s, s, &[4]float32{0.55 * a, 0.55 * a, 0.6 * a, a})
		if g.cut.runProgress(picBelow) > 0.5 && (g.tick/30)%2 == 0 {
			g.box(dst, cx+7*s, cy+3*s, s, s, colMonster, 1)
		}
	case picWorld:
		g.drawWorld(dst, sw, sh)
		if b.scrawl != "" {
			// riscado torto no chão, logo abaixo de você
			k := 2.0
			x := (sw - g.advScaled(b.scrawl, k)) / 2
			for i, r := range []rune(b.scrawl) {
				dy := float64((i*7)%5-2) * g.ui
				g.printScaled(dst, x+float64(i)*g.cellW*k, sh/2+g.tile()*1.2+dy, string(r), colMonster, k)
			}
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
		p := min(1, g.cut.runProgress(picBye)*1.35) // na última fala já não tem ninguém ali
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
		{"        autor: ▓▓▓▓▓▓▓▓", colHUD},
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
