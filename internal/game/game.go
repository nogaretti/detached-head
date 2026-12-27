package game

import (
	"errors"
	"image/color"
	"math"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/nogaretti/detached-head/internal/art"
	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/run"
	"github.com/nogaretti/detached-head/internal/save"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	flashFrames = 30
)

type Game struct {
	levels   []dungeon.Level
	files    run.Source
	repoName string
	run      *run.Run

	scene     scene
	helpBack  scene // pra onde o "como jogar" volta
	helpPage  int
	titleMenu menu
	pauseMenu menu

	tick       int
	flash      int // frames restantes do efeito de viagem
	overFrames int // frames desde que o jogo acabou (morte ou final)
	playFrames int

	hintsSeen map[string]bool

	showMap bool
	mm      minimapCache

	art        *art.Set
	kc         kindCache
	zoom       float64
	zoomBias   float64
	camX, camY float64
	camMap     *world.Map
	viewW      float64
	viewH      float64
	pl         mover
	mons       map[*run.Monster]*mover
	monsMap    *world.Map
	parts      []particle
	boxes      []mover
	boxMap     *world.Map
	wasSolved  bool

	hud        hud
	battleCur  int
	battleOf   *run.Battle // a luta de quem o cursor é
	pops       []pop
	hitEnemy   int
	overBattle int // frames desde que a batalha acabou
	hitPlayer  int
	shake      int
	autoWalk   bool
	autoBrave  bool
	usedAuto   bool // já descobriu o t, não precisa da dica

	cardEra  int
	cardLeft int
	cardLen  int

	cut       *cutscene
	outroDone bool
	tut       *tutorial
	storySeen map[string]bool
	origIn    int       // frames desde que o ORIG entrou na luta final; 0 é fora
	mem       save.Data // o que ele lembra das outras partidas
	musicOff  bool

	orig           companion
	origSX, origSY float64 // onde o ORIG tá na tela
	talk           *speech
	quiet          int // frames de silêncio antes da próxima fala
	talkSeen       map[string]bool
	pending        []string
	lastSeen       bantSnap
	started        bool
	idle           int // frames sem apertar nada
	cutBuf         *ebiten.Image

	sfx   *sounds
	mus   *music
	musCh chan *music

	face         *text.GoXFace
	ui           float64 // escala inteira da fonte pixelada
	scaleW       float64
	scaleH       float64
	lastW, lastH float64
	cellW, cellH float64
	pixel        *ebiten.Image
}

func New(levels []dungeon.Level, files run.Source, repoName string) (*Game, error) {
	if len(levels) == 0 {
		return nil, errors.New("nenhuma era pra jogar")
	}

	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)

	g := &Game{
		levels:    levels,
		files:     files,
		repoName:  repoName,
		titleMenu: titleMenu(),
		pauseMenu: pauseMenu(),
		pixel:     pixel,
		sfx:       newSounds(),
		art:       art.Load(),
		mem:       save.Load(),
	}
	g.setScale(1280, 720)
	// a trilha demora um pouco pra gerar; o jogo começa sem ela e ela entra quando fica pronta
	g.musCh = make(chan *music, 1)
	go func() { g.musCh <- newMusic(g.sfx.ctx) }()
	return g, nil
}

// a escala da fonte e do zoom sai do tamanho da janela em pixels de verdade, pra caber
// mais ou menos o mesmo tanto de coisa em qualquer tela (notebook, monitor 4k, navegador pequeno)
func (g *Game) setScale(w, h float64) {
	if w == g.scaleW && h == g.scaleH && g.face != nil {
		return
	}
	g.scaleW, g.scaleH = w, h
	k := min(w/640, h/400)
	// fonte pixelada só fica nítida em escala inteira: a maior que ainda deixa
	// umas 18 linhas de altura e 100 letras de largura
	g.ui = max(1, math.Floor(min(h/290, w/640)))
	g.face = text.NewGoXFace(bitmapfont.Face)
	g.cellW = 6 * g.ui
	g.cellH = 16 * g.ui
	g.zoom = max(1, math.Round(k*1.1)+g.zoomBias)
}

