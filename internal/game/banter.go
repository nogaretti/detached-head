package game

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/nogaretti/detached-head/internal/run"
)

// O que o ORIG fala no caminho. Perto do HEAD ele é leve, comenta os commits e faz piada;
// no meio fica mais quieto; perto da gênese começa a deixar escapar que já viveu isso antes.

// fase da conversa: 0 perto do HEAD, 1 no meio, 2 perto da gênese
func (g *Game) mood() int {
	head := len(g.run.Levels) - 1
	if head == 0 {
		return 0
	}
	f := float64(head-g.run.Era) / float64(head)
	switch {
	case f < 0.34:
		return 0
	case f < 0.67:
		return 1
	}
	return 2
}

// o que ele diz da regra da era, nas palavras dele
var traitTalk = map[run.Trait][]string{
	run.TraitFix:   {"commit de correção. sabe como é: arruma um, acorda outro.", "vai ter dois onde devia ter um."},
	run.TraitMerge: {"esse aqui mexeu em duas frentes. o hash passou pelas duas.", "tem um cofre e tem uma luta. escolhe a sua."},
	run.TraitGiant: {"olha o tamanho desse commit. ninguém revisou isso.", "mais lugar pra procurar. mas todo mundo largou alguma coisa pra trás."},
	run.TraitDocs:  {"alguém escreveu o que fez! eu quase chorei.", "só dois lugares pra olhar."},
	run.TraitSmall: {"mudou quase nada. é um arquivo só.", "esses pequenos é que escondem bug teimoso."},
	run.TraitNight: {"commit de madrugada. nada escrito a essa hora presta.", "fica perto de mim. eles também não tão enxergando."},
	run.TraitNew:   {"tudo novinho aqui. os bugs acabaram de nascer.", "cai rápido, mas morde. filhote é assim."},
	run.TraitTests: {"alguém testou isso. dá pra sentir a diferença, né?", "aqui você já entra na luta sabendo onde dói."},
}

func pick(seed string, options [][]string) []string {
	h := fnv.New32a()
	h.Write([]byte(seed))
	return options[h.Sum32()%uint32(len(options))]
}

func quote(msg string) string {
	msg = strings.TrimSpace(strings.SplitN(msg, "\n", 2)[0])
	if r := []rune(msg); len(r) > 40 {
		msg = string(r[:39]) + "…"
	}
	return "\"" + msg + "\""
}

// comentário sobre a mensagem de commit da era onde vocês chegaram
func (g *Game) commitTalk() []string {
	r := g.run
	e := r.Levels[r.Era].Era
	q := quote(e.Message)
	low := strings.ToLower(e.Message)
	seed := e.Hash
	if lines := traitTalk[r.Trait()]; lines != nil && g.mood() < 2 {
		return append([]string{q + "."}, lines...)
	}
	switch g.mood() {
	case 0:
		switch {
		case r.Era == len(r.Levels)-1:
			return []string{q + ". foi o último commit antes de tudo quebrar.", "eu voto na placa amarela. é sempre a placa amarela."}
		case strings.Contains(low, "merge"):
			return []string{"um merge. aqui duas histórias viraram uma.", "guarda essa."}
		case strings.Contains(low, "fix") || strings.Contains(low, "corrig") || strings.Contains(low, "conserta"):
			return []string{q + ". mais um fix.", "repo nenhum tem mais feature que fix. pode reparar."}
		case strings.Contains(low, "wip") || strings.Contains(low, "tmp") || strings.Contains(low, "teste"):
			return []string{q + ". o famoso commit de sexta-feira."}
		case strings.Contains(low, "readme") || strings.Contains(low, "doc"):
			return []string{q + ". alguém ainda escrevia documentação nessa época.", "bons tempos."}
		case len([]rune(e.Message)) <= 14:
			return []string{q + ". curto e grosso. gosto."}
		}
		return pick(seed, [][]string{
			{q + ".", "dá pra sentir a pressa de quem escreveu isso."},
			{q + ". tem commit que parece bilhete deixado na geladeira."},
			{"olha a data desse commit: " + e.When.Format("02/01/2006") + ".", "o código ainda nem sabia o que ia virar."},
		})
	case 1:
		switch {
		case strings.Contains(low, "merge"):
			return []string{"outro merge.", "engraçado como aqui em cima ninguém tinha medo de juntar duas histórias."}
		case strings.Contains(low, "fix") || strings.Contains(low, "corrig") || strings.Contains(low, "conserta"):
			return []string{q + ".", "consertou uma coisa, quebrou outra três eras pra frente. eu vi."}
		}
		return pick(seed, [][]string{
			{q + ".", "cada commit desses é alguém achando que finalmente consertou tudo."},
			{"eu já li essa mensagem um monte de vezes.", q + ". sei de cor."},
			{"o histórico fica mais fino aqui embaixo.", "dá pra ouvir o seu passo ecoando."},
		})
	}
	return pick(seed, [][]string{
		{q + ".", "tô cansado de descer aqui."},
		{"sabe o que eu lembro da primeira vez? da sua cara.", "você tava tão certo de que ia consertar tudo."},
		{q + ". essa você leu em voz alta uma vez. achou graça."},
		{"às vezes eu penso no que sobra de mim quando o git terminar essa operação.", "nada, provavelmente. e tudo bem."},
		{"você nunca perguntou por que eu sigo você.", "eu também nunca soube responder."},
	})
}

