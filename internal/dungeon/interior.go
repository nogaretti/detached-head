package dungeon

import (
	"github.com/nogaretti/detached-head/internal/world"
)

const interiorCols = 4

// Interior gera o mapa de dentro de um arquivo. Cada seção vira uma câmara e elas
// ficam em zigue-zague, ligadas na ordem do arquivo: andar por ele é ler o código.
// A escada de saída fica na primeira câmara.
func Interior(file string, sections []Section) Level {
	if len(sections) == 0 {
		sections = []Section{{Name: "vazio", Start: 1, Lines: 1}}
	}
	rows := (len(sections) + interiorCols - 1) / interiorCols
	g := grid{
		w: interiorCols*slotW + 2,
		h: rows*slotH + 2,
	}
	m := world.NewMap(g.w, g.h)
	lvl := Level{Map: m}

	var prev world.Pos
	for i, sec := range sections {
		row, col := i/interiorCols, i%interiorCols
		if row%2 == 1 {
			col = interiorCols - 1 - col
		}
		w, h := clampSize(RoomSize(sec.Lines * 3)) // função é menor que arquivo, então aumenta um pouco
		r := g.rect(slot{col, row}, w, h, hash(file+"#"+sec.Name))
		carve(m, r)
		if hash(file+"#pilar#"+sec.Name)%3 != 0 {
			pillars(m, r)
		}
		lvl.Rooms = append(lvl.Rooms, Room{Path: file, Label: sec.Name, Start: sec.Start, Lines: sec.Lines, Rect: r})

		c := r.Center()
		if i > 0 {
			corridor(m, prev, c, row%2 == 0)
		}
		prev = c
	}

	addWalls(m)
	first := lvl.Rooms[0].Rect
	lvl.Stairs = world.Pos{X: first.X, Y: first.Y + first.H/2}
	m.Set(lvl.Stairs, world.StairsUp)
	lvl.Start = first.Center()
	if lvl.Start == lvl.Stairs {
		lvl.Start = lvl.Stairs.Add(world.Right)
	}
	return lvl
}

// pilares soltos (viram racks de servidor no desenho) em duas fileiras, longe do centro
// e das bordas, então nunca fecham caminho nem caem em cima de nada que é posto na câmara
func pillars(m *world.Map, r Rect) {
	if r.W < 7 || r.H < 5 {
		return
	}
	c := r.Center()
	for _, y := range []int{r.Y + 1, r.Y + r.H - 2} {
		for x := r.X + 2; x <= r.X+r.W-3; x += 3 {
			if x != c.X && y != c.Y {
				m.Set(world.Pos{X: x, Y: y}, world.Wall)
			}
		}
	}
}
