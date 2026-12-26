package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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
	return menu{items: []menuItem{
		{"novo jogo", "comecar no HEAD"},
		{"como jogar", "objetivo e controles"},
		{"sair", ""},
	}}
}

func pauseMenu() menu {
	return menu{items: []menuItem{
		{"continuar", ""},
		{"como jogar", ""},
		{"recomecar", "nova partida no mesmo repo"},
		{"voltar ao titulo", ""},
		{"sair", ""},
	}}
}

func (g *Game) centered(dst *ebiten.Image, y float64, s string, c color.Color) {
	sw := float64(dst.Bounds().Dx())
	g.print(dst, (sw-text.Advance(s, g.face))/2, y, s, c)
}

func (g *Game) drawTitle(dst *ebiten.Image) {
	dst.Fill(colBackground)
	sh := float64(dst.Bounds().Dy())
	sw := float64(dst.Bounds().Dx())
	y := sh*0.22 - g.cellH*2

	// o logo tremendo de vez em quando, tipo glitch
	jitter := 0.0
	if g.tick%150 < 6 {
		jitter = g.cellW * float64(g.tick%3-1)
	}
	if text.Advance(logo[0], g.face) < sw-g.cellW*2 {
		for i, l := range logo {
			c := colPortal
			if i%2 == 1 {
				c = colGlitch
			}
			g.print(dst, (sw-text.Advance(l, g.face))/2+jitter, y, l, c)
			y += g.cellH * 0.8
		}
	} else {
		g.centered(dst, y, "D E T A C H E D   H E A D", colPortal)
		y += g.cellH
	}

	y += g.cellH
	g.centered(dst, y, "um roguelike dentro do historico do git", colHUDAccent)
	y += g.cellH * 2

	first, last := g.levels[0].Era, g.levels[len(g.levels)-1].Era
	g.centered(dst, y, fmt.Sprintf("repo: %s", g.repoName), colLabel)
	y += g.cellH
	if first.Hash != "" {
		info := fmt.Sprintf("%d eras · de %s ate %s", len(g.levels),
			first.When.Format("02/01/2006"), last.When.Format("02/01/2006"))
		g.centered(dst, y, info, colHUD)
	}
	y += g.cellH * 3

	g.drawMenu(dst, &g.titleMenu, y)
	g.centered(dst, sh-g.cellH*2, "setas/jk escolher · enter confirmar", colHUD)
}

var helpText = []textLine{
	{"OBJETIVO", colOrigin},
	{"voce comeca no HEAD, o presente do repositorio.", colHUDAccent},
	{"desca pelo historico, era por era, ate o primeiro commit.", colHUDAccent},
	{"la, a origem ◊ ta escondida dentro do maior arquivo.", colHUDAccent},
	{"", nil},
	{"O MAPA", colOrigin},
	{"pastas sao pracas (roxo), arquivos sao salas (azul).", colHUD},
	{"quanto mais linhas o arquivo tem, maior a sala.", colHUD},
	{"o > no meio da sala e a porta: enter entra no arquivo.", colHUD},
	{"dentro, cada camara e uma funcao. o bug mora na maior.", colHUD},
	{"letras vermelhas sao bugs: g e um bug de .go, M um .md enorme.", colHUD},
	{"", nil},
	{"VIAGEM NO TEMPO", colOrigin},
	{"pra voltar uma era (,) voce precisa do hash do commit anterior ¤.", colHUD},
	{"ele ta dentro de um dos arquivos que mudaram: as placas amarelas.", colHUD},
	{"da pra viajar de dentro de um arquivo: voce aparece na versao antiga dele.", colHUD},
	{"avancar pro futuro (.) e sempre livre.", colHUD},
	{"voce chega na mesma posicao. se ali nao existia nada naquela epoca,", colHUD},
	{"voce cai no REFLOG: ache o portal Ω pra sair.", colHUD},
	{"", nil},
	{"PARADOXOS", colOrigin},
	{"matar um bug no passado apaga ele do futuro, mas cria um paradoxo.", colHUD},
	{"paradoxos viram glitches Ж nas eras seguintes. escolha bem.", colHUD},
	{"", nil},
	{"BATALHA", colOrigin},
	{"esbarrar num bug abre a batalha. a intencao dele aparece antes da sua vez.", colHUD},
	{"git blame, revert, --force e stash gastam foco ●. stash poupa o bug.", colHUD},
	{"corrigir bugs da xp: estagiario -> junior -> pleno -> senior -> staff.", colHUD},
	{"o stash nao da xp. poupar o passado tem um preco.", colHUD},
	{"", nil},
	{"CONTROLES", colOrigin},
	{"hjkl/setas/wasd andar · yubn diagonais · esbarrar luta", colHUD},
	{"t anda sozinho ate o objetivo · z descansa · + e um hotfix (cura)", colHUD},
	{"enter usa escada · espaco espera · m mapa · esc pausa", colHUD},
}

func (g *Game) drawHelp(dst *ebiten.Image) {
	dst.Fill(colBackground)
	sh := float64(dst.Bounds().Dy())
	y := max(g.cellH, sh/2-float64(len(helpText)+2)*g.cellH/2)

	widest := 0.0
	for _, l := range helpText {
		widest = max(widest, text.Advance(l.s, g.face))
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
	y := sh/2 - g.cellH*4
	g.centered(dst, y, "PAUSA", colOrigin)
	g.drawMenu(dst, &g.pauseMenu, y+g.cellH*2)
}
