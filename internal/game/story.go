package game

import (
	"fmt"
	"slices"

	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/save"
	"github.com/nogaretti/detached-head/internal/world"
)

// O roteiro. Quem faz o pager tocar às 03:12 é HEAD@{1}: você, de ontem, que desceu, apagou o que não
// devia, deu reset e ficou preso segurando a origem. O ORIG_HEAD sabe desde a primeira noite, e esconde,
// porque só existe enquanto tem alguma coisa pra desfazer. Juntar os dois custa ele.

const firstCalls = 41

// quantas vezes ele já ligou; cresce a cada partida que termina no loop
func (g *Game) calls() int { return firstCalls + g.past().Loops }

// past é o que ficou das outras partidas nesse mesmo repo
func (g *Game) past() save.Repo { return g.mem.Repos[g.levels[0].Era.Hash] }

// se não der pra gravar, ele só esquece quando o jogo fechar
func (g *Game) remember() { _ = g.mem.Store() }

func (g *Game) finish() {
	end := save.EndReset
	switch {
	case g.run.Merged && g.run.Paradox > 0:
		end = save.EndScars
	case g.run.Merged:
		end = save.EndClean
	}
	g.mem.Finish(g.levels[0].Era.Hash, end)
	g.remember()
}

func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

func (g *Game) introScene() *cutscene {
	o := origName
	night := "e você não lembra de nada da noite passada. nada mesmo."
	hello := []beat{{pic: picOrig, who: o, text: "ei. acordou, finalmente. você babou no teclado."}}
	switch g.past().Last {
	case save.EndReset:
		night = "e você não lembra de nada da noite passada. de novo."
		hello = []beat{
			{pic: picOrig, who: o, text: "você de novo.", wait: 25},
			{pic: picOrig, who: o, text: "quer dizer, oi. prazer. você babou no teclado."},
		}
	case save.EndScars, save.EndClean:
		night = "você não lembra da noite passada. só de uma caneca esfriando na mão de alguém."
		hello = []beat{
			{pic: picOrig, who: o, text: "...oi.", wait: 30},
			{pic: picOrig, who: o, text: "eu não devia tá aqui. alguém rodou outra operação perigosa, e o git me fez de novo."},
			{pic: picOrig, who: o, text: "você tá me olhando como se me conhecesse. deve ser o sono."},
		}
	}
	c := &cutscene{
		beats: slices.Concat([]beat{
			{pic: picBlack, card: "PRÓLOGO", sub: "plantão", mute: true},
			{pic: picPager, text: "03:12. o pager vibra em cima da mesa.", shake: true, ring: true, mute: true},
			{pic: picPager, text: "SEV-1 · produção fora do ar · repositório " + g.repoName + "."},
			{pic: picTerminal, text: "o histórico tá corrompido. commits antigos vazando glitch, arquivos mudando sozinhos."},
			{pic: picTerminal, text: "você é o plantonista. ninguém mais atende."},
			{pic: picTerminal, text: night},
			{pic: picReflog, text: "no reflog, as últimas entradas são de ontem de madrugada."},
			{pic: picReflog, text: "um force push. um reset pro primeiro commit. o nome do autor não dá pra ler."},
		}, hello, []beat{
			{pic: picOrig, who: o, text: "eu sou o ORIG_HEAD. o git me cria pra guardar onde o HEAD tava antes de uma operação perigosa.",
				replies: []reply{
					{label: "quem mexeu aqui ontem?", then: []beat{
						{pic: picOrig, who: o, text: "...não aparece o nome. né? que pena.", wait: 30},
						{pic: picOrig, who: o, text: "deixa isso. olha a hora."},
					}},
					{label: "por que eu não lembro de nada?", then: []beat{
						{pic: picOrig, who: o, text: "plantão. acontece."},
						{pic: picOrig, text: "ele respondeu rápido demais.", wait: 20},
					}},
				}},
			{pic: picOrig, who: o, text: "o que importa é que o HEAD se soltou e foi parar lá no primeiro commit. a gente vai buscar."},
			{pic: picDescent, who: o, text: "cada commit é um andar, cada arquivo é uma sala."},
			{pic: picDescent, who: o, text: "pra voltar uma era você precisa do hash dela. fica nos arquivos que mudaram, às vezes trancado num cofre."},
			{pic: picDescent, who: o, text: "e cuidado com o que você mata lá embaixo. o passado tem memória."},
			{pic: picOrig, who: o, text: "vamos. antes que o pager toque de novo."},
		}),
		end: func(choice string) {
			if choice == "treino" {
				g.startTutorial()
			} else {
				g.newRun()
			}
		},
	}
	if !g.mem.Trained {
		c.choice = &menu{items: []menuItem{
			{"treino", "treinar primeiro", "um repo de mentira"},
			{"descer", "descer agora", ""},
		}}
	}
	return c
}

