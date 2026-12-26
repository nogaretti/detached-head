package game

import (
	"bytes"
	"errors"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const fontSize = 18

type Game struct {
	levels []dungeon.Level
	era    int
	world  *world.World

	src          *text.GoTextFaceSource
	face         *text.GoTextFace
	scale        float64
	cellW, cellH float64
}

// New começa o jogo na era indicada (normalmente a última, o HEAD).
func New(levels []dungeon.Level, era int) (*Game, error) {
	if era < 0 || era >= len(levels) {
		return nil, errors.New("era invalida")
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, err
	}

	l := levels[era]
	g := &Game{
		levels: levels,
		era:    era,
		world:  &world.World{Map: l.Map, Player: l.Start},
		src:    src,
	}
	g.setScale(1)
	return g, nil
}

func (g *Game) level() *dungeon.Level {
	return &g.levels[g.era]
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

func (g *Game) Layout(w, h int) (int, int) {
	panic("usa LayoutF")
}

// desenha em pixels reais do monitor (HiDPI)
func (g *Game) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	g.setScale(s)
	return math.Ceil(w * s), math.Ceil(h * s)
}
