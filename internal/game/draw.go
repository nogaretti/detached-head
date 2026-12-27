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

func (g *Game) drawPlay(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	worldH := float64(sh) - g.hudHeight()
	g.drawWorld(screen, float64(sw), worldH)

	if g.flash > 0 {
		g.tint(screen, colGlitch, float32(g.flash)/flashFrames*0.25)
	}
	if g.showMap {
		g.drawMinimap(screen)
		return
	}
	paused := g.scene == scenePause // na pausa a informação tá na própria pausa
	if !paused && !g.run.Over() && g.run.Battle() == nil {
		if g.cardLeft > 0 && !g.run.InReflog() {
			g.drawCard(screen)
		} else {
			g.drawObjective(screen)
		}
		g.drawSpeaking(screen)
		g.drawSpeech(screen)
		g.drawStairsPrompt(screen)
	}
	if !paused {
		g.drawHUD(screen)
	}
	if b := g.run.Battle(); b != nil && !g.run.Dead {
		g.drawBattle(screen, b)
	}
	if !paused {
		g.drawTutorial(screen)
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
func (g *Game) stairsPrompt() string {
	v := g.run.Vault()
	switch g.run.World.Map.At(g.run.World.Player) {
	case world.VaultDoor:
		return "abrir o cofre"
	case world.StairsUp:
		if v != nil {
			return "sair do cofre"
		}
		return "sair do arquivo"
	case world.Floor:
		if v == nil || v.Solved || v.PlateAt(g.run.World.Player) < 0 {
			return ""
		}
		return "consertar o teste (os vizinhos invertem)"
	case world.StairsDown:
		r := g.run.Level().RoomAt(g.run.World.Player)
		if r != nil {
			return "entrar em " + path.Base(r.Path)
		}
	}
	return ""
}

func (g *Game) drawStairsPrompt(dst *ebiten.Image) {
	s := g.stairsPrompt()
	if s == "" {
		return
	}
	keyW := g.adv("ENTER") + 4*g.ui
	w := keyW + g.cellW + g.adv(s)
	x := (float64(dst.Bounds().Dx()) - w) / 2
	y := g.speechBase(dst) + g.cellH*0.5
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