// as cenas do meio da partida, cada uma aparece uma vez
func (g *Game) updateStory() {
	r := g.run
	if g.tut != nil || r.Over() || g.cardLeft > 0 || g.flash > 0 {
		return
	}
	o, w := origName, picWorld
	head := len(r.Levels) - 1
	if b := r.Battle(); b != nil {
		if b.Enemy.Boss() {
			g.bossScenes(b)
		}
		return
	}
	switch {
	case r.Returning:
		g.climbStory()
	case r.BugParadoxes() > 0 && !g.storySeen["paradoxo"]:
		g.interlude("paradoxo",
			beat{pic: w, text: "por um instante o mundo pisca. lá em cima, no futuro, alguma coisa mudou de lugar.", shake: true},
			beat{pic: w, who: o, text: "sentiu isso? aquele bug existia. agora nunca existiu."},
			beat{pic: w, who: o, text: "e tudo que dependia dele vai ter que se ajeitar sozinho. é assim que nasce um glitch."},
			beat{pic: w, who: o, text: "...igualzinho ao que tem no pager."},
		)
	case r.OriginVisible():
		g.arrivalScene()
	case r.Era == 0 && !r.InReflog():
		g.interlude("gênese",
			beat{pic: picBlack, card: "CAPÍTULO FINAL", sub: "gênese", mute: true},
			beat{pic: w, text: "o primeiro commit. silêncio. o chão ainda nem tem rachadura."},
			beat{pic: w, who: o, text: "a origem tá dentro de " + r.OriginFile + "."},
			beat{pic: w, who: o, text: "eu fico do lado de fora. eu nunca entro.", wait: 25},
			beat{pic: w, text: "ele não explica. você também não pergunta."},
		)
	case r.Era == 1 && head >= 3 && !r.InReflog():
		g.interlude("perto",
			beat{pic: w, who: o, text: "o próximo é o primeiro commit."},
			beat{pic: w, who: o, text: "a gente pode voltar. eu falo que o repo não tinha conserto. ninguém ia saber.", wait: 20,
				replies: []reply{
					{label: "o que você tá escondendo?", seen: "perguntou", then: []beat{
						{pic: w, who: o, text: "...", wait: 40},
						{pic: w, who: o, text: "eu te conto quando a gente subir."},
						{pic: w, text: "é a primeira vez que ele fala em subir."},
					}},
					{label: "a gente já chegou até aqui.", then: []beat{
						{pic: w, who: o, text: "é. você sempre fala isso. com essa mesma cara."},
					}},
				}},
			beat{pic: w, who: o, text: "nem tudo que tá errado precisa ser apagado. lembra disso lá embaixo."},
			beat{pic: w, who: o, text: "e se alguém falar de mim... provavelmente é verdade.", wait: 30},
		)
	case r.Era == 2 && head >= 6 && !r.InReflog():
		g.pagerScene()
	case head >= 4 && r.Era == head/2 && !r.InReflog():
		g.shadowScene()
	case r.Era < head && !r.InReflog():
		g.interlude("pegadas",
			beat{pic: picBlack, card: "CAPÍTULO I", sub: "o histórico"},
			beat{pic: w, text: "o chão desse commit tem marcas. pegadas do seu tamanho, indo na mesma direção."},
			beat{pic: w, text: "e um recado, riscado com pressa.", zoom: 1, scrawl: "NÃO APAGA O PRIMEIRO. EU APAGUEI."},
			beat{pic: w, text: "a letra parece a sua.", zoom: 1, scrawl: "NÃO APAGA O PRIMEIRO. EU APAGUEI.", wait: 20},
			beat{pic: w, who: o, text: "...deve ser antigo. vamos."},
		)
	}
}

