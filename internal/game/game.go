package game

import (
	"bytes"
	"errors"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/run"
)

const (
	fontSize    = 18
	flashFrames = 30
)

type Game struct {
	levels []dungeon.Level
	run    *run.Run

	tick       int
	flash      int // frames restantes do efeito de viagem
	overFrames int // frames desde que o jogo acabou (morte ou final)

	src          *text.GoTextFaceSource
	face         *text.GoTextFace
	scale        float64
	cellW, cellH float64
	pixel        *ebiten.Image
}

func New(levels []dungeon.Level) (*Game, error) {
	if len(levels) == 0 {
		return nil, errors.New("nenhuma era pra jogar")
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, err
	}

	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)

	g := &Game{levels: levels, run: run.New(levels), src: src, pixel: pixel}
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
	g.tick++
	if g.flash > 0 {
		g.flash--
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	if g.run.Over() {
		g.overFrames++
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.run = run.New(g.levels)
			g.flash = flashFrames
			g.overFrames = 0
		}
		return nil
	}

	switch {
	case pressed(ebiten.KeySpace):
		g.run.Wait()
	case inpututil.IsKeyJustPressed(ebiten.KeyComma):
		g.travel(-1)
	case inpututil.IsKeyJustPressed(ebiten.KeyPeriod):
		g.travel(1)
	default:
		if d, ok := readMove(); ok {
			wasReflog := g.run.InReflog()
			g.run.Move(d)
			if wasReflog && !g.run.InReflog() {
				g.flash = flashFrames
			}
		}
	}
	return nil
}

func (g *Game) travel(dir int) {
	if g.run.Travel(dir) {
		g.flash = flashFrames
	}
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
