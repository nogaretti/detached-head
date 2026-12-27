package game

import (
	"fmt"
	"image/color"
	"math"
	"path"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

const hudRows = 3

func (g *Game) drawPlay(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	rows := int(float64(sh)/g.cellH) - hudRows
	g.drawWorld(screen, float64(sw), float64(rows)*g.cellH)

	if g.flash > 0 {
		g.tint(screen, colGlitch, float32(g.flash)/flashFrames*0.25)
	}
	if g.showMap {
		g.drawMinimap(screen)
		return
	}
	if !g.run.Over() && g.run.Battle() == nil {
		g.drawTalk(screen)
		g.drawCard(screen)
		g.drawObjective(screen)
		g.drawStairsPrompt(screen, rows)
		if g.tut == nil {
			g.drawHint(screen, rows)
		}
	}
	g.drawHUD(screen, rows)
	if b := g.run.Battle(); b != nil && !g.run.Dead {
		g.drawBattle(screen, b)
	}
	if !g.showMap {
		g.drawTutorial(screen, rows)
	}
	switch {
	case g.run.Won:
		g.drawEnding(screen)
	case g.run.Dead:
		g.drawDeath(screen)
	}
}

// chão corrompido pisca devagar; quanto mais paradoxo, mais tile corrompido
func corrupted(p world.Pos, tick, n int) bool {
	h := uint32(p.X)*73856093 ^ uint32(p.Y)*19349663 ^ uint32(tick/12)*83492791
	return h%1000 < uint32(min(n*6, 120))
}

func (g *Game) monsterColor(m *run.Monster) color.Color {
	switch {
	case m.Glitch:
		return colGlitch
	case m.Warning:
		return colWarning
	case m.HP*2 < m.MaxHP:
		return colMonsterHurt
	}
	return colMonster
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
	sw := float64(dst.Bounds().Dx())
	top := float64(row) * g.cellH
	g.panel(dst, 0, top, sw, float64(dst.Bounds().Dy())-top, colPortal)
	pad := g.cellW * 1.5
	y := top + g.ui*3

	// as duas últimas mensagens, a mais nova mais forte
	for i, msg := range lastN(r.Log, 2) {
		c := colHUD
		if i == 1 || len(r.Log) == 1 {
			c = colHUDAccent
		}
		g.print(dst, pad, y, fit(g, msg, sw-2*pad), c)
		y += g.cellH
	}

	x := pad
	gap := g.cellW * 1.5
	chip := func(label string, bg, fg color.RGBA) {
		w := g.adv(label) + g.cellW
		g.box(dst, x, y, w, g.cellH, bg, 1)
		g.print(dst, x+g.cellW/2, y, label, fg)
		x += w + gap
	}

	if r.InReflog() {
		chip("REFLOG", hex(0x3a2a4f), colDirLabel)
	} else if era := r.Levels[r.Era].Era; era.Hash != "" {
		chip(g.eraTag()+" "+era.Hash[:7], colPanelLight, colHUDAccent)
	}

	x += g.icon(dst, g.art.Heart, x, y) + g.ui*2
	hpColor := colHP
	if r.HP*3 < r.MaxHP() {
		hpColor = colMonster
	}
	barW := g.cellW * 8
	g.meter(dst, x, y, barW, r.HP, r.MaxHP(), hpColor)
	x += barW + g.ui*2
	hp := fmt.Sprintf("%d/%d", r.HP, r.MaxHP())
	g.print(dst, x, y, hp, hpColor)
	x += g.adv(hp) + gap

	for i := range r.MaxFoco() {
		img := g.art.FocoEmpty
		if i < r.Foco {
			img = g.art.Foco
		}
		x += g.icon(dst, img, x, y)
	}
	x += gap

	chip(r.Rank(), hex(0x1b2438), colLabel)

	if r.Era > 0 && !r.InReflog() {
		var tint *[4]float32
		label, c := "ok", colOrigin
		if !r.HasKey() {
			tint = &[4]float32{0.35, 0.35, 0.4, 1}
			label, c = fmt.Sprintf("%d suspeitos", len(r.Changed())), colModified
			if len(r.Changed()) == 1 {
				label = "1 suspeito"
			}
		}
		s := g.cellH / 16
		g.drawSprite(dst, g.art.Hash, x, y, s, tint)
		x += g.cellH + g.ui
		g.print(dst, x, y, label, c)
		x += g.adv(label) + gap
	}
	if r.Paradox > 0 {
		x += g.iconBig(dst, g.art.Glitch, x, y) + g.ui
		n := fmt.Sprint(r.Paradox)
		g.print(dst, x, y, n, colGlitch)
		x += g.adv(n) + gap
	}

	if room := sw - x - pad; room > g.cellW*4 {
		g.print(dst, x, y, fit(g, g.whereAmI(), room), colHUD)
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
	if g.run.Vault() != nil {
		return "cofre de " + path.Base(g.run.File())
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
	v := g.run.Vault()
	switch g.run.World.Map.At(g.run.World.Player) {
	case world.VaultDoor:
		s = "abrir o cofre"
	case world.StairsUp:
		s = "sair do arquivo"
		if v != nil {
			s = "sair do cofre"
		}
	case world.Floor:
		if v == nil || v.Solved || v.PlateAt(g.run.World.Player) < 0 {
			return
		}
		s = "consertar o teste (os vizinhos invertem)"
	case world.StairsDown:
		r := g.run.Level().RoomAt(g.run.World.Player)
		if r == nil {
			return
		}
		s = "entrar em " + path.Base(r.Path)
	default:
		return
	}
	keyW := g.adv("ENTER") + 4*g.ui
	w := keyW + g.cellW + g.adv(s)
	x := (float64(dst.Bounds().Dx()) - w) / 2
	y := float64(bottomRow-2) * g.cellH
	g.panel(dst, x-g.cellW, y-g.ui*3, w+g.cellW*2, g.cellH+g.ui*6, colStairs)
	x += g.keycap(dst, x, y, "ENTER") + g.cellW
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
