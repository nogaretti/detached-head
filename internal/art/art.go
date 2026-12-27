package art

import (
	"image"
	"image/color"
	"math/rand/v2"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

const TileSize = 16

// Kind é o tipo de lugar, cada um tem chão e parede com cara própria.
type Kind int

const (
	KindRoom     Kind = iota // sala de arquivo no mapa da era
	KindCorridor             // corredor
	KindDir                  // praça de pasta
	KindFile                 // dentro de um arquivo
	KindReflog
	numKinds
)

const variants = 4

type Set struct {
	Player, Mirror                                        [numViews][numFrames]*ebiten.Image
	Warning, Glitch, Hash, Hotfix, Origin                 *ebiten.Image
	StairsDown, StairsUp                                  *ebiten.Image
	Portal                                                [2]*ebiten.Image
	Heart, Coffee, Foco, FocoEmpty                        *ebiten.Image
	Sword, Heavy, Heal, CorruptIcon, Mimic                *ebiten.Image
	Corrupt                                               *ebiten.Image
	VaultDoor, Block, BlockDone, Mark, TestFail, TestPass *ebiten.Image
	Gate                                                  [2]*ebiten.Image
	Orig                                                  [2]*ebiten.Image
	Pager, Monitor                                        *ebiten.Image

	tops    [numKinds][variants]*ebiten.Image
	tinted  map[tintKey]*ebiten.Image
	bugs    map[string]*ebiten.Image
	decals  map[Kind][]*ebiten.Image
	cracks  *ebiten.Image
	monitor [2]*ebiten.Image
	props   []*ebiten.Image
	rack    [2]*ebiten.Image
}

// chão e face de parede mudam de cor conforme a linguagem do arquivo
type tintKey struct {
	k    Kind
	ext  string
	v    int
	face bool
}

func draw(rows []string, swap map[rune]color.RGBA) *image.RGBA {
	h := len(rows)
	w := len([]rune(rows[0]))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y, row := range rows {
		for x, c := range []rune(row) {
			if c == '.' {
				continue
			}
			col, ok := swap[c]
			if !ok {
				col = Palette[c]
			}
			img.SetRGBA(x, y, col)
		}
	}
	return img
}

func sprite(rows []string, swap map[rune]color.RGBA) *ebiten.Image {
	return ebiten.NewImageFromImage(draw(rows, swap))
}

func Load() *Set {
	red := map[rune]color.RGBA{'t': Palette['r'], 'T': Palette['R'], 'b': Palette['R'], 'B': Palette['0'], 'y': Palette['6']}
	s := &Set{
		Warning:     sprite(warning, nil),
		Glitch:      sprite(glitch, nil),
		Hash:        sprite(hashCoin, nil),
		Hotfix:      sprite(hotfix, nil),
		Origin:      sprite(origin, nil),
		StairsDown:  sprite(stairsDown, nil),
		StairsUp:    sprite(stairsUp, nil),
		Portal:      [2]*ebiten.Image{sprite(portalA, nil), sprite(portalB, nil)},
		Heart:       sprite(iconHeart, nil),
		Coffee:      sprite(iconCoffee, nil),
		Foco:        sprite(iconFoco, nil),
		FocoEmpty:   sprite(iconFocoEmpty, nil),
		Sword:       sprite(iconSword, nil),
		Heavy:       sprite(iconHeavy, nil),
		Heal:        sprite(iconHeal, nil),
		CorruptIcon: sprite(iconCorrupt, nil),
		Mimic:       sprite(iconMimic, nil),
		Corrupt:     ebiten.NewImageFromImage(corrupt()),
		bugs:        map[string]*ebiten.Image{},
		VaultDoor:   sprite(vaultDoor, nil),
		Block:       sprite(conflictBlock, nil),
		BlockDone:   sprite(conflictBlock, map[rune]color.RGBA{'r': Palette['t'], 'R': Palette['T'], 'g': Palette['t'], 'G': Palette['T']}),
		Mark:        sprite(mergeMark, nil),
		TestFail:    sprite(testFail, nil),
		TestPass:    sprite(testPass, nil),
		Orig:        [2]*ebiten.Image{sprite(orig[0], nil), sprite(orig[1], nil)},
		Pager:       sprite(pager, nil),
		Monitor:     sprite(propMonitor[1], nil),
		Gate:        [2]*ebiten.Image{sprite(gateBars, nil), sprite(gateBars, map[rune]color.RGBA{'r': Palette['m'], 'R': Palette['M']})},
	}
	for v, frames := range playerFrames() {
		for f, rows := range frames {
			s.Player[v][f] = sprite(rows, nil)
			s.Mirror[v][f] = sprite(rows, red)
		}
	}
	for k := range numKinds {
		for v := range variants {
			s.tops[k][v] = ebiten.NewImageFromImage(wallTop(k, v))
		}
	}
	s.tinted = map[tintKey]*ebiten.Image{}
	paper, cable, mug, floppy, note := sprite(decalPaper, nil), sprite(decalCable, nil), sprite(decalMug, nil), sprite(decalFloppy, nil), sprite(decalNote, nil)
	s.cracks = sprite(decalCrack, nil)
	s.decals = map[Kind][]*ebiten.Image{
		KindRoom:     {paper, cable, mug, floppy, note},
		KindFile:     {paper, cable, mug, note},
		KindCorridor: {cable, s.cracks},
		KindDir:      {paper, note, floppy},
		KindReflog:   {sprite(decalShard, nil), s.cracks},
	}
	s.monitor = [2]*ebiten.Image{sprite(propMonitor[0], nil), sprite(propMonitor[1], nil)}
	s.props = []*ebiten.Image{sprite(propVent, nil), sprite(propTodo, nil)}
	s.rack = [2]*ebiten.Image{sprite(rack[0], nil), sprite(rack[1], nil)}
	return s
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 0xff}
}