// no meio do caminho, a primeira vez que ele aparece: um vulto que te olha e desce
func (g *Game) shadowScene() {
	o, w := origName, picWorld
	path := g.ghostPath()
	var beats []beat
	if path != nil {
		beats = []beat{
			{pic: w, focus: focusGhost, ghost: ghostStand, auto: 100, mute: true},
			{pic: w, focus: focusGhost, ghost: ghostStand, text: "tem alguém parado ali na frente. capuz, mochila. olhando pra você.", mute: true},
			{pic: w, focus: focusGhost, ghost: ghostLeave, auto: 90, mute: true},
			{pic: w, text: "quando você pisca, já desceu.", mute: true},
		}
	} else {
		beats = []beat{{pic: w, text: "passos. não são os seus. alguém desceu correndo logo na sua frente.", mute: true}}
	}
	beats = append(beats,
		beat{pic: w, text: "o ORIG parou de flutuar.", mute: true, replies: []reply{
			{label: "você viu aquilo?", then: []beat{
				{pic: w, who: o, text: "vi o quê?", wait: 25},
				{pic: w, text: "ele tava olhando pro mesmo lugar que você."},
			}},
			{label: "quem tá lá embaixo?", then: []beat{
				{pic: w, who: o, text: "ninguém. o histórico faz eco."},
				{pic: w, text: "ele não olha pra você quando fala isso."},
			}},
		}},
		beat{pic: w, who: o, text: "sabe quanto tempo o git deixa um ORIG_HEAD existir? até a próxima operação. uns segundos, às vezes."},
		beat{pic: w, who: o, text: "eu tô aqui faz muito mais que isso. enquanto tiver alguma coisa pra desfazer, eu fico."},
		beat{pic: w, text: "ele volta pro seu lado como se nada tivesse acontecido."},
	)
	g.interlude("meio", beats...)
	if g.cut != nil && path != nil {
		g.cut.ghost = path
	}
}

func (g *Game) pagerScene() {
	o, w := origName, picWorld
	g.interlude("chamada",
		beat{pic: w, text: "o pager toca.", shake: true, ring: true, mute: true},
		beat{pic: w, text: "aqui dentro. num commit de antes de existir plantão.", mute: true},
		beat{pic: picVisor, text: "no visor, no lugar do número, tem um hash. é o do primeiro commit.", ring: true, mute: true},
		beat{pic: w, who: o, text: "não atende.", mute: true, replies: []reply{
			{label: "atender", seen: "atendeu", then: []beat{
				{pic: w, text: "chiado. alguém respirando.", wait: 40, mute: true},
				{pic: w, who: "???", text: "...você atendeu.", wait: 30, mute: true},
				{pic: w, who: "???", text: "desce. e olha onde pisa.", mute: true},
				{pic: w, text: "a ligação cai. você conhece essa voz de algum lugar.", mute: true},
			}},
			{label: "deixar tocar", then: []beat{
				{pic: w, text: "toca até cansar. fica um aviso no visor.", ring: true, mute: true},
				{pic: w, text: fmt.Sprintf("%d chamadas perdidas. todas às 03:12. todas daqui.", g.calls()), mute: true},
			}},
		}},
		beat{pic: w, who: o, text: "interferência. aqui embaixo pega tudo errado.", wait: 20},
	)
}

