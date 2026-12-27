package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/save"
)

type scene int

const (
	sceneTitle scene = iota
	sceneHelp
	scenePlay
	scenePause
	sceneCut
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
		{"treino", "tutorial", "treino rápido num repo de mentira"},
		{"ajuda", "como jogar", "objetivo e controles"},
	})}
}

func pauseMenu() menu {
	return menu{items: withQuit([]menuItem{
		{"continuar", "continuar", ""},
		{"ajuda", "como jogar", ""},
		{"recomecar", "recomeçar", "nova partida no mesmo repo"},
		{"som", soundLabel(false), ""},
		{"musica", musicLabel(false), ""},
		{"titulo", "voltar ao título", ""},
	})}
}

func musicLabel(off bool) string {
	if off {
		return "música: desligada"
	}
	return "música: ligada"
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

	// mede tudo que vem embaixo do logo e dá pro logo só o que sobra da altura
	itemH := g.cellH + g.ui*12
	tagH := g.cellH * 2
	cardH := g.cellH*3 + g.ui*6
	menuH := float64(len(g.titleMenu.items)) * itemH
	footH := g.cellH * 3
	logoBlocks := float64(art.LogoHeight)*2.4 + 2
	avail := sh - tagH - cardH - menuH - footH - g.cellH*2
	block := max(2, math.Floor(min(sw/52, avail/logoBlocks)))
	total := block*logoBlocks + tagH + cardH + menuH
	y := max(g.cellH, (sh-footH-total)/2)

	y += g.drawLogo(dst, "DETACHED", y, block) + block*2
	y += g.drawLogo(dst, "HEAD", y, math.Floor(block*1.4)) + g.cellH*0.8

	g.centered(dst, y, "um roguelike dentro do histórico do git", colHUDAccent)
	if past := g.past(); past.Last == save.EndReset {
		g.centered(dst, y+g.cellH-g.ui*3, fmt.Sprintf("%d chamadas perdidas", g.calls()), colMonster)
	} else if past.Last != "" {
		g.centered(dst, y+g.cellH-g.ui*3, "nenhuma chamada perdida", colPortal)
	}
	y += tagH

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
	y += cardH

	g.drawMenu(dst, &g.titleMenu, y)
	g.drawKeysHint(dst, sh-g.cellH*1.8, [][2]string{{"↑↓", "escolher"}, {"ENTER", "confirmar"}})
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
	{"03:12, plantão. o histórico do repositório tá corrompido e você não lembra da noite passada.", colHUDAccent},
	{"você começa no HEAD, o presente do repositório.", colHUDAccent},
	{"desça pelo histórico, era por era, até o primeiro commit.", colHUDAccent},
	{"lá, o cristal da origem está escondido dentro do maior arquivo.", colHUDAccent},
	{"", nil},
	{"O MAPA", colOrigin},
	{"pastas são praças (roxo), arquivos são salas (azul).", colHUD},
	{"quanto mais linhas o arquivo tem, maior a sala.", colHUD},
	{"o alçapão dourado no meio da sala é a porta: enter entra.", colHUD},
	{"dentro, cada câmara é uma função. o bug mora na maior.", colHUD},
	{"besouros são bugs. a cor é a linguagem, com chifres é arquivo grande.", colHUD},
	{"", nil},
	{"VIAGEM NO TEMPO", colOrigin},
	{"pra voltar uma era (,) você precisa da moeda do hash do commit anterior.", colHUD},
	{"ele tá dentro de um dos arquivos que mudaram: as placas amarelas.", colHUD},
	{"dá pra viajar de dentro de um arquivo: você aparece na versão antiga dele.", colHUD},
	{"muitas vezes o hash tá trancado num COFRE (a porta de metal com #).", colHUD},
	{"avançar pro futuro (.) é sempre livre.", colHUD},
	{"você chega na mesma posição. se ali não existia nada naquela época,", colHUD},
	{"você cai no REFLOG: ache o portal pra sair.", colHUD},
	{"", nil},
	{"COFRES", colOrigin},
	{"merge conflict: empurre os blocos até os marcadores amarelos. só dá pra empurrar.", colHUD},
	{"testes quebrados: enter num teste conserta ele mas inverte os vizinhos em cruz.", colHUD},
	{"pisando num teste, o contorno mostra quem vai inverter. se enrolou, o ORIG marca um.", colHUD},
	{"deixe tudo resolvido e o portão abre. backspace desfaz, r recomeça.", colHUD},
	{"", nil},
	{"PARADOXOS", colOrigin},
	{"matar um bug no passado apaga ele do futuro, mas cria um paradoxo.", colHUD},
	{"paradoxos viram glitches nas eras seguintes. escolha bem.", colHUD},
	{"no primeiro commit tem alguém te esperando. o que você fizer com ele,", colHUD},
	{"e quantos paradoxos você deixou pelo caminho, decidem o final.", colHUD},
	{"depois da origem tem a volta: suba com . até o HEAD. cada paradoxo é um buraco pra fechar,", colHUD},
	{"e quem você guardou no stash ajuda na luta com o stash pop. o merge deixa conflitos:", colHUD},
	{"quando ele puxar pro lado DELE, o golpe comum pega metade. use revert ou stash pop.", colHUD},
	{"", nil},
	{"BATALHA", colOrigin},
	{"esbarrar num bug abre a batalha. a intenção dele aparece antes da sua vez.", colHUD},
	{"cada luta começa com 2 de foco ●. o git blame dá mais 1; revert, --force e stash gastam.", colHUD},
	{"o revert desfaz o que o bug fizer no turno: use quando ele preparar algo forte.", colHUD},
	{"o stash poupa o bug, mas só com metade da vida dele ou menos. o --force não perdoa.", colHUD},
	{"corrigir bugs dá xp: estagiário -> júnior -> pleno -> sênior -> staff.", colHUD},
	{"o stash não dá xp. poupar o passado tem um preço.", colHUD},
	{"", nil},
	{"CONTROLES", colOrigin},
	{"hjkl/setas/wasd andar · yubn diagonais · esbarrar luta", colHUD},
	{"t anda sozinho até o objetivo · z toma um café (cura) · - e = mudam o zoom", colHUD},
	{"enter usa escada · espaço espera · m mapa · esc pausa", colHUD},
}

