package game

import (
	"fmt"
	"image/color"
	"math"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/grid"
	"github.com/nogaretti/detached-head/internal/run"
)

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6}

// quantas colunas o menu de ações tem; o desenho e as setas usam a mesma conta
func (g *Game) battleCols(sw float64) int {
	if sw/g.cellW >= 90 {
		return 3
	}
	return 2
}

func (g *Game) battleRows(sw float64) int {
	cols := g.battleCols(sw)
	return (len(g.run.Actions()) + cols - 1) / cols
}

// battleMenuTop é onde começa o painel de baixo da luta
func (g *Game) battleMenuTop(sw, sh float64) float64 {
	menuH := g.cellH*4.4 + float64(g.battleRows(sw))*(g.cellH+g.ui*6) + g.ui*10
	return sh - menuH - g.cellW
}

// tempo de ver o boss sumir e ler o resultado
const bossEndFrames = 130

func (g *Game) updateBattle(b *run.Battle) {
	if b != g.battleOf {
		g.battleOf, g.battleCur, g.pops = b, 0, nil
	}
	if b.Done {
		g.overBattle++
		// a luta final emenda sozinha na cena da origem
		if confirmPressed() || b.Enemy.Boss() && g.overBattle > bossEndFrames {
			g.run.EndBattle()
		}
		return
	}
	g.overBattle = 0

	actions := g.run.Actions()
	dx, dy := menuDir()
	g.battleCur = grid.Move(g.battleCur, len(actions), g.battleCols(g.lastW), dx, dy)
	if confirmPressed() {
		g.act(actions[g.battleCur])
		return
	}
	for i, k := range numberKeys {
		if i < len(actions) && inpututil.IsKeyJustPressed(k) {
			g.battleCur = i
			g.act(actions[i])
			return
		}
	}
}

// pop é o número de dano que sobe de quem apanhou
type pop struct {
	text  string
	c     color.RGBA
	enemy bool
	left  int
}

const popFrames = 55

func (g *Game) updatePops() {
	alive := g.pops[:0]
	for _, p := range g.pops {
		if p.left--; p.left > 0 {
			alive = append(alive, p)
		}
	}
	g.pops = alive
}

func (g *Game) popChange(diff int, enemy bool) {
	switch {
	case diff < 0:
		g.pops = append(g.pops, pop{fmt.Sprint(diff), colMonster, enemy, popFrames})
	case diff > 0:
		g.pops = append(g.pops, pop{fmt.Sprintf("+%d", diff), colHP, enemy, popFrames})
	}
}

func (g *Game) act(a run.ActionInfo) {
	if !a.Enabled {
		return
	}
	b := g.run.Battle()
	enemyHP, hp := b.Enemy.HP, g.run.HP
	g.run.Act(a.Action)
	if g.tut != nil {
		g.tut.acted = true
	}
	g.pops = nil
	g.popChange(max(0, b.Enemy.HP)-enemyHP, true)
	g.popChange(g.run.HP-hp, false)
	if b.Enemy.HP < enemyHP {
		g.hitEnemy = 14
	}
	if g.run.HP < hp {
		g.hitPlayer = 14
	}
	g.shake = 8
}

func (g *Game) bar(dst *ebiten.Image, x, y, w float64, cur, total int, c color.RGBA) {
	h := g.cellH * 0.55
	y += (g.cellH - h) / 2
	g.box(dst, x, y, w, h, colFloor, 1)
	if total > 0 && cur > 0 {
		g.box(dst, x, y, w*float64(cur)/float64(total), h, c, 1)
	}
}

func enemyTitle(r *run.Run, m *run.Monster) string {
	switch {
	case m.Conflict:
		return "CONFLITO · você e HEAD@{1}"
	case m.Hole:
		return "GLITCH · " + m.Name
	case m.Stray:
		return "GLITCH do cochilo"
	case m.Glitch:
		return "GLITCH de paradoxo"
	case m.Warning:
		file := strings.TrimPrefix(m.ID, "warn:")
		if i := strings.LastIndex(file, "#"); i >= 0 {
			file = file[:i]
		}
		return "WARNING em " + path.Base(file)
	case m.Boss():
		return run.BossName + " · você, ontem à noite"
	}
	return fmt.Sprintf("BUG em %s", m.ID)
}