// na sala da origem: ele tá de costas, fala sem se virar, e quem anda até lá é o jogador
func (g *Game) arrivalScene() {
	b := g.boss()
	if b == nil || g.storySeen["chegada"] {
		return
	}
	if d, ok := g.walkDist(g.run.World.Player, 9)[b.Pos]; !ok || d > 8 {
		return
	}
	g.talk = nil       // e em silêncio
	g.autoWalk = false // esses últimos passos são do jogador
	f := focusBoss
	g.interlude("chegada",
		beat{pic: picWorld, focus: f, auto: 110, mute: true},
		beat{pic: picWorld, focus: f, text: "no meio da origem, de costas pra você, tem alguém. um pager na mão.", mute: true},
		beat{pic: picWorld, focus: f, who: "???", text: fmt.Sprintf("%d vezes.", g.calls()), wait: 50, mute: true},
		beat{pic: picWorld, focus: f, who: "???", text: fmt.Sprintf("eu liguei %d vezes. você sempre desce. e nunca lembra.", g.calls()), mute: true},
		beat{pic: picWorld, focus: f, text: "não se vira. tá esperando você chegar perto.", wait: 20, mute: true},
	)
}

func (g *Game) bossScenes(b *run.Battle) {
	switch {
	case b.Phase >= 2:
		// se um golpe pulou a metade, as falas dela vêm antes
		var beats []beat
		if !g.storySeen["boss-metade"] {
			g.storySeen["boss-metade"] = true
			beats = g.halfBeats()
		}
		g.interlude("boss-merge", append(beats, g.confessionBeats()...)...)
	case b.Phase == 1:
		g.interlude("boss-metade", g.halfBeats()...)
	default:
		g.interlude("boss", g.meetingBeats()...)
	}
}

// o encontro. ele responde ao que o jogador fez na descida inteira
func (g *Game) meetingBeats() []beat {
	r, boss := g.run, run.BossName
	w, f := picWorld, focusBoss
	say := func(who, text string) beat { return beat{pic: w, focus: f, who: who, text: text, mute: true, zoom: 3} }

	turn := say("", "ele se vira. o capuz é o seu. a cara também.")
	turn.turn, turn.wait = true, 50
	ask := say(boss, "fiquei aqui, segurando a origem. se eu soltar, cai tudo que tem em cima.")
	ask.replies = []reply{
		{label: "é você que liga pro pager.", then: []beat{
			say(boss, "sou. 03:12 foi a hora que eu fiquei preso. é a única hora que a ligação passa."),
		}},
		{label: "eu vim te buscar.", then: []beat{
			say(boss, "você fala isso toda noite. aí chega aqui em cima de mim e bate."),
		}},
		{label: "sai da frente.", then: []beat{
			say(boss, "isso. essa pressa. foi com ela que eu cheguei aqui ontem."),
		}},
	}
	beats := []beat{
		turn,
		say(boss, "ontem o pager tocou, eu desci e fui apagando cada bug que aparecia. achei que era isso, consertar."),
		say(boss, "cada um deixou um buraco. aí eu dei reset pra ninguém ver. você acordou na mesa sem lembrar de nada. e eu..."),
		ask,
	}

	switch g.past().Last {
	case save.EndReset:
		beats = append(beats, say(boss, "da última vez você deu reset em mim e subiu sozinho. eu lembro. você não."))
	case save.EndScars:
		beats = append(beats, say(boss, "a gente já saiu daqui junto uma vez. você fechou buraco por buraco. e o pager tocou de novo."))
	case save.EndClean:
		beats = append(beats, say(boss, "a gente já saiu daqui junto uma vez, sem apagar ninguém. por isso que hoje eu liguei com esperança."))
	}

	name, era, erased := r.LastErased()
	saved := r.Stashed()
	switch {
	case erased:
		beats = append(beats,
			say(boss, fmt.Sprintf("eu senti %s sumir. a era %d inteira se apoiava nele.", name, era+1)),
			say(boss, "eu também achei que era só um bug."))
		if len(saved) > 0 {
			beats = append(beats, say(boss, "mas "+saved[0]+" você guardou. por que ele e não o outro?"))
		}
	case len(saved) > 0:
		kept := saved[0] + ". você guardou ele."
		if len(saved) > 1 {
			kept = fmt.Sprintf("%s, %s... você guardou %d. e não apagou ninguém.", saved[0], saved[1], len(saved))
		}
		beats = append(beats,
			say(boss, kept),
			say(boss, "eu passei por todos eles ontem. nem me ocorreu."))
	default:
		beats = append(beats, say(boss, "você passou sem apagar ninguém. ontem eu nem sabia que dava."))
	}
	if g.storySeen["atendeu"] {
		beats = append(beats, say(boss, "e você atendeu. das outras vezes ninguém atendeu."))
	}

	beats = append(beats,
		say(boss, "o fantasma ficou na porta, né? ele sempre fica."),
		say(boss, "pergunta pra ele o que acontece com um ORIG_HEAD quando não sobra nada pra desfazer."))
	if g.storySeen["perguntou"] {
		beats = append(beats, say("", "você perguntou. ele disse que contava quando vocês subissem."))
	}
	last := say(boss, "eu não quero brigar. mas eu sou você. vou fazer o que você fizer.")
	last.wait = 25
	return append(beats, last,
		beat{pic: picBlack, card: boss, sub: "você, ontem à noite", boss: true})
}