// ícone de cada seção da ajuda
func (g *Game) helpIcon(title string) *ebiten.Image {
	switch title {
	case "OBJETIVO":
		return g.art.Origin
	case "O MAPA":
		return g.art.StairsDown
	case "VIAGEM NO TEMPO":
		return g.art.Hash
	case "COFRES":
		return g.art.VaultDoor
	case "PARADOXOS":
		return g.art.Glitch
	case "BATALHA":
		return g.art.Bug("x.go", false, false)
	}
	return g.art.Hero()
}

// helpPages quebra a ajuda em páginas que cabem na tela, sem cortar uma seção no meio
func (g *Game) helpPages(maxW, maxH float64) [][]textLine {
	var sections [][]textLine
	for _, l := range helpText {
		if l.c == colOrigin {
			sections = append(sections, nil)
		}
		if len(sections) == 0 || l.s == "" {
			continue
		}
		cur := &sections[len(sections)-1]
		if l.c == colOrigin {
			*cur = append(*cur, l)
			continue
		}
		for _, w := range g.wrap(l.s, maxW) {
			*cur = append(*cur, textLine{w, l.c})
		}
	}
	var pages [][]textLine
	var page []textLine
	for _, sec := range sections {
		if len(page) > 0 && float64(len(page)+len(sec)+1)*g.cellH > maxH {
			pages = append(pages, page)
			page = nil
		}
		if len(page) > 0 {
			page = append(page, textLine{"", nil})
		}
		page = append(page, sec...)
	}
	return append(pages, page)
}

func (g *Game) drawHelp(dst *ebiten.Image) {
	dst.Fill(colBackground)
	g.drawGraph(dst)
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	maxW := min(sw-g.cellW*6, g.cellW*80)
	pages := g.helpPages(maxW-g.cellW*4-g.cellH, sh-g.cellH*6)
	g.helpPage = min(g.helpPage, len(pages)-1)
	lines := pages[g.helpPage]

	h := float64(len(lines))*g.cellH + g.cellH*2
	x := (sw - maxW) / 2
	y := max(g.cellH*0.5, (sh-h)/2-g.cellH)
	g.panel(dst, x, y, maxW, h, colOrigin)
	y += g.cellH
	for _, l := range lines {
		switch {
		case l.s == "":
		case l.c == colOrigin:
			g.iconBig(dst, g.helpIcon(l.s), x+g.cellW, y)
			g.print(dst, x+g.cellW*2+g.cellH, y, l.s, colOrigin)
		default:
			g.print(dst, x+g.cellW*2+g.cellH, y, l.s, l.c)
		}
		y += g.cellH
	}
	keys := [][2]string{{"ESC", "voltar"}}
	if len(pages) > 1 {
		keys = append([][2]string{{"←→", fmt.Sprintf("página %d/%d", g.helpPage+1, len(pages))}}, keys...)
	}
	g.drawKeysHint(dst, sh-g.cellH*1.6, keys)
}

func (g *Game) drawPause(dst *ebiten.Image) {
	g.tint(dst, colBackground, 0.8)
	sh := float64(dst.Bounds().Dy())
	y := max(sh/2-g.cellH*6, g.cellH*4)
	g.drawPauseInfo(dst, y-g.cellH*3.7)
	g.printScaled(dst, (float64(dst.Bounds().Dx())-g.advScaled("PAUSA", 2))/2, y, "PAUSA", colOrigin, 2)
	g.drawMenu(dst, &g.pauseMenu, y+g.cellH*3)
}
