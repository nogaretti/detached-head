package dungeon

import (
	"math"
	"path"
	"strings"
)

// limites de uma sala de arquivo, pra caber no slot com parede em volta
const (
	MinRoomW, MinRoomH = 3, 3
	MaxRoomW, MaxRoomH = slotW - 4, slotH - 3
)

// RoomSize decide o tamanho da sala de um arquivo pelo número de linhas.
// Cresce em log: a diferença entre 10 e 100 linhas aparece bem mais que entre 3000 e 5000.
// A largura cresce mais que a altura porque a célula da tela é quase 2x mais alta que larga.
func RoomSize(lines int) (w, h int) {
	s := math.Log2(1 + float64(lines)/8)
	return clampSize(3+int(1.5*s), 3+int(0.6*s))
}

var ignoredNames = map[string]bool{
	"go.sum": true, "package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true,
	"Cargo.lock": true, "poetry.lock": true, "composer.lock": true, "flake.lock": true,
	".DS_Store": true,
}

var ignoredExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".ico": true, ".webp": true, ".svg": true,
	".ttf": true, ".otf": true, ".woff": true, ".woff2": true,
	".zip": true, ".tar": true, ".gz": true, ".pdf": true,
}

var ignoredDirs = []string{"node_modules/", "vendor/", "dist/", ".git/"}

// Ignored diz se um arquivo fica fora da masmorra: lockfiles, assets binários e dependências.
func Ignored(p string) bool {
	if ignoredNames[path.Base(p)] || ignoredExts[strings.ToLower(path.Ext(p))] {
		return true
	}
	for _, d := range ignoredDirs {
		if strings.HasPrefix(p, d) || strings.Contains(p, "/"+d) {
			return true
		}
	}
	return false
}

func clampSize(w, h int) (int, int) {
	return min(max(w, MinRoomW), MaxRoomW), min(max(h, MinRoomH), MaxRoomH)
}

// IsCode diz se o jogo sabe ler as funções desse arquivo (tem regra em sections.go).
func IsCode(p string) bool {
	_, ok := sectionRules[strings.ToLower(path.Ext(p))]
	return ok
}