func (g *Game) halfBeats() []beat {
	boss := run.BossName
	beats := []beat{
		{pic: picBattle, who: boss, text: "sente isso? cada golpe em mim é uma lembrança sua voltando.", shake: true},
		{pic: picBattle, text: "a mesa. o café frio. a sua mão digitando --force às 02:58."},
	}
	if n := g.run.BugParadoxes(); n > 0 {
		return append(beats, beat{pic: picBattle, who: boss, text: fmt.Sprintf("hoje você apagou %d. ontem eu também contava.", n)})
	}
	return append(beats, beat{pic: picBattle, who: boss, text: "você poupou todo mundo até aqui. vai começar por mim?"})
}

// o ORIG entra na sala pela primeira vez, e é pra pedir a coisa errada
func (g *Game) confessionBeats() []beat {
	o, boss, p := origName, run.BossName, picBattle
	beats := []beat{
		{pic: p, who: o, text: "para!", shake: true, enter: true, mute: true},
		{pic: p, text: "o ORIG atravessou a porta. ele nunca tinha entrado aqui.", mute: true},
		{pic: p, who: boss, text: "conta pra ele.", mute: true},
		{pic: p, who: o, text: "...eu sabia quem ligava. desde a primeira noite.", wait: 50, mute: true},
		{pic: p, who: o, text: "toda noite eu te trazia até aqui e torcia pra você bater até o fim. aí o pager tocava de novo, e eu continuava existindo.", mute: true},
	}
	if g.storySeen["perguntou"] {
		beats = append(beats, beat{pic: p, who: o, text: "você me perguntou. e eu quase contei. eu juro que quase.", mute: true})
	}
	return append(beats,
		beat{pic: p, text: "HEAD@{1} abaixa as mãos.", mute: true},
		beat{pic: p, who: o, text: "não faz merge. por favor. se vocês dois se juntarem, não sobra nada pra eu guardar.", wait: 25, mute: true},
		beat{pic: p, who: boss, text: "decide você. eu já decidi errado ontem.", mute: true},
	)
}

