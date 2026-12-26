package world

var (
	Up    = Pos{0, -1}
	Down  = Pos{0, 1}
	Left  = Pos{-1, 0}
	Right = Pos{1, 0}
)

type World struct {
	Map    *Map
	Player Pos
	Turn   int
}

// Move tenta andar o jogador. Só gasta o turno se conseguiu andar.
func (w *World) Move(d Pos) bool {
	next := w.Player.Add(d)
	if !w.Map.Walkable(next) {
		return false
	}
	w.Player = next
	w.Turn++
	return true
}
