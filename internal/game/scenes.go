package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

type scene int

const (
	sceneTitle scene = iota
	sceneHelp
	scenePlay
	scenePause
)

var logo = []string{
	` ___  ___ _____ _   ___ _  _ ___ ___    _  _ ___   _   ___  `,
	`|   \| __|_   _/_\ / __| || | __|   \  | || | __| /_\ |   \ `,
	`| |) | _|  | |/ _ \ (__| __ | _|| |) | | __ | _| / _ \| |) |`,
	`|___/|___| |_/_/ \_\___|_||_|___|___/  |_||_|___/_/ \_\___/ `,
}

func titleMenu() menu {
	return menu{items: withQuit([]menuItem{
		{"novo", "novo jogo", "começar no HEAD"},
		{"ajuda", "como jogar", "objetivo e controles"},
	})}
}

func pauseMenu() menu {
	return menu{items: withQuit([]menuItem{
		{"continuar", "continuar", ""},
		{"ajuda", "como jogar", ""},
		{"recomecar", "recomeçar", "nova partida no mesmo repo"},
		{"som", soundLabel(false), ""},
		{"titulo", "voltar ao título", ""},
	})}
}

func soundLabel(muted bool) string {
	if muted {
		return "som: desligado"
	}
	return "som: ligado"
}

func (g *Game) centered(dst *ebiten.Image, y float64, s string, c color.Color) {
	sw := float64(dst.Bounds().Dx())
	g.print(dst, (sw-g.adv(s))/2, y, s, c)
}

func (g *Game) drawTitle(dst *ebiten.Image) {
	dst.Fill(colBackground)
	g.drawGraph(dst)
	sh := float64(dst.Bounds().Dy())
	sw := float64(dst.Bounds().Dx())

	block := math.Floor(sw / 52)
	y := sh * 0.12
	y += g.drawLogo(dst, "DETACHED", y, block) + block*2
	y += g.drawLogo(dst, "HEAD", y, block*1.4) + g.cellH*1.5

	g.centered(dst, y, "um roguelike dentro do histórico do git", colHUDAccent)
	y += g.cellH * 2.2

	// cartão do repo
	first, last := g.levels[0].Era, g.levels[len(g.levels)-1].Era
	info := ""
	if first.Hash != "" {
		info = fmt.Sprintf("%d eras · %s → %s", len(g.levels), first.When.Format("02/01/2006"), last.When.Format("02/01/2006"))
	}
	cw := max(g.adv(info), g.adv("repo: "+g.repoName)) + g.cellW*4
	g.panel(dst, (sw-cw)/2, y-g.ui*3, cw, g.cellH*2+g.ui*8, colLabel)
	g.centered(dst, y+g.ui, "repo: "+g.repoName, colLabel)
	g.centered(dst, y+g.ui+g.cellH, info, colHUD)
	y += g.cellH*3 + g.ui*6

	g.drawMenu(dst, &g.titleMenu, y)
	g.drawKeysHint(dst, sh-g.cellH*2, [][2]string{{"↑↓", "escolher"}, {"ENTER", "confirmar"}})
}

// linha de teclas desenhadas no rodapé
func (g *Game) drawKeysHint(dst *ebiten.Image, y float64, keys [][2]string) {
	total := 0.0
	for _, k := range keys {
		total += g.adv(k[0]) + 4*g.ui + g.cellW + g.adv(k[1]) + g.cellW*3
	}
	x := (float64(dst.Bounds().Dx()) - total) / 2
	for _, k := range keys {
		x += g.keycap(dst, x, y, k[0]) + g.cellW
		g.print(dst, x, y, k[1], colHUD)
		x += g.adv(k[1]) + g.cellW*3
	}
}

var helpText = []textLine{
	{"OBJETIVO", colOrigin},
	{"você começa no HEAD, o presente do repositório.", colHUDAccent},
	{"desça pelo histórico, era por era, até o primeiro commit.", colHUDAccent},
	{"lá, a origem ◊ está escondida dentro do maior arquivo.", colHUDAccent},
	{"", nil},
	{"O MAPA", colOrigin},
	{"pastas são praças (roxo), arquivos são salas (azul).", colHUD},
	{"quanto mais linhas o arquivo tem, maior a sala.", colHUD},
	{"o > no meio da sala é a porta: enter entra no arquivo.", colHUD},
	{"dentro, cada câmara é uma função. o bug mora na maior.", colHUD},
	{"letras vermelhas são bugs: g é um bug de .go, M um .md enorme.", colHUD},
	{"", nil},
	{"VIAGEM NO TEMPO", colOrigin},
	{"pra voltar uma era (,) você precisa do hash do commit anterior ¤.", colHUD},
	{"ele tá dentro de um dos arquivos que mudaram: as placas amarelas.", colHUD},
	{"dá pra viajar de dentro de um arquivo: você aparece na versão antiga dele.", colHUD},
	{"avançar pro futuro (.) é sempre livre.", colHUD},
	{"você chega na mesma posição. se ali não existia nada naquela época,", colHUD},
	{"você cai no REFLOG: ache o portal Ω pra sair.", colHUD},
	{"", nil},
	{"PARADOXOS", colOrigin},
	{"matar um bug no passado apaga ele do futuro, mas cria um paradoxo.", colHUD},
	{"paradoxos viram glitches Ж nas eras seguintes. escolha bem.", colHUD},
	{"", nil},
	{"BATALHA", colOrigin},
	{"esbarrar num bug abre a batalha. a intenção dele aparece antes da sua vez.", colHUD},
	{"git blame, revert, --force e stash gastam foco ●. stash poupa o bug.", colHUD},
	{"corrigir bugs dá xp: estagiário -> júnior -> pleno -> sênior -> staff.", colHUD},
	{"o stash não dá xp. poupar o passado tem um preço.", colHUD},
	{"", nil},
	{"CONTROLES", colOrigin},
	{"hjkl/setas/wasd andar · yubn diagonais · esbarrar luta", colHUD},
	{"t anda sozinho até o objetivo · z descansa · + é um hotfix (cura)", colHUD},
	{"enter usa escada · espaço espera · m mapa · esc pausa", colHUD},
}

func (g *Game) drawHelp(dst *ebiten.Image) {
	dst.Fill(colBackground)
	sh := float64(dst.Bounds().Dy())
	y := max(g.cellH, sh/2-float64(len(helpText)+2)*g.cellH/2)

	widest := 0.0
	for _, l := range helpText {
		widest = max(widest, g.adv(l.s))
	}
	x := max(g.cellW, (float64(dst.Bounds().Dx())-widest)/2)

	for _, l := range helpText {
		if l.s != "" {
			s := l.s
			if l.c == colOrigin {
				s = strings.ToUpper(s)
			}
			g.print(dst, x, y, s, l.c)
		}
		y += g.cellH
	}
	g.centered(dst, sh-g.cellH*2, "esc/enter voltar", colHUD)
}

func (g *Game) drawPause(dst *ebiten.Image) {
	g.tint(dst, colBackground, 0.8)
	sh := float64(dst.Bounds().Dy())
	y := sh/2 - g.cellH*6
	g.printScaled(dst, (float64(dst.Bounds().Dx())-g.advScaled("PAUSA", 2))/2, y, "PAUSA", colOrigin, 2)
	g.drawMenu(dst, &g.pauseMenu, y+g.cellH*3)
}