// cada situação tem uma fala pra cada fase da viagem
var talks = map[string][3][]string{
	"cofre": {
		{"um cofre. alguém aqui levava segurança a sério.", "ou só gostava de complicar."},
		{"mais um cofre. o hash sempre fica onde dá mais trabalho."},
		{"os cofres ficam mais difíceis quanto mais fundo a gente vai.", "parece que o passado não quer ser aberto."},
	},
	"cofre-ok": {
		{"abriu! eu achei que ia levar a noite toda."},
		{"você resolveu mais rápido que da outra vez."},
		{"você sempre empurra o primeiro bloco pro mesmo lado."},
	},
	"stash": {
		{"guardou ele. gostei."},
		{"ninguém morreu. viu como dá?"},
		{"ontem você não guardava ninguém."},
	},
	"reflog": {
		{"reflog. aqui fica tudo que alguém tentou apagar.", "ninguém apaga nada de verdade no git."},
		{"de novo aqui. eu não gosto desse lugar."},
		{"conheço cada canto daqui.", "passei muito tempo nesse lugar esperando você acordar."},
	},
	"descanso": {
		{"café a essa hora? justo."},
		{"esfriou, né? eu nunca lembro de avisar."},
		{"eu seguro a caneca pra você. já virei especialista nisso."},
	},
	"vida": {
		{"ei. vai com calma. eu não sei te carregar."},
		{"se você cair aqui, eu vou ter que te achar de novo lá em cima."},
		{"não morre não. por favor."},
	},
	"grande": {
		{"arquivo grande. alguém devia ter quebrado isso em pedaços."},
		{"quanto maior o arquivo, mais velho o bug. regra de ouro."},
		{"esse arquivo era menor da primeira vez que eu vi."},
	},
	"teste": {
		{"arquivo de teste. alguém aqui se importava.", "pena que ninguém roda."},
		{"teste. a única parte do código que admite que pode estar errada."},
		{"teste. o único que sempre te avisou."},
	},
	"primeiro-bug": {
		{"um a menos. aqui no HEAD pode, ninguém depende dele ainda."},
		{"esse ainda tava fresco. não deixa rastro."},
		{"esse pode. aqui em cima ele não volta pra te cobrar."},
	},
	"parado": {
		{"...você vai ficar parado aí?"},
		{"tá pensando em quê?"},
		{"às vezes eu queria que você ficasse parado mesmo.", "que não descesse."},
	},
	"promovido": {
		{"promovido! sem aumento, claro."},
		{"você subiu de cargo mais rápido que da outra vez."},
		{"staff, sênior, tanto faz. lá embaixo ninguém liga pro cargo."},
	},
}

func (g *Game) situation(id string) {
	if lines, ok := talks[id]; ok {
		g.chat(id, lines[g.mood()]...)
	}
}