// climbStory é a cena na origem, que abre a subida, e a da chegada no HEAD
func (g *Game) climbStory() {
	o, r, w := origName, g.run, picWorld
	if g.storySeen["subida"] {
		// quem resolve e sobe correndo não perde nenhuma: elas esperam a vez
		for n := 1; n <= r.Resolved; n++ {
			if g.memoryScene(n) {
				return
			}
		}
	}
	if r.Era == len(r.Levels)-1 && r.Holes() == 0 {
		if r.Merged {
			g.interlude("casa",
				beat{pic: w, text: "o HEAD. tá tudo do jeito que você deixou, menos você."},
				beat{pic: w, who: o, text: "o ponto de partida é logo ali. quando você pisar, o merge fecha."},
				beat{pic: w, who: o, text: "não precisa correr.", wait: 40},
			)
			return
		}
		g.interlude("casa",
			beat{pic: w, text: "o HEAD. tá tudo do jeito que você deixou. mais silencioso."},
			beat{pic: w, who: o, text: "é só pisar ali e acabou o plantão. por hoje."},
		)
		return
	}
	if g.storySeen["subida"] {
		return
	}
	g.talk = nil // o que ele tava falando era da descida
	var beats []beat
	if r.Merged {
		beats = []beat{
			{pic: picMerge, text: "as duas histórias se encontram.", mute: true},
			{pic: picMerge, text: fmt.Sprintf("a mesa. o café frio. %d noites iguais. tudo volta de uma vez.", g.calls())},
			{pic: picFixed, who: o, text: "então é isso. ...eu achei que ia doer.", wait: 30, replies: []reply{
				{label: "por que você não me contou?", then: []beat{
					{pic: picFixed, who: o, text: "porque você ia fazer a coisa certa."},
				}},
				{label: "tá tudo bem.", then: []beat{
					{pic: picFixed, who: o, text: "não tá. mas obrigado."},
				}},
			}},
			{pic: picFixed, who: o, text: "o merge só fecha quando você pisar no HEAD. até lá eu ainda existo."},
			{pic: picFixed, who: o, text: "eu nunca fiz o caminho de volta. me leva?"},
		}
	} else {
		beats = []beat{
			{pic: picAlone, text: "HEAD@{1} se desfaz. por um segundo você lembra de tudo. aí passa.", mute: true},
			{pic: picAlone, who: o, text: "...obrigado. eu acho.", wait: 40, mute: true},
			{pic: picAlone, who: o, text: "era isso que eu queria. eu vou continuar aqui."},
			{pic: picAlone, text: "ele não parece feliz."},
			{pic: w, who: o, text: "vem. o HEAD ainda tá solto, alguém tem que levar ele de volta."},
		}
	}
	if r.Paradox > 0 {
		beats = append(beats, beat{pic: w, who: o, text: "tá vendo lá em cima? cada um que você apagou virou um buraco. só dá pra passar fechando."})
		if len(r.Stashed()) > 0 {
			beats = append(beats, beat{pic: w, who: o, text: "e você não vai sozinho. quem você guardou no stash veio junto."})
		}
	} else if r.Merged {
		beats = append(beats, beat{pic: w, who: o, text: "nenhum buraco. eu nunca vi o histórico assim."})
	} else {
		beats = append(beats, beat{pic: w, who: o, text: "olha pra cima. nenhum buraco. eu nunca vi o histórico assim."})
	}
	if r.Conflicts > 0 {
		beats = append(beats,
			beat{pic: w, who: o, text: "mas um merge desse tamanho não passa limpo. tem lugar aí em cima que cada um de vocês lembra de um jeito."})
		if r.Paradox == 0 && len(r.Stashed()) > 0 {
			beats = append(beats, beat{pic: w, who: o, text: "quem você guardou viu os dois lados. chama eles."})
		}
	}
	g.interlude("subida", append(beats, beat{pic: w, text: "aperte . pra subir."})...)
}

