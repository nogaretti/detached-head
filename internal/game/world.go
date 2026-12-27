package game

import (
	"math"
	"math/rand/v2"
	"path"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/world"
)

// tipo de chão/parede de cada tile do mapa atual, calculado uma vez por mapa
type kindCache struct {
	src   *world.Map
	kinds []art.Kind
	exts  []string // linguagem de cada tile, pra pintar o chão
}

func (g *Game) kinds() ([]art.Kind, []string) {
	m := g.run.World.Map
	if g.kc.src == m {
		return g.kc.kinds, g.kc.exts
	}
	base := art.KindCorridor
	switch {
	case g.run.InReflog():
		base = art.KindReflog
	case g.run.InFile():
		base = art.KindFile
	}
	ks := make([]art.Kind, m.W*m.H)
	exts := make([]string, m.W*m.H)
	fileExt := ""
	if base == art.KindFile {
		fileExt = strings.ToLower(path.Ext(g.run.File()))
	}
	for i := range ks {
		ks[i], exts[i] = base, fileExt
	}
	if base == art.KindCorridor {
		for _, r := range g.run.Level().Rooms {
			k, ext := art.KindRoom, strings.ToLower(path.Ext(r.Path))
			if r.Dir {
				k, ext = art.KindDir, ""
			}
			for y := r.Rect.Y; y < r.Rect.Y+r.Rect.H; y++ {
				for x := r.Rect.X; x < r.Rect.X+r.Rect.W; x++ {
					ks[y*m.W+x], exts[y*m.W+x] = k, ext
				}
			}
		}
		// parede pega o tipo do chão do lado (sala ganha parede de código mais colorida)
		for y := range m.H {
			for x := range m.W {
				if m.At(world.Pos{X: x, Y: y}) != world.Wall {
					continue
				}
				best, ext := art.KindCorridor, ""
				for _, d := range []world.Pos{world.Up, world.Down, world.Left, world.Right, {X: 1, Y: 1}, {X: -1, Y: -1}, {X: 1, Y: -1}, {X: -1, Y: 1}} {
					n := world.Pos{X: x + d.X, Y: y + d.Y}
					if m.In(n) && m.At(n) != world.Wall && m.At(n) != world.Void && ks[n.Y*m.W+n.X] != art.KindCorridor {
						best, ext = ks[n.Y*m.W+n.X], exts[n.Y*m.W+n.X]
					}
				}
				ks[y*m.W+x], exts[y*m.W+x] = best, ext
			}
		}
	}
	g.kc = kindCache{src: m, kinds: ks, exts: exts}
	return ks, exts
}

func isOpen(t world.Tile) bool { return t != world.Wall && t != world.Void }

var (
	colRim    = hex(0x34384f)
	colShadow = hex(0x05060a)
)

// parede em 3/4: se tem chão embaixo mostra a face (com código), senão só o topo.
// Pilar solto dentro de arquivo vira um rack de servidor.
func (g *Game) drawWall(dst *ebiten.Image, p world.Pos, px, py float64, k art.Kind, ext string) {
	m := g.run.World.Map
	seed := tileSeed(p.X, p.Y)
	up, down := m.At(p.Add(world.Up)), m.At(p.Add(world.Down))
	left, right := m.At(p.Add(world.Left)), m.At(p.Add(world.Right))
	z := g.zoom
	if k == art.KindFile && isOpen(up) && isOpen(down) && isOpen(left) && isOpen(right) {
		g.drawSprite(dst, g.art.Floor(k, ext, seed), px, py, z, nil)
		g.drawSprite(dst, g.art.Rack(seed, g.tick), px, py, z, nil)
		return
	}
	if isOpen(down) {
		g.drawSprite(dst, g.art.WallFace(k, ext, seed), px, py, z, nil)
		if prop := g.art.Prop(k, seed, g.tick); prop != nil {
			g.drawSprite(dst, prop, px, py, z, nil)
		}
	} else {
		g.drawSprite(dst, g.art.WallTop(k, seed), px, py, z, nil)
	}
	t := g.tile()
	if isOpen(up) {
		g.box(dst, px, py, t, z, colRim, 1)
	}
	if isOpen(left) {
		g.box(dst, px, py, z, t, colRim, 1)
	}
	if isOpen(right) {
		g.box(dst, px+t-z, py, z, t, colRim, 1)
	}
}