// updateBanter olha o que mudou desde o último frame e guarda numa fila;
// o ORIG fala quando não tem dica, cartão nem batalha na tela
func (g *Game) updateBanter() {
	r := g.run
	if g.tut != nil {
		return
	}
	prev := g.lastSeen
	now := bantSnap{era: r.Era, reflog: r.InReflog(), stashes: r.Stashes, rank: r.Seniority, kills: r.Kills, file: r.File(), returning: r.Returning}
	if v := r.Vault(); v != nil {
		now.vault, now.solved = true, v.Solved
	}
	g.lastSeen = now
	if !g.started {
		g.started = true
		g.queue("era")
		return
	}
	if r.Returning {
		// na subida ele só fala da subida
		if !prev.returning {
			g.pending = nil
		}
		if now.era != prev.era {
			g.queue("subida")
		}
	}
	switch {
	case r.Returning:
	case now.era != prev.era && !now.reflog:
		g.queue("era")
	case now.reflog && !prev.reflog:
		g.queue("reflog")
	case now.vault && !prev.vault:
		g.queue("cofre")
	case now.solved && !prev.solved:
		g.queue("cofre-ok")
	case now.stashes > prev.stashes:
		g.queue("stash")
	case now.rank > prev.rank:
		g.queue("promovido")
	case now.kills > prev.kills && r.Era == len(r.Levels)-1:
		g.queue("primeiro-bug")
	case now.file != "" && now.file != prev.file:
		g.queue("arquivo:" + now.file)
	}

	if g.talk != nil || r.Over() || r.Battle() != nil || g.cardLeft > 0 || g.quiet > 0 || !g.companionHere() {
		return
	}
	switch {
	case len(g.pending) > 0:
		id := g.pending[0]
		g.pending = g.pending[1:]
		switch {
		case id == "era":
			if !r.InReflog() {
				g.chat(fmt.Sprint("era", r.Era), g.commitTalk()...)
			}
		case strings.HasPrefix(id, "arquivo:"):
			if f := strings.TrimPrefix(id, "arquivo:"); f == r.File() {
				g.fileTalk(f)
			}
		case id == "subida":
			g.climbTalk()
		// se ele demorou pra ter a vez e a situação já passou, melhor ficar quieto
		case id == "cofre" && (r.Vault() == nil || r.Vault().Solved), id == "reflog" && !r.InReflog():
		default:
			g.situation(id)
		}
	case r.Returning:
	case r.HP*4 <= r.MaxHP():
		g.situation("vida")
	case g.idle > 60*25:
		g.situation("parado")
	}
}

func (g *Game) queue(id string) {
	for _, p := range g.pending {
		if p == id {
			return
		}
	}
	g.pending = append(g.pending, id)
}

func (g *Game) fileTalk(file string) {
	low := strings.ToLower(file)
	if strings.Contains(low, "test") || strings.Contains(low, "spec") {
		g.situation("teste")
		return
	}
	for _, f := range g.run.Levels[g.run.Era].Era.Files {
		if f.Path == file && f.Lines >= 400 {
			g.situation("grande")
		}
	}
}

// o ORIG nunca fez o caminho de volta, então na subida ele tá descobrindo junto
func (g *Game) climbTalk() {
	r := g.run
	if r.Era == 0 || r.Era == len(r.Levels)-1 && r.Holes() == 0 {
		return // na origem e na chegada quem fala é a cena
	}
	id := fmt.Sprint("subida", r.Era)
	if r.ConflictHere() {
		g.chat(id, pick(id, [][]string{
			{"tá vendo os marcadores? é aqui que vocês dois não concordam."},
			{"conflito. não apaga nenhum dos lados, tá? só escuta."},
			{"quando ele puxar pro lado dele, não força. dá revert e espera."},
		})...)
		return
	}
	if r.Holes() > 0 {
		g.chat(id, pick(id, [][]string{
			{"tá vendo aquele rasgo? foi você que abriu, lá embaixo."},
			{"tem buraco aqui. alguém faz falta nessa era."},
			{"o código em volta ainda chama por ele. por isso não fecha sozinho."},
		})...)
		return
	}
	if r.Merged {
		lines := [][]string{
			{"eu nunca vi essa era por esse lado. é bonita."},
			{"desculpa pelas outras noites. eu contei todas."},
			{"da primeira vez eu quase te contei tudo bem aqui.", "aí você riu de uma piada minha, e eu quis mais uma noite."},
			{"não precisa subir rápido, tá? se quiser olhar em volta, eu espero."},
			{"você acha que alguém vai rodar git log um dia e ver que eu passei aqui?", "não vai. mas você viu."},
			{"dá pra ver a luz lá de cima.", "eu achei que ia ter mais medo."},
		}
		g.chat(id, lines[(r.Era-1)%len(lines)]...)
		return
	}
	lines := [][]string{
		{"eu nunca vi essa era por esse lado."},
		{"reparou que os bugs sumiram? eles sabem quando ninguém veio matar."},
		{"olha. as suas pegadas da descida. dessa vez tem as da volta também."},
		{"da primeira vez eu contei os degraus. depois parei. acho que vou contar de novo."},
		{"tá quieto demais aqui. ele sempre fazia barulho."},
		{"falta pouco. aí você dorme, e eu... eu continuo. era isso que eu queria."},
	}
	g.chat(id, lines[(r.Era-1)%len(lines)]...)
}

type bantSnap struct {
	era, stashes, rank, kills int
	reflog, vault, solved     bool
	returning                 bool
	file                      string
}
