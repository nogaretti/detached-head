// Package run guarda o estado de uma partida: em que era o jogador tá, vida, monstros, paradoxos, reflog.
package run

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"sort"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	regenEvery = 16
	maxLog     = 50
	maxEchoes  = 10
)

type Run struct {
	Levels    []dungeon.Level
	Era       int
	World     *world.World
	HP        int
	Foco      int
	Seniority int // índice em ranks
	XP        int
	Dead      bool
	Won       bool
	Paradox   int
	Kills     int
	Stashes   int
	Coffee    int // canecas pra descansar
	Log       []string
	Said      int  // quantas mensagens já saíram, contando as que o Log esqueceu
	Tutorial  bool // treino: sem warnings, cofre mais fácil e o passado sem monstro
	Returning bool // já achou a origem e tá subindo de volta pro HEAD
	Closed    int  // buracos fechados na subida
	Conflicts int  // conflitos que o merge deixou na subida
	Resolved  int  // e quantos já foram resolvidos
	Merged    bool // fez merge com o reflexo em vez de apagar ele

	// a origem fica dentro de OriginFile na era 0; Origin só é conhecido depois de entrar lá
	OriginFile string
	Origin     world.Pos

	reflog     *dungeon.Level // != nil quando o jogador tá no reflog
	reflogExit world.Pos
	back       world.Pos // onde ele caiu, pra voltar perto quando sair

	src       Source
	inside    *interior // != nil quando o jogador tá dentro de um arquivo
	inVault   bool      // dentro do cofre do arquivo
	door      world.Pos // a escada por onde ele entrou
	interiors map[string]*interior

	battle *Battle

	deepest int      // a era mais antiga onde já chegou
	strays  int      // glitches que os cochilos atraíram
	scars   []scar   // quem o jogador apagou do passado, e onde
	stashed []string // quem ele guardou

	autoPath   []world.Pos
	autoTarget world.Pos
	autoMap    *world.Map

	changed  map[int][]string        // era -> arquivos que mudaram desde a anterior
	keyFile  map[int]string          // era -> arquivo onde tá o hash da era anterior
	altKey   map[int]string          // o segundo caminho, nas eras de merge
	traits   map[int]Trait           // a regra própria de cada era
	unlocked map[int]bool            // eras do passado que já dá pra visitar
	checked  map[int]map[string]bool // arquivos já vasculhados em cada era
	chasing  map[int]string          // suspeito pra onde a bússola aponta em cada era
	found    map[int]string          // arquivo onde o jogador já viu o hash e saiu sem ele

	monsters  map[int][]*Monster
	killedAt  map[string]int // arquivo -> primeira era em que o bug dele morreu
	paradoxes []int          // era onde cada paradoxo foi criado
	glitches  map[int]int    // quantos paradoxos já viraram glitch em cada era
	rng       *rand.Rand
}

// New começa no HEAD (a última era). src pode ser nil (os arquivos ficam vazios por dentro).
func New(levels []dungeon.Level, src Source) *Run {
	era := len(levels) - 1
	l := levels[era]
	seed := hashOf(l.Era.Hash)
	r := &Run{
		Levels:   levels,
		Era:      era,
		World:    &world.World{Map: l.Map, Player: l.Start},
		HP:       ranks[0].HP,
		Foco:     startFoco,
		Coffee:   startCoffee,
		deepest:  era,
		monsters: map[int][]*Monster{},
		killedAt: map[string]int{},
		glitches: map[int]int{},
		rng:      rand.New(rand.NewPCG(seed, seed>>1)),

		OriginFile: originFile(levels[0]),
		src:        src,
		interiors:  map[string]*interior{},
		chasing:    map[int]string{},
		found:      map[int]string{},
	}
	r.setupKeys()
	r.ensureEra(era)
	r.say("detached HEAD. desça até o primeiro commit e ache a origem.")
	return r
}

// Level é o mapa onde o jogador tá agora (a era atual ou o reflog).
func (r *Run) Level() *dungeon.Level {
	switch {
	case r.reflog != nil:
		return r.reflog
	case r.inVault:
		return r.vaultLevel()
	case r.inside != nil:
		return &r.inside.level
	}
	return &r.Levels[r.Era]
}

func (r *Run) InReflog() bool { return r.reflog != nil }

func (r *Run) say(format string, args ...any) {
	r.Said++
	r.Log = append(r.Log, fmt.Sprintf(format, args...))
	if len(r.Log) > maxLog {
		r.Log = r.Log[len(r.Log)-maxLog:]
	}
}

// Note põe uma mensagem no log (pra interface avisar coisas).
func (r *Run) Note(msg string) { r.say("%s", msg) }

// Move anda ou, se tiver um monstro no caminho, ataca ele.
func (r *Run) Over() bool { return r.Dead || r.Won }

// busy é quando o mapa tá parado (acabou o jogo ou tá numa batalha)
func (r *Run) busy() bool { return r.Over() || r.battle != nil }