// sombra que a parede joga no chão logo abaixo e do lado
func (g *Game) drawShade(dst *ebiten.Image, p world.Pos, px, py float64) {
	m := g.run.World.Map
	t, z := g.tile(), g.zoom
	if m.At(p.Add(world.Up)) == world.Wall {
		g.box(dst, px, py, t, 2*z, colShadow, 0.45)
		g.box(dst, px, py+2*z, t, z, colShadow, 0.2)
	}
	if m.At(p.Add(world.Left)) == world.Wall {
		g.box(dst, px, py, z, t, colShadow, 0.25)
	}
}

// quantas eras pra trás do HEAD o jogador tá (chão mais rachado no passado)
func (g *Game) age() int {
	if g.run.InReflog() {
		return 0
	}
	return len(g.run.Levels) - 1 - g.run.Era
}

func tileSeed(x, y int) uint32 {
	return uint32(x)*73856093 ^ uint32(y)*19349663
}

func (g *Game) tile() float64 { return art.TileSize * g.zoom }

// a câmera desliza até o jogador; quando o mapa muda (viagem, porta) ela pula direto
func (g *Game) updateCamera() {
	t := g.tile()
	fx, fy := g.pl.pos()
	tx, ty := fx*t, fy*t
	// mapa pequeno (cofre) que cabe inteiro entre o painel do objetivo e as dicas fica parado nesse meio
	top, bottom := g.cellH*2, g.viewH-g.cellH*5
	if m := g.run.World.Map; g.viewW > 0 && float64(m.W)*t < g.viewW*0.9 && float64(m.H)*t < bottom-top {
		mid := (top + bottom) / 2
		tx, ty = float64(m.W-1)*t/2, float64(m.H-1)*t/2-(mid-g.viewH/2)
	}
	if g.camMap != g.run.World.Map || math.Abs(tx-g.camX) > t*10 || math.Abs(ty-g.camY) > t*10 {
		g.camX, g.camY, g.camMap = tx, ty, g.run.World.Map
		return
	}
	g.camX += (tx - g.camX) * 0.3
	g.camY += (ty - g.camY) * 0.3
}

func (g *Game) drawSprite(dst *ebiten.Image, img *ebiten.Image, px, py float64, scale float64, tint *[4]float32) {
	g.drawSpriteFlip(dst, img, px, py, scale, tint, false)
}

// flip espelha na horizontal (o boneco andando pra esquerda)
func (g *Game) drawSpriteFlip(dst *ebiten.Image, img *ebiten.Image, px, py float64, scale float64, tint *[4]float32, flip bool) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(img.Bounds().Dx())*scale, 0)
	}
	op.GeoM.Translate(math.Round(px), math.Round(py))
	if tint != nil {
		op.ColorScale.Scale(tint[0], tint[1], tint[2], tint[3])
	}
	dst.DrawImage(img, op)
}

// respiração: cada coisa sobe 1 pixel de tempos em tempos, fora de sincronia com as outras
func (g *Game) bob(seed int) float64 {
	if (g.tick/24+seed)%2 == 0 {
		return -g.zoom
	}
	return 0
}