func intentColor(k run.IntentKind) color.Color {
	switch k {
	case run.IntentHeavy, run.IntentTheirs:
		return colMonster
	case run.IntentReplicate:
		return colHP
	case run.IntentCorrupt:
		return colGlitch
	case run.IntentMimic:
		return colPlayer
	}
	return colHUDAccent
}

func (g *Game) intentIcon(k run.IntentKind) *ebiten.Image {
	switch k {
	case run.IntentHeavy, run.IntentTheirs:
		return g.art.Heavy
	case run.IntentReplicate:
		return g.art.Heal
	case run.IntentCorrupt:
		return g.art.CorruptIcon
	case run.IntentMimic:
		return g.art.Mimic
	}
	return g.art.Sword
}

func (g *Game) drawBattle(dst *ebiten.Image, b *run.Battle) {
	r := g.run
	m := b.Enemy
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	u := g.ui
	dst.Fill(colBackground)

	// palco: parede de código do lugar ao fundo e chão embaixo
	kind := art.KindRoom
	switch {
	case r.InFile():
		kind = art.KindFile
	case r.InReflog():
		kind = art.KindReflog
	}
	ext := strings.ToLower(path.Ext(r.File()))
	ts := g.zoom * 2
	tile := art.TileSize * ts
	// o palco usa só o que sobra acima do painel de baixo
	// em tela larga os botões vão em 3 colunas e o painel fica mais baixo
	cols, rows := g.battleCols(sw), g.battleRows(sw)
	my := g.battleMenuTop(sw, sh)
	menuH := sh - my - g.cellW
	area := sh - menuH - g.cellW*2
	stageY := math.Round(area * 0.58)
	for y := 0.0; y < stageY; y += tile {
		for x := 0.0; x < sw; x += tile {
			g.drawSprite(dst, g.art.WallFace(kind, ext, tileSeed(int(x/tile), int(y/tile))), x, y, ts, &[4]float32{0.55, 0.55, 0.6, 1})
		}
	}
	for y := stageY; y < sh; y += tile {
		for x := 0.0; x < sw; x += tile {
			g.drawSprite(dst, g.art.Floor(kind, ext, tileSeed(int(x/tile), int(y/tile))), x, y, ts, nil)
		}
	}

	shake := 0.0
	if g.shake > 0 {
		shake = float64(g.shake%3-1) * u * 2
	}

	// inimigo grande à direita, pisca branco quando apanha
	es := max(2, math.Floor(area*0.5/16))
	ex, ey := sw*0.62-8*es, stageY-13*es
	var tint *[4]float32
	switch {
	case b.Done && !b.Lost:
		// corrigido ou guardado no stash: some
		a := float32(max(0, 30-g.overBattle)) / 30
		tint = &[4]float32{a, a, a, a}
	case g.hitEnemy > 0 && g.hitEnemy%4 < 2:
		tint = &[4]float32{3, 3, 3, 1}
		ex += shake * 2
	}
	if m.Boss() {
		// o boss é você de lado, virado pra você, e um pouco maior
		bs := math.Floor(es * 1.15)
		g.drawSpriteFlip(dst, g.art.Mirror[art.ViewSide][art.FrameIdle], ex-(bs-es)*8, ey-(bs-es)*14+g.bob(1)*bs/g.zoom, bs, tint, true)
	} else {
		g.drawSprite(dst, g.monsterSprite(m), ex, ey+g.bob(1)*es/g.zoom, es, tint)
	}

	// você à esquerda, menor e mais perto
	ps := math.Floor(es * 0.75)
	px, py := sw*0.18-8*ps, stageY+area*0.04-6*ps
	if g.hitPlayer > 0 && g.hitPlayer%4 < 2 {
		px += shake * 2
	}
	g.drawSprite(dst, g.art.Player[art.ViewSide][art.FrameIdle], px, py+g.bob(0)*ps/g.zoom, ps, nil)

	// depois da confissão o ORIG fica no meio dos dois até a luta acabar
	if m.Boss() && (g.origIn > 0 || g.scene == scenePlay && g.storySeen["boss-merge"]) {
		k := 1.0
		if g.origIn > 0 {
			k = min(1, float64(g.origIn)/35)
			k = 1 - (1-k)*(1-k)
		}
		os := math.Floor(es * 0.6)
		ox := -16*os + k*(sw*0.4+8*os)
		g.drawSprite(dst, g.art.Orig[(g.tick/20)%2], ox, stageY-11*os+math.Sin(float64(g.tick)/18)*os, os, nil)
	}

	// painel do inimigo
	pad := g.cellW
	maxW := min(sw*0.55, g.cellW*48)
	lines := []textLine{{enemyTitle(r, m), colMonster}}
	if m.Where != "" {
		lines = append(lines, textLine{"dentro de " + m.Where, colHUD})
	}
	if m.Snippet != "" {
		for _, l := range g.wrap("› "+m.Snippet, maxW-pad*2) {
			lines = append(lines, textLine{l, colLabel})
		}
	}
	bh := float64(len(lines)+1)*g.cellH + u*8
	g.panel(dst, pad, pad, maxW, bh, colMonster)
	y := pad + u*4
	for i, l := range lines {
		x := pad * 2
		if i == 0 && m.Boss() {
			g.box(dst, x, y+u, g.adv("BOSS")+u*4, g.cellH-u*2, colMonster, 1)
			g.print(dst, x+u*2, y-u, "BOSS", colPanelEdge)
			x += g.adv("BOSS") + u*4 + g.cellW
		}
		g.print(dst, x, y, l.s, l.c)
		y += g.cellH
	}
	x := pad * 2
	x += g.icon(dst, g.art.Heart, x, y) + u*2
	g.meter(dst, x, y, maxW*0.6, m.HP, m.MaxHP, colMonster)
	g.print(dst, x+maxW*0.6+u*3, y, fmt.Sprintf("%d/%d", max(0, m.HP), m.MaxHP), colHUD)
	era := fmt.Sprintf("era %d/%d", r.Era, len(r.Levels)-1)
	if r.Era == len(r.Levels)-1 {
		era = "HEAD"
	}
	g.print(dst, pad+maxW-pad-g.adv(era), pad+u*4, era, colHUD)

	// balão da intenção, do lado do inimigo
	if !b.Done && !r.Dead {
		txt := b.Intent.Text
		iw := g.adv(txt) + g.cellW*4
		ix := min(sw-iw-pad, ex+16*es*0.8)
		iy := max(pad, ey-g.cellH*1.5)
		if m.Boss() {
			iy = max(pad, iy-es*2) // ele é mais alto, o balão não pode tapar a cabeça
		}
		g.panel(dst, ix, iy, iw, g.cellH+u*8, intentColor(b.Intent.Kind).(color.RGBA))
		g.icon(dst, g.intentIcon(b.Intent.Kind), ix+u*4, iy+u*4)
		g.print(dst, ix+u*4+8*u+u*3, iy+u*4, txt, intentColor(b.Intent.Kind))
	}

	// borda vermelha pulsando na luta do boss
	if m.Boss() && !b.Done {
		a := float32(0.25 + 0.2*math.Sin(float64(g.tick)/12))
		for i := range 4 {
			w := float64(i+1) * u * 3
			g.box(dst, 0, 0, w, sh, colMonster, a/4)
			g.box(dst, sw-w, 0, w, sh, colMonster, a/4)
			g.box(dst, 0, 0, sw, w, colMonster, a/4)
		}
	}

	for _, p := range g.pops {
		cx, cy := px+8*ps, py
		if p.enemy {
			cx, cy = ex+8*es, ey+4*es
		}
		cy -= float64(popFrames-p.left) * u * 0.6
		w := g.advScaled(p.text, 2)
		g.printScaled(dst, cx-w/2+u*2, cy+u*2, p.text, colPanelEdge, 2)
		g.printScaled(dst, cx-w/2, cy, p.text, p.c, 2)
	}

	// aviso de paradoxo, colado no menu pra não passar por cima de ninguém
	if r.CreatesParadox(m) && !b.Done && (g.tut == nil || g.tut.acted) {
		warn := fit(g, "passado: matar cria um PARADOXO. com metade da vida ele cabe no stash.", sw-pad*2)
		wy := my - g.cellH - u*6
		g.box(dst, 0, wy, sw, g.cellH+u*4, hex(0x2a0f26), 0.9)
		g.print(dst, (sw-g.adv(warn))/2, wy+u*2, warn, colGlitch)
	}

	// painel de baixo: log, você e o menu
	g.panel(dst, pad, my, sw-pad*2, menuH, colPortal)
	y = my + u*4
	for i, l := range lastN(b.Log, 2) {
		c := colHUD
		if i == len(lastN(b.Log, 2))-1 {
			c = colHUDAccent
		}
		g.print(dst, pad*2, y, fit(g, l, sw-pad*4), c)
		y += g.cellH
	}
	y += u * 2

	x = pad * 2
	x += g.icon(dst, g.art.Heart, x, y) + u*2
	g.meter(dst, x, y, g.cellW*10, r.HP, r.MaxHP(), colHP)
	x += g.cellW*10 + u*3
	hp := fmt.Sprintf("%d/%d", r.HP, r.MaxHP())
	g.print(dst, x, y, hp, colHP)
	x += g.adv(hp) + g.cellW*2
	for i := range r.MaxFoco() {
		img := g.art.FocoEmpty
		if i < r.Foco {
			img = g.art.Foco
		}
		x += g.icon(dst, img, x, y)
	}
	y += g.cellH + u*4

	if b.Done {
		g.print(dst, pad*2, y, fit(g, b.Result, sw-pad*4), colOrigin)
		y += g.cellH * 1.5
		kx := pad * 2
		kx += g.keycap(dst, kx, y, "ENTER") + g.cellW
		g.print(dst, kx, y, "continuar", colHUD)
		return
	}
	if r.Dead {
		return
	}

	// ações em tabela
	acts := g.run.Actions()
	colW := (sw - pad*4) / float64(cols)
	for i, a := range acts {
		bx := pad*2 + float64(i%cols)*colW
		by := y + float64(i/cols)*(g.cellH+u*6)
		accent, fg := colPanelLight, colHUD
		if !a.Enabled {
			fg = colDisabled
		}
		if a.Action == run.ActMerge || (a.Action == run.ActPop && a.Enabled) {
			accent, fg = colPortal, colPortal
		}
		if i == g.battleCur {
			accent = colPlayer
			if a.Enabled {
				fg = colPlayer
			}
		}
		g.panel(dst, bx, by-u*2, colW-pad, g.cellH+u*4, accent)
		kx := bx + u*3
		kx += g.keycap(dst, kx, by, fmt.Sprint(i+1)) + g.cellW
		g.print(dst, kx, by, a.Name, fg)
		ox := bx + colW - pad - u*4
		for range a.Cost {
			ox -= 8 * u
			g.icon(dst, g.art.Foco, ox, by)
		}
	}
	// descrição do botão escolhido
	if g.battleCur < len(acts) {
		dy := y + float64(rows)*(g.cellH+u*6)
		a := acts[g.battleCur]
		desc, c := a.Desc, color.Color(colHUDAccent)
		if !a.Enabled {
			desc, c = a.Why, colMonster
		}
		g.print(dst, pad*2, dy, fit(g, "› "+desc, sw-pad*4), c)
	}
}

// wrap quebra o texto em linhas que cabem em maxW pixels
func (g *Game) wrap(s string, maxW float64) []string {
	if g.adv(s) <= maxW {
		return []string{s}
	}
	var out []string
	cur := ""
	for _, word := range strings.Fields(s) {
		next := word
		if cur != "" {
			next = cur + " " + word
		}
		if g.adv(next) > maxW && cur != "" {
			out = append(out, cur)
			next = "  " + word
		}
		cur = next
	}
	return append(out, cur)
}
