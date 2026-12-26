// Package art tem toda a arte do jogo: a paleta e os sprites desenhados pixel a pixel aqui no código.
package art

import "image/color"

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// Paleta do jogo. Cada letra dos desenhos é uma cor; '.' é transparente.
var Palette = map[rune]color.RGBA{
	'0': rgb(0x0b0c11), // contorno
	'1': rgb(0x161821),
	'2': rgb(0x22253a),
	'3': rgb(0x30344a),
	'4': rgb(0x4a4f68),
	'5': rgb(0x8a90a8),
	'6': rgb(0xe8e9f0), // branco
	't': rgb(0x4de1c1), // verde-água (tempo)
	'T': rgb(0x23826f),
	'y': rgb(0xf2c14e), // dourado (objetivo)
	'Y': rgb(0xa97b22),
	'r': rgb(0xe5636f), // vermelho (bug)
	'R': rgb(0x8f3a46),
	'p': rgb(0xc58fdb), // roxo (pasta, reflog)
	'P': rgb(0x5d3f78),
	'b': rgb(0x7f9cd8), // azul
	'B': rgb(0x3b568a),
	'g': rgb(0x8fd18f), // verde (vida)
	'G': rgb(0x3f7a4a),
	'o': rgb(0xf2a65a), // laranja (warning)
	'O': rgb(0xa8612a),
	'm': rgb(0xff5fd2), // magenta (glitch)
	'M': rgb(0x8a2f78),
	'x': rgb(0xff00ff), // cor principal trocável (bugs por linguagem)
	'X': rgb(0x880088), // sombra trocável
}

// cor de cada linguagem: o besouro do bug usa essas cores no lugar de x/X
var langColors = map[string][2]uint32{
	".go":   {0x4de1c1, 0x23826f},
	".js":   {0xf2d24e, 0x9c8420},
	".ts":   {0x5aa7f2, 0x2d5f99},
	".py":   {0x6f9be8, 0xd8b43a},
	".md":   {0xd8dbe6, 0x6f7590},
	".c":    {0xa3a9c2, 0x555b75},
	".h":    {0xa3a9c2, 0x555b75},
	".cpp":  {0x8aa0e0, 0x404f88},
	".rs":   {0xe08a5a, 0x8a4a2a},
	".sh":   {0x8fd18f, 0x3f7a4a},
	".qml":  {0x7ce08a, 0x2f7a3e},
	".lua":  {0x6b6bf0, 0x33338a},
	".json": {0xd0a060, 0x7a5a2a},
	".css":  {0xb57ee8, 0x5d3f78},
}

// LangColor devolve as cores do bug pra uma extensão (rosa pra quem não tá na lista).
func LangColor(ext string) (main, shade color.RGBA) {
	c, ok := langColors[ext]
	if !ok {
		c = [2]uint32{0xe5636f, 0x8f3a46}
	}
	return rgb(c[0]), rgb(c[1])
}
