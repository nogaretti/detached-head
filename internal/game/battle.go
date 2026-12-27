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
	"github.com/nogaretti/detached-head/internal/run"
)

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6}

func (g *Game) updateBattle(b *run.Battle) {
	if !b.Done {
		g.overBattle = 0
	} else {
		g.overBattle++
	}
	if b.Done {
		if confirmPressed() {
			g.run.EndBattle()
			g.battleCur = 0
		}
		return
	}

	actions := g.run.Actions()
	switch {
	case pressed(ebiten.KeyArrowUp) || pressed(ebiten.KeyK) || pressed(ebiten.KeyW):
		g.battleCur = (g.battleCur + len(actions) - 1) % len(actions)
	case pressed(ebiten.KeyArrowDown) || pressed(ebiten.KeyJ) || pressed(ebiten.KeyS):
		g.battleCur = (g.battleCur + 1) % len(actions)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace):
		g.act(actions[g.battleCur])
	}
	for i, k := range numberKeys {
		if i < len(actions) && inpututil.IsKeyJustPressed(k) {
			g.battleCur = i
			g.act(actions[i])
		}
	}
}

func (g *Game) act(a run.ActionInfo) {
	if !a.Enabled {
		return
	}
	b := g.run.Battle()
	enemyHP, hp := b.Enemy.HP, g.run.HP
	g.run.Act(a.Action)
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
	case run.IntentHeavy:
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
	case run.IntentHeavy:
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
	cols := 2
	if sw/g.cellW >= 90 {
		cols = 3
	}
	rows := (len(g.run.Actions()) + cols - 1) / cols
	menuH := g.cellH*4.4 + float64(rows)*(g.cellH+u*6) + u*10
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
	case b.Done:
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
		iy := ey - g.cellH*0.5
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

	// faixa de aviso de paradoxo
	if r.CreatesParadox(m) && !b.Done {
		warn := "! você tá no passado: corrigir esse bug cria um PARADOXO. o stash poupa."
		wy := stageY + g.cellH*0.3
		g.box(dst, 0, wy, sw, g.cellH+u*4, hex(0x2a0f26), 0.9)
		g.print(dst, (sw-g.adv(fit(g, warn, sw-pad*2)))/2, wy+u*2, fit(g, warn, sw-pad*2), colGlitch)
	}

	// painel de baixo: log, você e o menu
	my := sh - menuH - pad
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
	g.print(dst, x+g.cellW, y, r.Rank(), colLabel)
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

	// ações em duas colunas de botões
	acts := g.run.Actions()
	colW := (sw - pad*4) / float64(cols)
	for i, a := range acts {
		bx := pad*2 + float64(i%cols)*colW
		by := y + float64(i/cols)*(g.cellH+u*6)
		accent, fg := colPanelLight, colHUD
		if !a.Enabled {
			fg = colChecked
		}
		if a.Action == run.ActMerge {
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
		g.print(dst, pad*2, dy, fit(g, "› "+acts[g.battleCur].Desc, sw-pad*4), colHUDAccent)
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