func (g *Game) outroScene() *cutscene {
	o := origName
	r := g.run
	g.finish() // já aqui, porque dá pra fechar o jogo no meio da cena
	beats := []beat{{pic: picFixed, text: "o HEAD encaixa no lugar. produção volta a respirar."}}
	switch {
	case !r.Merged:
		beats = append(beats,
			beat{pic: picFixed, who: o, text: "viu? deu certo. e eu ainda tô aqui."},
			beat{pic: picFixed, text: "ele repete isso baixinho. eu ainda tô aqui."},
			beat{pic: picBlack, text: "você senta. fecha os olhos só um minuto.", mute: true},
			beat{pic: picBelow, text: "lá embaixo, no primeiro commit, alguém com a sua cara acorda no escuro.", wait: 40, mute: true},
			beat{pic: picBelow, text: "ele lembra de tudo. acha o pager no chão. e disca.", mute: true},
			beat{pic: picPager, text: "03:12. o pager vibra em cima da mesa.", shake: true, ring: true, mute: true},
			beat{pic: picPager, text: "você não lembra de nada da noite passada.", mute: true},
		)
	case r.Paradox > 0:
		beats = append(beats, g.keptBeats()...)
		beats = append(beats,
			beat{pic: picFixed, who: o, text: fmt.Sprintf("você voltou e fechou %s. das outras vezes você nem olhou pra trás.", plural(r.Closed, "buraco", "buracos"))},
			beat{pic: picFixed, who: o, text: "a cicatriz fica. quem ler esse histórico vai ver onde você mexeu. mas não tem mais nada pra desfazer."},
			beat{pic: picBye, who: o, text: "então é aqui que eu fico."},
			beat{pic: picBye, who: o, text: "ei. não apaga essa parte também, tá?"},
			beat{pic: picBye, text: "ORIG_HEAD não existe mais.", wait: 40, mute: true},
			beat{pic: picPager, text: "03:12. o pager toca uma vez. é só o aviso de resolvido.", ring: true, mute: true},
			beat{pic: picPager, text: "você lembra de tudo, e não dorme.", calm: true, mute: true},
		)
	default:
		beats = append(beats, g.keptBeats()...)
		beats = append(beats,
			beat{pic: picFixed, who: o, text: "nenhum buraco. você não apagou ninguém. nem ele. nem eu."},
			beat{pic: picBye, who: o, text: fmt.Sprintf("%d noites te levando lá pra baixo. essa foi a única que você me trouxe de volta.", g.calls())},
			beat{pic: picBye, who: o, text: "eu tinha tanto medo dessa parte. e é só isso, ó."},
			beat{pic: picBye, who: o, text: "lembra de mim, tá? agora você consegue."},
			beat{pic: picBye, text: "ORIG_HEAD não existe mais.", wait: 40, mute: true},
			beat{pic: picPager, text: "03:12.", calm: true, mute: true, wait: 30},
			beat{pic: picPager, text: "o pager não toca. não sobrou ninguém lá embaixo chamando.", calm: true, mute: true, wait: 40},
		)
	}
	return &cutscene{beats: beats, end: func(string) {
		g.outroDone, g.overFrames, g.scene = true, 0, scenePlay
	}}
}

const youName = "você"

// uma lembrança em duas versões; a última é a que mais dói, então é a que nunca falta
type memory struct {
	scene        string
	ours, theirs string
	orig         [3]string // o que o ORIG fala se você fica com a sua, com a dele, com as duas
}

var memories = []memory{
	{
		scene:  "o conflito se abre. dentro tem a mesma noite, escrita duas vezes.",
		ours:   "o alerta tocou de madrugada e eu fui direto resolver.",
		theirs: "o alerta tocou às onze. eu silenciei e voltei a dormir.",
		orig: [3]string{
			"é a versão que cabe no relatório.",
			"você tava há três noites sem dormir. isso não aparece no log.",
			"você silenciou e depois foi. as duas coisas são você.",
		},
	},
	{
		scene:  "outro pedaço da noite. o terminal aberto, o cursor piscando depois do --force.",
		ours:   "não tinha como saber que ia quebrar.",
		theirs: "o ORIG avisou. eu li o aviso inteiro e apertei enter.",
		orig: [3]string{
			"...eu avisei baixinho. pode ser que não tenha dado pra ouvir.",
			"eu avisei. aí você pediu desculpa pra mim. ninguém pede desculpa pra um ref.",
			"dava pra saber, e você tava com medo. foi isso que eu vi.",
		},
	},
	{
		scene:  "essa é pequena. quase passa batida.",
		ours:   "o ORIG_HEAD é só uma coisa que o git cria.",
		theirs: "na décima noite eu trouxe café pra ele. ele não bebe. ficou segurando a caneca até esfriar.",
		orig: [3]string{
			"é. é o que eu sou.",
			"...você lembra disso.",
			"as duas são verdade. mas eu gostei da caneca.",
		},
	},
}

