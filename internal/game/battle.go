package game

import (
	"fmt"
	"image/color"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/run"
)

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5}

func (g *Game) updateBattle(b *run.Battle) {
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
	g.run.Act(a.Action)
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
	case m.Name == "???":
		return "???"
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

func (g *Game) drawBattle(dst *ebiten.Image, b *run.Battle) {
	r := g.run
	m := b.Enemy
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())

	g.tint(dst, colBackground, 0.88)

	// painel no meio da tela, com borda
	pw := min(sw-g.cellW*2, g.cellW*64)
	ph := min(sh-g.cellH, g.cellH*26)
	px, py := (sw-pw)/2, (sh-ph)/2
	shake := 0.0
	if g.shake > 0 {
		shake = float64(g.shake%3-1) * g.scale * 2
	}
	px += shake
	g.box(dst, px-2, py-2, pw+4, ph+4, colPortal, 0.9)
	g.box(dst, px, py, pw, ph, colBackground, 1)

	x, y := px+g.cellW*2, py+g.cellH
	maxW := pw - g.cellW*4
	line := func(s string, c color.Color) {
		for _, l := range g.wrap(s, maxW) {
			g.print(dst, x, y, l, c)
			y += g.cellH
		}
	}

	// inimigo
	era := fmt.Sprintf("era %d/%d", r.Era, len(r.Levels)-1)
	if r.Era == len(r.Levels)-1 {
		era = "HEAD"
	}
	g.print(dst, px+pw-g.cellW*2-text.Advance(era, g.face), y, era, colHUD)
	line(enemyTitle(r, m), colMonster)
	if m.Where != "" {
		line("dentro de "+m.Where, colHUD)
	}
	if m.Snippet != "" {
		line("› "+m.Snippet, colLabel)
	}

	big := g.bigFace
	glyph := string(m.Glyph)
	gc := g.monsterCell(m).color
	if (g.tick/30)%2 == 0 && m.Name == "???" {
		gc = colPlayer
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(px+(pw-text.Advance(glyph, big))/2, y)
	op.ColorScale.ScaleWithColor(gc)
	text.Draw(dst, glyph, big, op)
	y += g.cellH * 4

	barW := pw / 2
	g.print(dst, x, y, "♥", colMonster)
	g.bar(dst, x+g.cellW*2, y, barW, m.HP, m.MaxHP, colMonster)
	g.print(dst, x+g.cellW*3+barW, y, fmt.Sprintf("%d/%d", max(0, m.HP), m.MaxHP), colHUD)
	y += g.cellH * 1.4

	if !b.Done && !r.Dead {
		line("intenção: "+b.Intent.Text, intentColor(b.Intent.Kind))
	}
	if r.CreatesParadox(m) && !b.Done {
		line("! você tá no passado: corrigir esse bug cria um PARADOXO.", colGlitch)
		line("  git stash poupa ele e o futuro continua igual.", colHUD)
	}

	// log da luta
	y += g.cellH * 0.5
	g.box(dst, px+g.cellW, y-g.cellH*0.2, pw-g.cellW*2, 1, colWall, 1)
	y += g.cellH * 0.3
	for i, l := range b.Log {
		c := colHUD
		if i == len(b.Log)-1 {
			c = colHUDAccent
		}
		line(l, c)
	}

	// jogador e menu, presos embaixo do painel
	y = py + ph - g.cellH*8
	g.box(dst, px+g.cellW, y-g.cellH*0.4, pw-g.cellW*2, 1, colWall, 1)
	g.print(dst, x, y, "@", colPlayer)
	g.print(dst, x+g.cellW*2, y, "♥", colHP)
	g.bar(dst, x+g.cellW*4, y, barW*0.6, r.HP, r.MaxHP(), colHP)
	fx := x + g.cellW*5 + barW*0.6
	g.print(dst, fx, y, fmt.Sprintf("%d/%d   foco ", r.HP, r.MaxHP()), colHUD)
	fx += text.Advance(fmt.Sprintf("%d/%d   foco ", r.HP, r.MaxHP()), g.face)
	g.print(dst, fx, y, strings.Repeat("●", r.Foco), colPortal)
	g.print(dst, fx+text.Advance(strings.Repeat("●", r.Foco), g.face), y,
		strings.Repeat("○", r.MaxFoco()-r.Foco), colHUD)
	y += g.cellH * 1.5

	if b.Done {
		line(b.Result, colOrigin)
		y += g.cellH
		line("[enter] continuar", colHUD)
		return
	}
	if r.Dead {
		return
	}

	for i, a := range g.run.Actions() {
		label := fmt.Sprintf("%d %-11s", i+1, a.Name)
		if a.Cost > 0 {
			label += fmt.Sprintf(" (%d●)", a.Cost)
		} else {
			label += "     "
		}
		c, dc := colHUD, colHUD
		if !a.Enabled {
			c, dc = colChecked, colChecked
		}
		if i == g.battleCur {
			g.print(dst, x-g.cellW*1.5, y, ">", colPlayer)
			if a.Enabled {
				c, dc = colPlayer, colHUDAccent
			}
		}
		g.print(dst, x, y, label, c)
		g.print(dst, x+text.Advance(label+"  ", g.face), y, a.Desc, dc)
		y += g.cellH
	}
}

// wrap quebra o texto em linhas que cabem em maxW pixels
func (g *Game) wrap(s string, maxW float64) []string {
	if text.Advance(s, g.face) <= maxW {
		return []string{s}
	}
	var out []string
	cur := ""
	for _, word := range strings.Fields(s) {
		next := word
		if cur != "" {
			next = cur + " " + word
		}
		if text.Advance(next, g.face) > maxW && cur != "" {
			out = append(out, cur)
			next = "  " + word
		}
		cur = next
	}
	return append(out, cur)
}
