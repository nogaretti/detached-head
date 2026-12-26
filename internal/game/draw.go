package game

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

const hudRows = 3

var glitchGlyphs = []rune("▓▒░#%&$@")

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	cols := int(float64(sw) / g.cellW)
	rows := int(float64(sh)/g.cellH) - hudRows

	w := g.run.World
	p := w.Player
	view := dungeon.Rect{X: p.X - cols/2, Y: p.Y - rows/2, W: cols, H: rows}
	overlay := g.overlay(view)
	for _, m := range g.run.Monsters() {
		overlay[m.Pos] = g.monsterCell(m)
	}

	// intensidade do glitch: começa forte logo depois da viagem e some
	glitch := float64(g.flash) / flashFrames * 0.5
	corruption := g.run.Corruption()

	for y := range rows {
		for x := range cols {
			mp := world.Pos{X: view.X + x, Y: view.Y + y}
			ch, c := g.tileGlyph(w.Map.At(mp))
			if corruption > 0 && w.Map.At(mp) == world.Floor && corrupted(mp, g.tick, corruption) {
				ch, c = '▒', colCorrupt
			}
			if o, ok := overlay[mp]; ok {
				ch, c = o.ch, o.color
			}
			if mp == p {
				ch, c = '@', colPlayer
			}
			if glitch > 0 && mp != p && rand.Float64() < glitch {
				ch, c = glitchGlyphs[rand.IntN(len(glitchGlyphs))], colGlitch
			}
			if ch != ' ' {
				g.glyph(screen, x, y, ch, c)
			}
		}
	}

	if g.flash > 0 {
		g.tint(screen, colGlitch, float32(g.flash)/flashFrames*0.25)
	}
	g.drawHUD(screen, rows)
	if g.run.Dead {
		g.drawDeath(screen)
	}
}

// chão corrompido pisca devagar; quanto mais paradoxo, mais tile corrompido
func corrupted(p world.Pos, tick, n int) bool {
	h := uint32(p.X)*73856093 ^ uint32(p.Y)*19349663 ^ uint32(tick/12)*83492791
	return h%1000 < uint32(min(n*6, 120))
}

func (g *Game) monsterCell(m *run.Monster) cell {
	if m.Glitch {
		if (g.tick/6)%2 == 0 {
			return cell{m.Glyph, colGlitch}
		}
		return cell{m.Glyph, colCorrupt}
	}
	if m.HP*2 < m.MaxHP {
		return cell{m.Glyph, colMonsterHurt}
	}
	return cell{m.Glyph, colMonster}
}

func (g *Game) drawDeath(dst *ebiten.Image) {
	g.tint(dst, colBackground, 0.85)
	r := g.run
	lines := []struct {
		s string
		c color.Color
	}{
		{"Segmentation fault (core dumped)", colMonster},
		{"", nil},
		{fmt.Sprintf("voce chegou ate a era %d de %d", r.Era, len(r.Levels)-1), colHUDAccent},
		{fmt.Sprintf("%d bugs eliminados · %d paradoxos · %d turnos", r.Kills, r.Paradox, r.World.Turn), colHUD},
		{"", nil},
		{"r tentar de novo · q sair", colHUD},
	}
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	y := sh/2 - float64(len(lines))*g.cellH/2
	for _, l := range lines {
		if l.s != "" {
			g.print(dst, (sw-text.Advance(l.s, g.face))/2, y, l.s, l.c)
		}
		y += g.cellH
	}
}

type cell struct {
	ch    rune
	color color.Color
}

// placas das salas (na parede de cima) e ecos do reflog (no chão)
func (g *Game) overlay(view dungeon.Rect) map[world.Pos]cell {
	out := map[world.Pos]cell{}
	m := g.run.World.Map
	lvl := g.run.Level()

	for _, r := range lvl.Rooms {
		top := dungeon.Rect{X: r.Rect.X - 1, Y: r.Rect.Y - 1, W: r.Rect.W + 2, H: 1}
		if !intersects(top, view) {
			continue
		}
		c := colLabel
		if r.Dir {
			c = colDirLabel
		}
		name := []rune(roomName(r))
		start, n := plateSpot(m, top, len(name))
		for i := range n {
			out[world.Pos{X: start + i, Y: top.Y}] = cell{name[i], c}
		}
	}

	for _, n := range lvl.Notes {
		for i, ch := range []rune(n.Text) {
			p := n.Pos.Add(world.Pos{X: i})
			if m.At(p) == world.Floor {
				out[p] = cell{ch, colEcho}
			}
		}
	}
	return out
}

