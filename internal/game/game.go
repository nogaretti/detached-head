package game

import (
	"bytes"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/nogaretti/detached-head/internal/world"
)

const fontSize = 18

type Game struct {
	world *world.World

	src          *text.GoTextFaceSource
	face         *text.GoTextFace
	scale        float64
	cellW, cellH float64
}

func New(w *world.World) (*Game, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, err
	}
	g := &Game{world: w, src: src}
	g.setScale(1)
	return g, nil
}

// recria a fonte quando a escala do monitor muda, senão o texto fica borrado
func (g *Game) setScale(s float64) {
	if s == g.scale {
		return
	}
	g.scale = s
	g.face = &text.GoTextFace{Source: g.src, Size: fontSize * s}
	g.cellW = math.Ceil(text.Advance("M", g.face))
	g.cellH = math.Ceil(fontSize * 1.25 * s)
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if d, ok := readMove(); ok {
		g.world.Move(d)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(colBackground)

	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	cols := int(float64(sw) / g.cellW)
	rows := int(float64(sh)/g.cellH) - 2 // 2 linhas pro HUD

	// câmera centralizada no jogador
	p := g.world.Player
	ox, oy := p.X-cols/2, p.Y-rows/2

	for y := range rows {
		for x := range cols {
			mp := world.Pos{X: ox + x, Y: oy + y}
			ch, c := tileGlyph(g.world.Map.At(mp))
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
	pad := g.cellW
	status := fmt.Sprintf("HEAD  turno %d", g.world.Turn)
	g.print(dst, pad, y, status, colHUDAccent)

	help := "setas/hjkl andar · q sair"
	w := text.Advance(help, g.face)
	g.print(dst, float64(dst.Bounds().Dx())-w-pad, y, help, colHUD)
}

func (g *Game) Layout(w, h int) (int, int) {
	panic("usa LayoutF")
}

// desenha em pixels reais do monitor (HiDPI)
func (g *Game) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	g.setScale(s)
	return math.Ceil(w * s), math.Ceil(h * s)
}