func (g *Game) drawWorld(dst *ebiten.Image, sw, sh float64) {
	m := g.run.World.Map
	t := g.tile()
	g.viewW, g.viewH = sw, sh
	ks, exts := g.kinds()
	age := g.age()
	ox := math.Round(sw/2 - g.camX - t/2)
	oy := math.Round(sh/2 - g.camY - t/2)
	screen := func(p world.Pos) (float64, float64) { return ox + float64(p.X)*t, oy + float64(p.Y)*t }

	x0, y0 := int(math.Floor(-ox/t))-1, int(math.Floor(-oy/t))-1
	x1, y1 := x0+int(sw/t)+3, y0+int(sh/t)+3
	corruption := g.run.Corruption()
	glitch := float64(g.flash) / flashFrames * 0.35

	for y := max(0, y0); y < min(m.H, y1); y++ {
		for x := max(0, x0); x < min(m.W, x1); x++ {
			p := world.Pos{X: x, Y: y}
			tl := m.At(p)
			if tl == world.Void {
				continue
			}
			px, py := screen(p)
			k, ext := ks[y*m.W+x], exts[y*m.W+x]
			seed := tileSeed(x, y)
			if tl == world.Wall {
				g.drawWall(dst, p, px, py, k, ext)
				continue
			}
			g.drawSprite(dst, g.art.Floor(k, ext, seed), px, py, g.zoom, nil)
			if tl == world.Floor {
				if d := g.art.Decal(k, seed, age); d != nil {
					g.drawSprite(dst, d, px, py, g.zoom, nil)
				}
			}
			g.drawShade(dst, p, px, py)
			switch tl {
			case world.StairsDown:
				g.drawSprite(dst, g.art.StairsDown, px, py, g.zoom, nil)
			case world.StairsUp:
				g.drawSprite(dst, g.art.StairsUp, px, py, g.zoom, nil)
			case world.Portal:
				g.drawSprite(dst, g.art.Portal[(g.tick/12)%2], px, py, g.zoom, nil)
			case world.VaultDoor:
				g.drawSprite(dst, g.art.VaultDoor, px, py, g.zoom, nil)
			case world.Gate:
				g.drawSprite(dst, g.art.Gate[(g.tick/8)%2], px, py, g.zoom, nil)
			}
			if corruption > 0 && tl == world.Floor && corrupted(p, g.tick, corruption) {
				g.drawSprite(dst, g.art.Corrupt, px, py, g.zoom, nil)
			}
			if glitch > 0 && rand.Float64() < glitch {
				g.drawSprite(dst, g.art.Corrupt, px+float64(rand.IntN(5)-2)*g.zoom, py, g.zoom, nil)
			}
		}
	}

	g.drawPlates(dst, ox, oy, sw, sh)
	g.drawVault(dst, ox, oy)

	// itens e monstros por cima do chão
	if r := g.run; r.Returning && !r.InFile() && r.Era == len(r.Levels)-1 && !r.Won {
		px, py := screen(r.Levels[r.Era].Start)
		g.drawSprite(dst, g.art.Origin, px, py+g.bob(3), g.zoom, nil)
	}
	if g.run.OriginVisible() && !g.run.Returning {
		px, py := screen(g.run.Origin)
		g.drawSprite(dst, g.art.Origin, px, py+g.bob(3), g.zoom, nil)
	}
	for _, h := range g.run.Hotfixes() {
		px, py := screen(h)
		g.drawSprite(dst, g.art.Hotfix, px, py+g.bob(h.X), g.zoom, nil)
	}
	if k, ok := g.run.KeyPos(); ok {
		px, py := screen(k)
		g.drawSprite(dst, g.art.Hash, px, py+g.bob(1)*2, g.zoom, nil)
	}
	at := func(mv *mover) (float64, float64) {
		fx, fy := mv.pos()
		return ox + fx*t, oy + fy*t
	}
	for _, mo := range g.run.Monsters() {
		px, py := at(g.moverOf(mo))
		g.drawMonster(dst, mo, px, py)
	}

	if g.run.Trait() == run.TraitNight && !g.run.InReflog() && g.run.Vault() == nil && g.scene != sceneCut {
		g.drawNight(dst, ox, oy, x0, y0, x1, y1)
	}
	g.drawGhost(dst, ox, oy)
	px, py := at(&g.pl)
	if g.run.Won {
		g.drawSprite(dst, g.art.Glitch, px+float64(rand.IntN(3)-1)*g.zoom, py, g.zoom, nil)
	} else {
		lift := g.pl.hop() * g.zoom
		if !g.pl.moving() {
			lift = g.bob(0)
		}
		g.drawSpriteFlip(dst, g.art.Player[g.pl.view][g.pl.frame()], px, py+lift, g.zoom, nil, g.pl.flip)
	}
	g.drawCompanion(dst, ox, oy)
	g.drawParticles(dst, ox, oy)
}