// memoryScene abre depois de cada conflito vencido; n é qual deles, contando de 1. Devolve se abriu
func (g *Game) memoryScene(n int) bool {
	i := len(memories) - g.run.Conflicts + n - 1
	id := fmt.Sprint("memória", i)
	if i < 0 || i >= len(memories) || g.storySeen[id] {
		return false
	}
	m, w := memories[i], picWorld
	answer := func(label, kept string, k int) reply {
		return reply{label: label, seen: id + kept, then: []beat{
			{pic: w, who: origName, text: m.orig[k], wait: 30, mute: true},
		}}
	}
	g.interlude(id,
		beat{pic: w, text: m.scene, mute: true},
		beat{pic: w, who: youName, text: "<<<<<<<  " + m.ours, mute: true},
		beat{pic: w, who: run.BossName, text: ">>>>>>>  " + m.theirs, wait: 25, mute: true},
		beat{pic: w, text: "o que fica no histórico?", mute: true, replies: []reply{
			answer("a minha versão", ":sua", 0),
			answer("a dele", ":dele", 1),
			answer("as duas", ":duas", 2),
		}},
	)
	return true
}

// keptBeats lembra, no fim, do que o jogador deixou no histórico
func (g *Game) keptBeats() []beat {
	if g.run.Resolved == 0 {
		return nil
	}
	mine := 0
	for i := range memories {
		if g.storySeen[fmt.Sprint("memória", i, ":sua")] {
			mine++
		}
	}
	switch {
	case mine == 0:
		return []beat{{pic: picFixed, text: "no histórico ficou tudo, até o que dói. dessa vez ninguém resolveu escondido."}}
	case mine == g.run.Resolved:
		return []beat{{pic: picFixed, text: "no histórico ficou a sua versão. a parte de você que lembra do resto não reclama."}}
	}
	return []beat{{pic: picFixed, text: "no histórico ficou um pouco de cada um. dá pra viver com isso."}}
}

// boss é o reflexo, se ele tá vivo no mapa atual
func (g *Game) boss() *run.Monster {
	for _, m := range g.run.Monsters() {
		if m.Boss() {
			return m
		}
	}
	return nil
}

// walkDist é a distância andando de from até cada chão, até maxD passos
func (g *Game) walkDist(from world.Pos, maxD int) map[world.Pos]int {
	m := g.run.World.Map
	dist := map[world.Pos]int{from: 0}
	for queue := []world.Pos{from}; len(queue) > 0; queue = queue[1:] {
		p := queue[0]
		if dist[p] == maxD {
			continue
		}
		for _, d := range []world.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			q := p.Add(d)
			if _, seen := dist[q]; !seen && m.Walkable(q) {
				dist[q] = dist[p] + 1
				queue = append(queue, q)
			}
		}
	}
	return dist
}

const (
	ghostNear = 5  // a que distância o vulto aparece
	ghostFar  = 13 // e até onde ele anda antes de sumir
)

// ghostPath é o caminho do vulto se afastando do jogador; nil se o lugar é apertado demais
func (g *Game) ghostPath() []world.Pos {
	dist := g.walkDist(g.run.World.Player, ghostFar)
	var end world.Pos
	best := 0
	for p, d := range dist {
		// o desempate deixa a escolha igual toda vez, já que o map do go embaralha
		if d > best || d == best && (p.Y < end.Y || p.Y == end.Y && p.X < end.X) {
			end, best = p, d
		}
	}
	if best < ghostNear+3 {
		return nil
	}
	path := make([]world.Pos, best-ghostNear+1)
	for p, d := end, best; d >= ghostNear; d-- {
		path[d-ghostNear] = p
		for _, s := range []world.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			if n, ok := dist[p.Add(s)]; ok && n == d-1 {
				p = p.Add(s)
				break
			}
		}
	}
	return path
}
