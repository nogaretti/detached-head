package game

import (
	"fmt"
	"image/color"
	"math"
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

func (g *Game) drawPlay(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	cols := int(float64(sw) / g.cellW)
	rows := int(float64(sh)/g.cellH) - hudRows

	w := g.run.World
	p := w.Player
	view := dungeon.Rect{X: p.X - cols/2, Y: p.Y - rows/2, W: cols, H: rows}
	overlay := g.overlay(view)
	if g.run.OriginVisible() {
		overlay[g.run.Origin] = cell{'◊', colOrigin}
	}
	for _, h := range g.run.Hotfixes() {
		overlay[h] = cell{'+', colHP}
	}
	if k, ok := g.run.KeyPos(); ok {
		c := colOrigin
		if (g.tick/15)%2 == 0 {
			c = colStairs
		}
		overlay[k] = cell{'¤', c}
	}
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
				ch, c = g.playerCell()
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
	if g.showMap {
		g.drawMinimap(screen)
		return
	}
	if !g.run.Over() && g.run.Battle() == nil {
		g.drawCard(screen)
		g.drawObjective(screen)
		g.drawStairsPrompt(screen, rows)
		g.drawHint(screen, rows)
	}
	g.drawHUD(screen, rows)
	if b := g.run.Battle(); b != nil && !g.run.Dead {
		g.drawBattle(screen, b)
	}
	switch {
	case g.run.Won:
		g.drawEnding(screen)
	case g.run.Dead:
		g.drawDeath(screen)
	}
}

// depois do final o jogador vira o que ele sempre foi
func (g *Game) playerCell() (rune, color.Color) {
	if !g.run.Won {
		return '@', colPlayer
	}
	if (g.tick/6)%2 == 0 {
		return 'Ж', colGlitch
	}
	return 'Ж', colMonster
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
	if m.Warning {
		return cell{m.Glyph, colWarning}
	}
	if m.HP*2 < m.MaxHP {
		return cell{m.Glyph, colMonsterHurt}
	}
	return cell{m.Glyph, colMonster}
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
		c := g.plateColor(r)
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
	case r.Label != "":
		return r.Label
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
		switch {
		case reflog:
			return '·', colReflogFloor
		case g.run.InFile():
			return '·', colFileFloor
		}
		return '·', colFloor
	case world.Wall:
		switch {
		case reflog:
			return '▒', colReflogWall
		case g.run.InFile():
			return '▓', colFileWall
		}
		return '#', colWall
	case world.Portal:
		if (g.tick/20)%2 == 0 {
			return 'Ω', colPortal
		}
		return 'Ω', colPortalDim
	case world.StairsDown:
		return '>', colStairs
	case world.StairsUp:
		return '<', colStairs
	}
	return ' ', nil
}

func (g *Game) glyph(dst *ebiten.Image, x, y int, ch rune, c color.Color) {
	g.print(dst, float64(x)*g.cellW, float64(y)*g.cellH, string(ch), c)
}

func (g *Game) print(dst *ebiten.Image, px, py float64, s string, c color.Color) {
	g.printScaled(dst, px, py, s, c, 1)
}

// printScaled desenha o texto k vezes maior que o normal (sempre em escala inteira, pra ficar nítido)
func (g *Game) printScaled(dst *ebiten.Image, px, py float64, s string, c color.Color, k float64) {
	op := &text.DrawOptions{}
	op.GeoM.Scale(g.ui*k, g.ui*k)
	op.GeoM.Translate(math.Round(px), math.Round(py))
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, g.face, op)
}

func (g *Game) adv(s string) float64 { return text.Advance(s, g.face) * g.ui }