const (
	nightClear = 3.5 // até onde dá pra ver bem, em tiles
	nightEdge  = 7.0 // daqui pra frente é só breu
)

// de madrugada só o que tá perto de você aparece, com a luz tremendo um pouco
func (g *Game) drawNight(dst *ebiten.Image, ox, oy float64, x0, y0, x1, y1 int) {
	t := g.tile()
	fx, fy := g.pl.pos()
	edge := nightEdge + 0.15*math.Sin(float64(g.tick)/13)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			k := (math.Hypot(float64(x)-fx, float64(y)-fy) - nightClear) / (edge - nightClear)
			if k <= 0 {
				continue
			}
			g.box(dst, ox+float64(x)*t, oy+float64(y)*t, t, t, hex(0x030308), float32(min(0.93, k)))
		}
	}
}

func (g *Game) monsterSprite(mo *run.Monster) *ebiten.Image {
	mv := g.moverOf(mo)
	switch {
	case mo.Conflict:
		return g.art.Block
	case mo.Glitch:
		return g.art.Glitch
	case mo.Warning:
		return g.art.Warning
	case mo.Boss():
		return g.art.Mirror[mv.view][mv.frame()]
	}
	return g.art.Bug(mo.ID, unicode.IsUpper(mo.Glyph), mv.moving())
}

func (g *Game) drawMonster(dst *ebiten.Image, mo *run.Monster, px, py float64) {
	img := g.monsterSprite(mo)
	mv := g.moverOf(mo)
	var tint *[4]float32
	switch {
	case mo.Glitch:
		px += float64(rand.IntN(3)-1) * g.zoom
	case mo.HP*2 < mo.MaxHP && (g.tick/10)%2 == 0:
		tint = &[4]float32{1, 0.5, 0.5, 1} // machucado pisca avermelhado
	}
	lift := mv.hop() * g.zoom
	if !mv.moving() {
		lift = g.bob(mo.Pos.X + mo.Pos.Y)
	}
	g.drawSpriteFlip(dst, img, px, py+lift, g.zoom, tint, mv.flip && mo.Boss())
}

// as placas com o nome das salas ficam na parede de cima
func (g *Game) drawPlates(dst *ebiten.Image, ox, oy, sw, sh float64) {
	t := g.tile()
	m := g.run.World.Map
	lvl := g.run.Level()
	for _, r := range lvl.Rooms {
		top := dungeon.Rect{X: r.Rect.X - 1, Y: r.Rect.Y - 1, W: r.Rect.W + 2, H: 1}
		px, py := ox+float64(top.X)*t, oy+float64(top.Y)*t
		if px > sw || py > sh || px+float64(top.W+6)*t < 0 || py+t < 0 {
			continue
		}
		start, n := plateSpot(m, top, top.W+4)
		if n == 0 {
			continue
		}
		maxW := float64(n) * t
		label := roomName(r)
		if side := g.run.SideOf(r.Path); side != "" && !r.Dir {
			label = side + ": " + label
		}
		name := fit(g, label, maxW-g.cellW)
		w := g.adv(name) + g.cellW
		x := ox + float64(start)*t
		y := py + (t-g.cellH)/2
		g.box(dst, x, y, w, g.cellH, colBackground, 0.85)
		g.print(dst, x+g.cellW/2, y, name, g.plateColor(r))
	}

	for _, n := range lvl.Notes {
		x, y := ox+float64(n.Pos.X)*t, oy+float64(n.Pos.Y)*t+(t-g.cellH)/2
		g.print(dst, x, y, path.Base(n.Text), colEcho)
	}
}

// corta o texto com … até caber em maxW pixels
func fit(g *Game, s string, maxW float64) string {
	if g.adv(s) <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && g.adv(string(r)+"…") > maxW {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