func spread(seed uint32) uint32 {
	seed ^= seed >> 16
	seed *= 0x45d9f3b
	seed ^= seed >> 16
	return seed
}

// Decal é um enfeite de chão pro tile (ou nil). age deixa o chão das eras antigas mais rachado.
func (s *Set) Decal(k Kind, seed uint32, age int) *ebiten.Image {
	h := spread(seed)
	if h%1000 < uint32(min(age*8, 60)) && k != KindReflog {
		return s.cracks
	}
	if h%100 >= 5 {
		return nil
	}
	list := s.decals[k]
	return list[(h/100)%uint32(len(list))]
}

// Mug é a caneca de café (pra cena da mesa)
func (s *Set) Mug() *ebiten.Image { return s.decals[KindRoom][2] }

// Prop é o que fica pendurado na face da parede (monitor piscando, ventilação, post-it), ou nil.
func (s *Set) Prop(k Kind, seed uint32, tick int) *ebiten.Image {
	if k == KindReflog || k == KindCorridor {
		return nil
	}
	h := spread(seed ^ 0x9e3779b9)
	switch {
	case h%100 < 4:
		return s.monitor[(tick/30)%2]
	case h%100 < 6:
		return s.props[(h/100)%uint32(len(s.props))]
	}
	return nil
}

// Rack é o pilar das câmaras, com os leds piscando fora de sincronia
func (s *Set) Rack(seed uint32, tick int) *ebiten.Image {
	return s.rack[(tick/20+int(seed%7))%2]
}

// Bug é o besouro pintado com a cor da linguagem do arquivo. step escolhe o quadro das perninhas.
func (s *Set) Bug(file string, big, step bool) *ebiten.Image {
	ext := strings.ToLower(path.Ext(file))
	key := ext
	if big {
		key += "!"
	}
	if step {
		key += "~"
	}
	if img, ok := s.bugs[key]; ok {
		return img
	}
	main, shade := LangColor(ext)
	rows := bug
	if big {
		rows = bugBig
	}
	if step {
		// as pernas do quadro de passo com a cabeça (e os chifres) do original
		rows = append(append([]string{}, rows[:9]...), bugStep[9:]...)
	}
	img := sprite(rows, map[rune]color.RGBA{'x': main, 'X': shade})
	s.bugs[key] = img
	return img
}

// Hero é o jogador parado de frente, pros menus e telas.
func (s *Set) Hero() *ebiten.Image { return s.Player[ViewDown][FrameIdle] }

// Floor é o chão; ext pinta com a cor da linguagem ("" deixa neutro)
func (s *Set) Floor(k Kind, ext string, seed uint32) *ebiten.Image {
	return s.tint(tintKey{k, ext, int(seed % variants), false})
}

// WallFace é a frente da parede, virada pro chão de baixo: é onde aparece o código
func (s *Set) WallFace(k Kind, ext string, seed uint32) *ebiten.Image {
	return s.tint(tintKey{k, ext, int(seed % variants), true})
}

// WallTop é o topo da parede (o que fica longe do chão)
func (s *Set) WallTop(k Kind, seed uint32) *ebiten.Image { return s.tops[k][seed%variants] }

func (s *Set) tint(key tintKey) *ebiten.Image {
	if img, ok := s.tinted[key]; ok {
		return img
	}
	var lang *color.RGBA
	if key.ext != "" {
		c, _ := LangColor(key.ext)
		lang = &c
	}
	var img *ebiten.Image
	if key.face {
		img = ebiten.NewImageFromImage(wallFace(key.k, key.v, lang))
	} else {
		img = ebiten.NewImageFromImage(floor(key.k, key.v, lang))
	}
	s.tinted[key] = img
	return img
}

type tileColors struct {
	base, grid, dot color.RGBA
}

var floorColors = [numKinds]tileColors{
	KindRoom:     {rgb(0x22253a), rgb(0x1a1c2c), rgb(0x30344a)},
	KindCorridor: {rgb(0x17192a), rgb(0x131522), rgb(0x262a40)},
	KindDir:      {rgb(0x281f3c), rgb(0x1e1730), rgb(0x46345f)},
	KindFile:     {rgb(0x1b2438), rgb(0x141b2b), rgb(0x2c3d5e)},
	KindReflog:   {rgb(0x1d1626), rgb(0x18121f), rgb(0x4a3563)},
}