func (g *Game) advScaled(s string, k float64) float64 { return g.adv(s) * k }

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
		x += g.adv(s)
	}

	if r.InReflog() {
		put("REFLOG   ", colPortal)
	} else if era := r.Levels[r.Era].Era; era.Hash != "" {
		put(fmt.Sprintf("%s  %s   ", g.eraTag(), era.Hash[:7]), colHUDAccent)
	}

	hpColor := colHP
	if r.HP*3 < r.MaxHP() {
		hpColor = colMonster
	}
	put(fmt.Sprintf("♥ %d/%d   ", r.HP, r.MaxHP()), hpColor)
	put(r.Rank()+"   ", colLabel)
	if r.Era > 0 && !r.InReflog() {
		if r.HasKey() {
			put("hash ¤ ok   ", colOrigin)
		} else {
			put("hash ? ", colHUD)
			n := len(r.Changed())
			label := fmt.Sprintf("(%d modificados)   ", n)
			if n == 1 {
				label = "(1 modificado)   "
			}
			put(label, colModified)
		}
	}
	if r.Paradox > 0 {
		put(fmt.Sprintf("paradoxos %d   ", r.Paradox), colGlitch)
	}
	// o "onde você tá" usa o que sobrar da linha
	where := g.whereAmI()
	room := float64(dst.Bounds().Dx()) - x - pad
	for len(where) > 3 && g.adv(where) > room {
		where = string([]rune(where)[:len([]rune(where))-2]) + "…"
		where = strings.TrimSuffix(strings.TrimSuffix(where, "……"), "…") + "…"
	}
	put(where, colHUD)

	// a ajuda encolhe conforme o espaço que sobra na linha
	right := float64(dst.Bounds().Dx()) - pad
	for _, help := range []string{
		fmt.Sprintf("turno %d · t ir pro objetivo · z descansar · , passado · m mapa", r.World.Turn),
		fmt.Sprintf("turno %d · , passado · . futuro", r.World.Turn),
		fmt.Sprintf("turno %d", r.World.Turn),
	} {
		if w := g.adv(help); x+pad+w <= right {
			g.print(dst, right-w, y, help, colHUD)
			break
		}
	}
}

func (g *Game) eraTag() string {
	r := g.run
	switch r.Era {
	case len(r.Levels) - 1:
		return "HEAD"
	case 0:
		return "GÊNESE"
	}
	return fmt.Sprintf("era %d/%d", r.Era, len(r.Levels)-1)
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
	if g.run.InFile() {
		if r == nil {
			return g.run.File()
		}
		return fmt.Sprintf("%s › %s (%d linhas)", path.Base(g.run.File()), r.Label, r.Lines)
	}
	switch {
	case r == nil:
		return "corredor"
	case r.Dir && r.Path == "":
		return "raiz do repo"
	case r.Dir:
		return r.Path + "/"
	case r.Lines == 0:
		return r.Path + " (binário)"
	}
	return fmt.Sprintf("%s (%d linhas)", r.Path, r.Lines)
}

// quando o jogador tá em cima de uma escada, diz o que o enter faz
func (g *Game) drawStairsPrompt(dst *ebiten.Image, bottomRow int) {
	var s string
	switch g.run.World.Map.At(g.run.World.Player) {
	case world.StairsDown:
		r := g.run.Level().RoomAt(g.run.World.Player)
		if r == nil {
			return
		}
		s = "[enter] entrar em " + path.Base(r.Path)
	case world.StairsUp:
		s = "[enter] sair do arquivo"
	default:
		return
	}
	w := g.adv(s)
	x := (float64(dst.Bounds().Dx()) - w) / 2
	y := float64(bottomRow-1) * g.cellH
	g.box(dst, x-g.cellW, y-g.cellH*0.15, w+g.cellW*2, g.cellH*1.3, colBackground, 0.9)
	g.print(dst, x, y, s, colStairs)
}

// amarelo = arquivo modificado (o hash pode estar nele), cinza = já vasculhado
func (g *Game) plateColor(r dungeon.Room) color.Color {
	switch {
	case r.Dir:
		return colDirLabel
	case g.run.InFile() || g.run.InReflog() || g.run.Era == 0:
		return colLabel
	case g.run.HasKey():
		return colLabel
	case g.run.Checked(r.Path):
		return colChecked
	case g.run.IsChanged(r.Path):
		return colModified
	}
	return colLabel
}
