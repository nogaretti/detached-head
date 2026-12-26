package dungeon

// limites de uma sala de arquivo, pra caber no slot com parede em volta
const (
	MinRoomW, MinRoomH = 3, 3
	MaxRoomW, MaxRoomH = slotW - 4, slotH - 3
)

// RoomSize decide o tamanho da sala de um arquivo pelo número de linhas.
func RoomSize(lines int) (w, h int) {
	// TODO(marco)
	return 5, 3
}

// Ignored diz se um arquivo fica fora da masmorra.
func Ignored(path string) bool {
	// TODO(marco)
	return false
}

func clampSize(w, h int) (int, int) {
	return min(max(w, MinRoomW), MaxRoomW), min(max(h, MinRoomH), MaxRoomH)
}