func (r *Run) Move(d world.Pos) {
	if r.busy() {
		return
	}
	if r.inVault {
		r.moveInVault(d)
		return
	}
	if m := r.monsterAt(r.World.Player.Add(d)); m != nil {
		r.World.Turn++
		r.startBattle(m)
		return
	}
	if !r.World.Move(d) {
		return
	}
	if r.reflog != nil && r.World.Map.At(r.World.Player) == world.Portal {
		r.leaveReflog()
	}
	r.arrive()
	if r.Won {
		return
	}
	r.afterTurn()
}

// arrive resolve o que tem no chão onde o jogador parou, não importa se ele andou, entrou ou viajou
func (r *Run) arrive() {
	r.pickKey()
	r.pickHotfix()
	r.checkOrigin()
	r.checkHome()
}

// Wait passa o turno sem fazer nada.
func (r *Run) Wait() {
	if r.busy() {
		return
	}
	r.World.Turn++
	r.afterTurn()
}

// Travel viaja uma era pro passado (dir = -1) ou pro futuro (dir = +1).
func (r *Run) Travel(dir int) bool {
	target := r.Era + dir
	switch {
	case r.busy():
		return false
	case r.Returning:
		return r.climb(dir)
	case r.reflog != nil:
		r.say("o tempo não corre no reflog. ache o portal.")
		return false
	case target < 0:
		r.say("não existe nada antes do primeiro commit.")
		return false
	case target >= len(r.Levels):
		r.say("não dá pra ir além do HEAD.")
		return false
	case dir < 0 && !r.unlocked[target]:
		r.say("falta o hash do commit anterior: procure nas placas amarelas.")
		return false
	}

	if r.inside != nil {
		r.travelInFile(dir, target)
		r.World.Turn++
		r.tick()
		return true
	}

	r.Era = target
	r.brew()
	r.ensureEra(target)
	lvl := &r.Levels[target]
	short := lvl.Era.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	if lvl.Map.Walkable(r.World.Player) {
		r.World.Map = lvl.Map
		r.landSafely()
		r.say("%s -> %s: %q", direction(dir), short, lvl.Era.Message)
	} else {
		r.enterReflog()
		r.say("esse lugar não existia em %s. você caiu no reflog.", short)
	}
	r.World.Turn++
	r.tick()
	return true
}

func direction(dir int) string {
	if dir < 0 {
		return "passado"
	}
	return "futuro"
}

// se chegou em cima de um monstro, vai pro chão livre mais perto
func (r *Run) landSafely() {
	if r.monsterAt(r.World.Player) == nil {
		return
	}
	p := r.World.Player
	for radius := 1; radius < 10; radius++ {
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				q := p.Add(world.Pos{X: dx, Y: dy})
				if r.World.Map.Walkable(q) && r.monsterAt(q) == nil {
					r.World.Player = q
					return
				}
			}
		}
	}
}

func (r *Run) enterReflog() {
	r.back = r.World.Player
	lvl := dungeon.Reflog(r.reflogSeed(), r.lostFiles())
	r.reflog = &lvl
	r.World.Map = lvl.Map
	r.World.Player = lvl.Start
	for y := range lvl.Map.H {
		for x := range lvl.Map.W {
			if p := (world.Pos{X: x, Y: y}); lvl.Map.At(p) == world.Portal {
				r.reflogExit = p
			}
		}
	}
}

func (r *Run) leaveReflog() {
	r.reflog = nil
	r.World.Map = r.Levels[r.Era].Map
	if p, ok := r.World.Map.Nearest(r.back, 40); ok {
		r.World.Player = p
	} else {
		r.World.Player = r.Levels[r.Era].Start
	}
	r.landSafely()
	r.say("você escapou do reflog.")
}

// o reflog depende de onde e quando você caiu
func (r *Run) reflogSeed() uint64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s %d %d", r.Levels[r.Era].Era.Hash, r.back.X, r.back.Y)
	return h.Sum64()
}

// arquivos que existiram em alguma era mas não existem na era atual
func (r *Run) lostFiles() []string {
	here := map[string]bool{}
	for _, f := range r.Levels[r.Era].Era.Files {
		here[f.Path] = true
	}
	seen := map[string]bool{}
	var lost []string
	for _, l := range r.Levels {
		for _, f := range l.Era.Files {
			if !here[f.Path] && !seen[f.Path] && !dungeon.Ignored(f.Path) {
				seen[f.Path] = true
				lost = append(lost, f.Path)
			}
		}
	}
	sort.Strings(lost)
	if len(lost) > maxEchoes {
		lost = lost[:maxEchoes]
	}
	return lost
}

func (r *Run) afterTurn() {
	if r.reflog == nil {
		r.enemyTurn()
	}
	r.tick()
}

// andando a vida volta devagar, mas só até a metade: o resto é café, hotfix ou promoção
func (r *Run) tick() {
	if r.World.Turn%regenEvery == 0 && r.HP*2 < r.MaxHP() {
		r.HP++
	}
}
