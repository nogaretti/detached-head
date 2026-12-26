package game

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
)

const (
	graphLanes   = 9
	graphSpacing = 22 // distância entre commits no gráfico, em pixels de arte
)

var laneColors = []color.RGBA{hex(0x4de1c1), hex(0xc58fdb), hex(0xf2c14e), hex(0x7f9cd8), hex(0xe5636f)}

// fundo da tela de título: um git log --graph subindo devagar
func (g *Game) drawGraph(dst *ebiten.Image) {
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	u := g.ui
	laneW := sw / graphLanes
	step := graphSpacing * u
	scroll := float64(g.tick) * 0.35 * u
	first := int(scroll / step)
	alpha := float32(0.22)

	for row := first; row < first+int(sh/step)+2; row++ {
		y := sh - (float64(row)*step - scroll)
		rng := rand.New(rand.NewPCG(uint64(row), 42))
		lane := rng.IntN(graphLanes)
		c := laneColors[lane%len(laneColors)]
		x := laneW*float64(lane) + laneW/2

		// as trilhas de cada branch
		for l := range graphLanes {
			if (l+row/7)%3 == 0 {
				continue
			}
			lx := laneW*float64(l) + laneW/2
			g.box(dst, lx-u/2, y-step, u, step, laneColors[l%len(laneColors)], alpha*0.6)
		}
		// às vezes um merge na diagonal pra trilha do lado
		if rng.IntN(4) == 0 && lane+1 < graphLanes {
			nx := laneW*float64(lane+1) + laneW/2
			for i := range 8 {
				t := float64(i) / 8
				g.box(dst, x+(nx-x)*t-u/2, y-step*t-u/2, u*1.5, u*1.5, c, alpha)
			}
		}
		// o commit
		d := 4 * u
		g.box(dst, x-d/2, y-d/2, d, d, c, alpha*2)
	}
}

// logo em blocos, com degradê, sombra e um glitch de vez em quando
func (g *Game) drawLogo(dst *ebiten.Image, word string, cy, block float64) float64 {
	sw := float64(dst.Bounds().Dx())
	px, w := art.LogoPixels(word)
	if float64(w)*block > sw*0.92 {
		block = math.Floor(sw * 0.92 / float64(w))
	}
	x0 := (sw - float64(w)*block) / 2
	glitching := g.tick%170 < 8
	top, bottom := hex(0x4de1c1), hex(0xf2c14e)
	for _, p := range px {
		x := x0 + float64(p[0])*block
		y := cy + float64(p[1])*block
		if glitching && (p[1]+g.tick/2)%3 == 0 {
			x += float64(rand.IntN(3)-1) * block * 0.6
		}
		t := float64(p[1]) / (art.LogoHeight - 1)
		c := color.RGBA{
			uint8(float64(top.R) + (float64(bottom.R)-float64(top.R))*t),
			uint8(float64(top.G) + (float64(bottom.G)-float64(top.G))*t),
			uint8(float64(top.B) + (float64(bottom.B)-float64(top.B))*t), 0xff,
		}
		if glitching && (p[0]+g.tick)%7 == 0 {
			c = hex(0xff5fd2)
		}
		g.box(dst, x+block*0.25, y+block*0.25, block, block, colPanelEdge, 1) // sombra
		g.box(dst, x, y, block-g.ui*0.5, block-g.ui*0.5, c, 1)
	}
	return float64(art.LogoHeight) * block
}