func (g *Game) newRun() {
	g.begin(run.New(g.levels, g.files))
}

// restart recomeça o que o jogador tava jogando: o treino ou a partida
func (g *Game) restart() {
	if g.tut != nil {
		g.startTutorial()
		return
	}
	g.newRun()
}

func (g *Game) begin(r *run.Run) {
	g.run = r
	g.tut = nil
	g.flash = flashFrames
	g.overFrames = 0
	g.playFrames = 0
	g.quiet = 0
	g.hintsSeen = map[string]bool{}
	g.cardEra, g.cardLeft, g.cardLen = g.run.Era, cardFrames, cardFrames
	g.pl = mover{at: g.run.World.Player, m: g.run.World.Map}
	g.parts = nil
	// nada da partida anterior pode vazar pra essa
	g.hud, g.pops = hud{}, nil
	g.battleOf, g.battleCur = nil, 0
	g.autoWalk, g.autoBrave, g.showMap = false, false, false
	g.shake, g.hitEnemy, g.hitPlayer, g.overBattle, g.idle = 0, 0, 0, 0, 0
	g.outroDone = false
	g.origIn = 0
	g.storySeen = map[string]bool{}
	g.talkSeen, g.talk, g.pending, g.started = map[string]bool{}, nil, nil, false
	g.orig = companion{}
	g.scene = scenePlay
}

func (g *Game) Update() error {
	g.tick++
	select {
	case m := <-g.musCh:
		m.muted = g.musicOff
		g.mus = m
	default:
	}
	if g.mus != nil {
		g.mus.want = g.wantedTrack()
		g.mus.update()
	}
	if g.flash > 0 {
		g.flash--
	}
	if g.origIn > 0 {
		g.origIn++
	}
	if g.shake > 0 {
		g.shake--
	}
	if g.hitEnemy > 0 {
		g.hitEnemy--
	}
	if g.hitPlayer > 0 {
		g.hitPlayer--
	}

	switch g.scene {
	case sceneTitle:
		switch g.titleMenu.update() {
		case "novo":
			g.play(g.introScene())
		case "treino":
			g.startTutorial()
		case "ajuda":
			g.helpBack, g.scene = sceneTitle, sceneHelp
		case "sair":
			return ebiten.Termination
		}
	case sceneHelp:
		switch {
		case backPressed() || confirmPressed():
			g.scene, g.helpPage = g.helpBack, 0
		case pressed(ebiten.KeyArrowRight) || pressed(ebiten.KeyL) || pressed(ebiten.KeyD):
			g.helpPage++
		case (pressed(ebiten.KeyArrowLeft) || pressed(ebiten.KeyH) || pressed(ebiten.KeyA)) && g.helpPage > 0:
			g.helpPage--
		}
	case scenePause:
		if backPressed() {
			g.scene = scenePlay
			return nil
		}
		switch g.pauseMenu.update() {
		case "continuar":
			g.scene = scenePlay
		case "ajuda":
			g.helpBack, g.scene = scenePause, sceneHelp
		case "recomecar":
			g.restart()
		case "som":
			g.sfx.muted = !g.sfx.muted
			g.pauseMenu.item("som").label = soundLabel(g.sfx.muted)
		case "musica":
			g.musicOff = !g.musicOff
			if g.mus != nil {
				g.mus.muted = g.musicOff
			}
			g.pauseMenu.item("musica").label = musicLabel(g.musicOff)
		case "titulo":
			g.titleMenu.cur, g.scene = 0, sceneTitle
		case "sair":
			return ebiten.Termination
		}
	case sceneCut:
		g.updateCut()
	case scenePlay:
		before := g.snap()
		g.updatePlay()
		g.trackMovers()
		if g.scene == scenePlay {
			g.playSounds(before)
		}
	}
	return nil
}

