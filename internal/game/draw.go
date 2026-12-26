package game

import (
	"fmt"
	"image/color"
	"path"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	cols := int(float64(sw) / g.cellW)
	rows := int(float64(sh)/g.cellH) - 2 // 2 linhas pro HUD

	// câmera centralizada no jogador
	p := g.world.Player
	view := dungeon.Rect{X: p.X - cols/2, Y: p.Y - rows/2, W: cols, H: rows}
	labels := g.labels(view)

	for y := range rows {
		for x := range cols {
			mp := world.Pos{X: view.X + x, Y: view.Y + y}
			ch, c := tileGlyph(g.world.Map.At(mp))
			if l, ok := labels[mp]; ok {
				ch, c = l.ch, l.color
			}
			if mp == p {
				ch, c = '@', colPlayer
			}
			if ch != ' ' {
				g.glyph(screen, x, y, ch, c)
			}
		}
	}

	g.drawHUD(screen, rows+1)
}

type label struct {
	ch    rune
	color color.Color
}

// o nome de cada sala fica escrito na parede de cima, tipo uma placa
func (g *Game) labels(view dungeon.Rect) map[world.Pos]label {
	out := map[world.Pos]label{}
	for _, r := range g.level().Rooms {
		top := dungeon.Rect{X: r.Rect.X - 1, Y: r.Rect.Y - 1, W: r.Rect.W + 2, H: 1}
		if !intersects(top, view) {
			continue
		}
		name, c := roomName(r), colLabel
		if r.Dir {
			c = colDirLabel
		}
		for i, ch := range []rune(name) {
			if i >= top.W {
				break
			}
			// placa não pode esconder a entrada de um corredor
			p := world.Pos{X: top.X + i, Y: top.Y}
			if g.world.Map.At(p) != world.Floor {
				out[p] = label{ch, c}
			}
		}
	}
	return out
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

func tileGlyph(t world.Tile) (rune, color.Color) {
	switch t {
	case world.Floor:
		return '·', colFloor
	case world.Wall:
		return '#', colWall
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

func (g *Game) drawHUD(dst *ebiten.Image, row int) {
	y := float64(row) * g.cellH
	x := g.cellW

	era := g.level().Era
	if era.Hash != "" {
		tag := fmt.Sprintf("era %d/%d", g.era, len(g.levels)-1)
		if g.era == len(g.levels)-1 {
			tag = "HEAD"
		}
		s := fmt.Sprintf("%s  %s  %s   ", tag, era.Hash[:7], era.When.Format("2006-01-02"))
		g.print(dst, x, y, s, colHUDAccent)
		x += text.Advance(s, g.face)
	}

	g.print(dst, x, y, g.whereAmI(), colHUD)

	help := fmt.Sprintf("turno %d · setas/hjkl andar · q sair", g.world.Turn)
	w := text.Advance(help, g.face)
	g.print(dst, float64(dst.Bounds().Dx())-w-g.cellW, y, help, colHUD)
}

func (g *Game) whereAmI() string {
	r := g.level().RoomAt(g.world.Player)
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
