package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

var (
	mmFloor     = hex(0x3a3e52)
	mmWall      = hex(0x23252f)
	mmFile      = hex(0x41608f)
	mmDir       = hex(0x6e4c8c)
	mmReflog    = hex(0x4a3a63)
	mmReflogWal = hex(0x2a2238)
)

// o minimapa é uma imagem com 1 pixel por tile, refeita só quando o mapa muda
type minimapCache struct {
	src *world.Map
	img *ebiten.Image
}

func (g *Game) minimapImage() *ebiten.Image {
	m := g.run.World.Map
	if g.mm.src == m {
		return g.mm.img
	}

	reflog := g.run.InReflog()
	pix := make([]byte, m.W*m.H*4)
	set := func(p world.Pos, c color.RGBA) {
		i := (p.Y*m.W + p.X) * 4
		pix[i], pix[i+1], pix[i+2], pix[i+3] = c.R, c.G, c.B, 0xff
	}
	for y := range m.H {
		for x := range m.W {
			p := world.Pos{X: x, Y: y}
			switch m.At(p) {
			case world.StairsUp, world.StairsDown, world.VaultDoor, world.Gate:
				set(p, colStairs)
			case world.Floor, world.Portal:
				if reflog {
					set(p, mmReflog)
				} else {
					set(p, mmFloor)
				}
			case world.Wall:
				if reflog {
					set(p, mmReflogWal)
				} else {
					set(p, mmWall)
				}
			}
		}
	}
	for _, r := range g.run.Level().Rooms {
		c := mmFile
		if r.Dir {
			c = mmDir
		}
		fill(r.Rect, func(p world.Pos) { set(p, c) })
	}

	if g.mm.img != nil {
		g.mm.img.Deallocate()
	}
	img := ebiten.NewImage(m.W, m.H)
	img.WritePixels(pix)
	g.mm = minimapCache{src: m, img: img}
	return img
}

func fill(r dungeon.Rect, fn func(world.Pos)) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			fn(world.Pos{X: x, Y: y})
		}
	}
}

func (g *Game) drawMinimap(dst *ebiten.Image) {
	g.tint(dst, colBackground, 0.97)
	img := g.minimapImage()
	m := g.run.World.Map

	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	availW, availH := sw*0.92, sh-g.cellH*6
	s := min(availW/float64(m.W), availH/float64(m.H))
	ox := (sw - float64(m.W)*s) / 2
	oy := g.cellH*2.5 + (availH-float64(m.H)*s)/2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(ox, oy)
	op.Filter = ebiten.FilterNearest
	dst.DrawImage(img, op)

	// marcadores ficam com tamanho mínimo pra dar pra ver em mapa grande
	dot := func(p world.Pos, c color.RGBA, size float64) {
		size = max(size, s)
		cx, cy := ox+(float64(p.X)+0.5)*s, oy+(float64(p.Y)+0.5)*s
		g.box(dst, cx-size/2, cy-size/2, size, size, c, 1)
	}
	for _, mo := range g.run.Monsters() {
		dot(mo.Pos, colMonster, 3)
	}
	if o := g.run.Objective(); o.HasTarget && (g.tick/15)%2 == 0 {
		dot(o.Target, colPortal, 9)
	}
	if (g.tick/10)%3 != 0 {
		dot(g.run.World.Player, colPlayer, 8)
	}

	title := "MAPA · " + g.eraTag()
	if g.run.InReflog() {
		title = "MAPA · REFLOG"
	}
	g.centered(dst, g.cellH, title, colOrigin)
	g.drawLegend(dst, sh-g.cellH*2.5, []legendItem{
		{colPlayer, "você"}, {colPortal, "alvo"},
		{colMonster, fmt.Sprintf("bugs (%d)", len(g.run.Monsters()))},
		{mmFile, "arquivos"}, {mmDir, "pastas"},
	})
	g.centered(dst, sh-g.cellH*1.5, "m ou esc fechar", colHUD)
}

type legendItem struct {
	c     color.RGBA
	label string
}

func (g *Game) drawLegend(dst *ebiten.Image, y float64, items []legendItem) {
	gap := g.cellW * 3
	total := 0.0
	for _, it := range items {
		total += g.adv("■ "+it.label) + gap
	}
	x := (float64(dst.Bounds().Dx()) - total + gap) / 2
	for _, it := range items {
		g.print(dst, x, y, "■", it.c)
		g.print(dst, x+g.adv("■ "), y, it.label, colHUD)
		x += g.adv("■ "+it.label) + gap
	}
}