func (g *Game) updatePlay() {
	g.playFrames++
	g.updateCamera()
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyMinus) {
		if inpututil.IsKeyJustPressed(ebiten.KeyEqual) {
			g.zoomBias = min(g.zoomBias+1, 3)
		} else {
			g.zoomBias = max(g.zoomBias-1, -1)
		}
		g.scaleW = 0 // força recalcular
		g.setScale(g.lastW, g.lastH)
	}
	if g.tut != nil {
		g.updateTutorial()
		if g.scene != scenePlay {
			return
		}
	} else {
		g.updateStory()
		if g.scene != scenePlay {
			return
		}
		g.updateSpeech()
		g.updateHints() // dica fura a fila da conversa
		g.updateBanter()
	}
	g.updateCompanion()
	g.updateHUD()
	g.updatePops()
	if anyKeyPressed() {
		g.idle = 0
	} else {
		g.idle++
	}
	g.updateCard()

	if g.showMap {
		if inpututil.IsKeyJustPressed(ebiten.KeyM) || backPressed() {
			g.showMap = false
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) && g.run.Battle() == nil && !g.run.Over() {
		g.showMap = true
		return
	}
	if backPressed() {
		g.pauseMenu.cur, g.scene = 0, scenePause
		return
	}

	if g.run.Over() {
		g.overFrames++
		if g.run.Won && !g.outroDone && g.overFrames > 100 {
			g.play(g.outroScene())
			return
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.restart()
		}
		return
	}

	if b := g.run.Battle(); b != nil {
		g.autoWalk = false
		g.updateBattle(b)
		return
	}

	// andando sozinho: qualquer tecla para, perigo ou chegada também
	if g.autoWalk {
		if anyKeyPressed() {
			g.autoWalk = false
			return
		}
		if g.tick%3 == 0 && !g.run.AutoStep(g.autoBrave) {
			g.autoWalk = false
			if g.run.Danger() && g.run.Battle() == nil {
				g.run.Note("bug por perto! o auto parou. (t de novo segue mesmo assim)")
			}
		}
		return
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeyE):
		if g.run.Interact() {
			g.flash = flashFrames / 3
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.run.Vault() != nil:
		g.run.VaultUndo()
	case inpututil.IsKeyJustPressed(ebiten.KeyR) && g.run.Vault() != nil:
		g.run.VaultReset()
	case inpututil.IsKeyJustPressed(ebiten.KeyT):
		if v := g.run.Vault(); v != nil && !v.Solved {
			g.run.Note("o auto não resolve puzzle. essa é com você ;)")
			break
		}
		// se já tem bug perto quando aperta, é porque o jogador quer ir mesmo assim
		g.autoWalk, g.autoBrave, g.usedAuto = true, g.run.Danger(), true
	case inpututil.IsKeyJustPressed(ebiten.KeyZ):
		if g.run.Rest() {
			g.queue("descanso")
		}
	case pressed(ebiten.KeySpace):
		g.run.Wait()
	case inpututil.IsKeyJustPressed(ebiten.KeyComma):
		g.travel(-1)
	case inpututil.IsKeyJustPressed(ebiten.KeyPeriod):
		g.travel(1)
	default:
		if d, ok := readMove(); ok {
			wasReflog := g.run.InReflog()
			g.run.Move(d)
			if wasReflog && !g.run.InReflog() {
				g.flash = flashFrames
			}
		}
	}
}

func anyKeyPressed() bool {
	return len(inpututil.AppendJustPressedKeys(nil)) > 0
}

func (g *Game) travel(dir int) {
	if g.tut != nil && dir < 0 && g.run.HasKey() && !g.tut.fought {
		g.run.Note("calma: antes de viajar, enfrente o bug desse arquivo.")
		return
	}
	if g.run.Travel(dir) {
		g.flash = flashFrames
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.scene {
	case sceneTitle:
		g.drawTitle(screen)
	case sceneHelp:
		g.drawHelp(screen)
	case scenePlay:
		g.drawPlay(screen)
	case sceneCut:
		g.drawCut(screen)
	case scenePause:
		g.drawPlay(screen)
		g.drawPause(screen)
	}
}

func (g *Game) Layout(w, h int) (int, int) {
	panic("usa LayoutF")
}

// desenha em pixels reais do monitor (HiDPI)
func (g *Game) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	pw, ph := math.Ceil(w*s), math.Ceil(h*s)
	g.lastW, g.lastH = pw, ph
	g.setScale(pw, ph)
	return pw, ph
}