// plateSpot acha o maior trecho de parede contínua na linha de cima da sala pra escrever o nome,
// assim a placa nunca esconde a entrada de um corredor. Devolve o x inicial e quantas letras cabem.
// A placa começa em cima da sala mas pode vazar pra direita, por cima do vazio.
func plateSpot(m *world.Map, top dungeon.Rect, want int) (int, int) {
	limit := top.X + max(top.W, want)
	bestX, bestN := top.X, 0
	for x := top.X; x < top.X+top.W; {
		if m.At(world.Pos{X: x, Y: top.Y}) == world.Floor {
			x++
			continue
		}
		run := 0
		for x+run < limit && m.At(world.Pos{X: x + run, Y: top.Y}) != world.Floor {
			run++
		}
		if min(run, want) > bestN {
			bestX, bestN = x, min(run, want)
		}
		x += run
	}
	return bestX, bestN
}

func roomName(r dungeon.Room) string {
	switch {
	case r.Dir && r.Path == "":
		return "/"
	case r.Dir:
		return path.Base(r.Path) + "/"
	}
	return path.Base(r.Path)
}

func intersects(a, b dungeon.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func (g *Game) tileGlyph(t world.Tile) (rune, color.Color) {
	reflog := g.run.InReflog()
	switch t {
	case world.Floor:
		if reflog {
			return '·', colReflogFloor
		}
		return '·', colFloor
	case world.Wall:
		if reflog {
			return '▒', colReflogWall
		}
		return '#', colWall
	case world.Portal:
		if (g.tick/20)%2 == 0 {
			return 'Ω', colPortal
		}
		return 'Ω', colPortalDim
	}
	return ' ', nil
}

func (g *Game) glyph(dst *ebiten.Image, x, y int, ch rune, c color.Color) {
	g.print(dst, float64(x)*g.cellW, float64(y)*g.cellH, string(ch), c)
}

func (g *Game) print(dst *ebiten.Image, px, py float64, s string, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(px, py)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, g.face, op)
}

// pinta a tela toda com uma cor semi-transparente
func (g *Game) tint(dst *ebiten.Image, c color.RGBA, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy()))
	op.ColorScale.Scale(float32(c.R)/255*alpha, float32(c.G)/255*alpha, float32(c.B)/255*alpha, alpha)
	dst.DrawImage(g.pixel, op)
}

func (g *Game) drawHUD(dst *ebiten.Image, row int) {
	r := g.run
	pad := g.cellW
	line := func(i int) float64 { return float64(row+i) * g.cellH }

	// as duas últimas mensagens, a mais nova mais forte
	for i, msg := range lastN(r.Log, 2) {
		c := colHUD
		if i == 1 || len(r.Log) == 1 {
			c = colHUDAccent
		}
		g.print(dst, pad, line(i), msg, c)
	}

	y := line(2)
	x := pad
	put := func(s string, c color.Color) {
		g.print(dst, x, y, s, c)
		x += text.Advance(s, g.face)
	}

	if r.InReflog() {
		put("REFLOG   ", colPortal)
	} else if era := r.Level().Era; era.Hash != "" {
		tag := fmt.Sprintf("era %d/%d", r.Era, len(r.Levels)-1)
		if r.Era == len(r.Levels)-1 {
			tag = "HEAD"
		}
		put(fmt.Sprintf("%s  %s  %s   ", tag, era.Hash[:7], era.When.Format("2006-01-02")), colHUDAccent)
	}

	hpColor := colHP
	if r.HP*3 < run.MaxHP {
		hpColor = colMonster
	}
	put(fmt.Sprintf("♥ %d/%d   ", r.HP, run.MaxHP), hpColor)
	put("tempo ", colHUD)
	put(strings.Repeat("●", r.Charges), colPortal)
	put(strings.Repeat("○", run.MaxCharges-r.Charges)+"   ", colHUD)
	if r.Paradox > 0 {
		put(fmt.Sprintf("paradoxos %d   ", r.Paradox), colGlitch)
	}
	put(g.whereAmI(), colHUD)

	// a ajuda encolhe conforme o espaço que sobra na linha
	right := float64(dst.Bounds().Dx()) - pad
	for _, help := range []string{
		fmt.Sprintf("turno %d · hjkl andar · espaco esperar · , passado · . futuro", r.World.Turn),
		fmt.Sprintf("turno %d · , passado · . futuro", r.World.Turn),
		fmt.Sprintf("turno %d", r.World.Turn),
	} {
		if w := text.Advance(help, g.face); x+pad+w <= right {
			g.print(dst, right-w, y, help, colHUD)
			break
		}
	}
}

func lastN(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

func (g *Game) whereAmI() string {
	if g.run.InReflog() {
		return "entre os commits"
	}
	r := g.run.Level().RoomAt(g.run.World.Player)
	switch {
	case r == nil:
		return "corredor"
	case r.Dir && r.Path == "":
		return "raiz do repo"
	case r.Dir:
		return r.Path + "/"
	case r.Lines == 0:
		return r.Path + " (binario)"
	}
	return fmt.Sprintf("%s (%d linhas)", r.Path, r.Lines)
}