// chão: grade de circuito com uns pontinhos
func floor(k Kind, v int, lang *color.RGBA) *image.RGBA {
	c := floorColors[k]
	if lang != nil {
		c = tileColors{mix(c.base, *lang, 0.10), mix(c.grid, *lang, 0.06), mix(c.dot, *lang, 0.35)}
	}
	rng := rand.New(rand.NewPCG(uint64(k)*31+uint64(v), 7))
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	for y := range TileSize {
		for x := range TileSize {
			col := c.base
			if (x == 0 || y == 0) && k != KindReflog {
				col = c.grid
			}
			img.SetRGBA(x, y, col)
		}
	}
	if k == KindCorridor {
		for x := 2; x < TileSize; x += 4 {
			img.SetRGBA(x, TileSize/2, c.dot)
			img.SetRGBA(x+1, TileSize/2, c.dot)
		}
	}
	for range 2 + v {
		img.SetRGBA(1+rng.IntN(TileSize-2), 1+rng.IntN(TileSize-2), c.dot)
	}
	return img
}

// cores dos "códigos" escritos nas paredes
var codeInk = [numKinds][]color.RGBA{
	KindRoom:     {rgb(0x3b568a), rgb(0x5d3f78), rgb(0x4a4f68), rgb(0x4a4f68), rgb(0x23826f)},
	KindCorridor: {rgb(0x30344a), rgb(0x3b4060)},
	KindDir:      {rgb(0x5d3f78), rgb(0x7a55a0), rgb(0x4a4f68)},
	KindFile:     {rgb(0x7f9cd8), rgb(0xc58fdb), rgb(0x8a90a8), rgb(0x4de1c1), rgb(0xf2a65a), rgb(0x8a90a8)},
	KindReflog:   {rgb(0x5d3f78), rgb(0x3a2a4f)},
}

var (
	capColor    = rgb(0x1c1e2c)
	capReflog   = rgb(0x231830)
	faceColor   = rgb(0x12131d)
	faceReflog  = rgb(0x1a1224)
	faceEdge    = rgb(0x2e3248)
	faceBottom  = rgb(0x07080c)
	capSpeckle  = rgb(0x232638)
	capSpeckleR = rgb(0x2c1f3b)
)

const capRows = 4

// topo da parede: liso, com uns pontinhos pra não ficar chapado
func wallTop(k Kind, v int) *image.RGBA {
	rng := rand.New(rand.NewPCG(uint64(k)*53+uint64(v), 5))
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	base, speck := capColor, capSpeckle
	if k == KindReflog {
		base, speck = capReflog, capSpeckleR
	}
	for y := range TileSize {
		for x := range TileSize {
			img.SetRGBA(x, y, base)
		}
	}
	for range 3 + v {
		img.SetRGBA(rng.IntN(TileSize), rng.IntN(TileSize), speck)
	}
	return img
}

// face da parede: a tampa em cima e embaixo um painel com "linhas de código" (tracinhos com indentação)
func wallFace(k Kind, v int, lang *color.RGBA) *image.RGBA {
	rng := rand.New(rand.NewPCG(uint64(k)*97+uint64(v), 13))
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	cap, face := capColor, faceColor
	if k == KindReflog {
		cap, face = capReflog, faceReflog
	}
	for y := range TileSize {
		for x := range TileSize {
			col := face
			switch {
			case y < capRows-1:
				col = cap
			case y == capRows-1:
				col = faceEdge
			case y == TileSize-1:
				col = faceBottom
			}
			img.SetRGBA(x, y, col)
		}
	}

	ink := codeInk[k]
	if lang != nil {
		ink = append([]color.RGBA{*lang, *lang, mix(*lang, face, 0.4)}, ink...)
	}
	if k == KindReflog {
		// no reflog a parede é granulada, sem código
		for range 12 {
			img.SetRGBA(rng.IntN(TileSize), capRows+rng.IntN(TileSize-capRows-1), ink[rng.IntN(len(ink))])
		}
		return img
	}
	for y := capRows + 2; y < TileSize-2; y += 3 {
		x := 1 + rng.IntN(4) // indentação
		for x < TileSize-1 {
			n := 1 + rng.IntN(4)
			col := ink[rng.IntN(len(ink))]
			for i := 0; i < n && x < TileSize-1; i++ {
				img.SetRGBA(x, y, col)
				x++
			}
			x += 1 + rng.IntN(2)
			if rng.IntN(4) == 0 {
				break
			}
		}
	}
	return img
}

// pixels de glitch por cima do chão corrompido
func corrupt() *image.RGBA {
	rng := rand.New(rand.NewPCG(99, 3))
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	for range 18 {
		x, y := rng.IntN(TileSize-3), rng.IntN(TileSize)
		col := Palette['m']
		if rng.IntN(3) == 0 {
			col = Palette['t']
		}
		for i := range 1 + rng.IntN(3) {
			img.SetRGBA(x+i, y, col)
		}
	}
	return img
}
